"""对本仓库推送触发的构建按故障类型重试，不执行目标提交中的代码。"""

import json
import os
import re
import subprocess
import time

CAPACITY = "runner capacity"
RUNNER_PREFIXES = ("macos-", "windows-", "ubuntu-")
NETWORK = "network"
POLICY = {CAPACITY: (20, 300), NETWORK: (5, 60)}
WORKFLOWS = {".github/workflows/release.yml", ".github/workflows/test.yml"}
TRANSIENT = re.compile(
    r"connection (?:reset|timed out|refused)|temporary failure resolving|"
    r"could not resolve host|i/o timeout|TLS handshake timeout|unexpected EOF|"
    r"unable to access .*timed out|broken pipe|network is unreachable|could not resolve hostname|"
    r"\b(?:408|429|50[0234])\b[ :]*(?:request timeout|too many requests|"
    r"bad gateway|gateway timeout|service unavailable|internal server error)|"
    r"Failed to fetch https?://\S+\s+403\s+Forbidden",
    re.I,
)
DEPENDENCY = re.compile(
    r"Failed to fetch https?://|(?:proxy\.golang\.org|sum\.golang\.org)/|"
    r"reading https?://|go: .*download|git fetch|unable to access|go: .*https?://|"
    r"Invoke-WebRequest|download action repository", re.I,
)


def classify(job, annotations, log):
    if not job["steps"] and any(x.startswith(RUNNER_PREFIXES) for x in job["labels"]):
        if re.search(r"not acquired by Runner|capacity constraints", annotations, re.I):
            return CAPACITY
    if job["name"].startswith("gitee"):
        return None  # 运行器已分配后，附件上传由同步脚本自行重试。
    if job["conclusion"] != "failure":
        return None
    failed = [s["name"] for s in job["steps"] if s["conclusion"] == "failure"]
    if len(failed) != 1 or re.search(r"--- FAIL:|\[build failed\]|undefined:|syntax error:", log):
        return None
    setup = re.search(r"actions/(checkout|setup-go|download-artifact|upload-artifact)|"
                      r"Install video test dependencies|Prepare Linux video dependencies", failed[0])
    for line in log.splitlines():
        if TRANSIENT.search(line) and (setup or DEPENDENCY.search(line)):
            return NETWORK
    return None


def api(path, *, raw=False, post=False):
    cmd = ["gh", "api", "repos/" + os.environ["GITHUB_REPOSITORY"] + "/" + path]
    if post:
        cmd.extend(["--method", "POST"])
    data = subprocess.check_output(cmd, timeout=60)
    return data.decode(errors="replace") if raw or post else json.loads(data)


def failed_jobs(base, attempt):
    result = api(f"{base}/attempts/{attempt}/jobs?per_page=100")
    if result["total_count"] > len(result["jobs"]):
        raise RuntimeError("Incomplete job list")
    return [j for j in result["jobs"] if j["conclusion"] not in ("success", "skipped")]


def reasons(base, attempt):
    causes = set()
    for job in failed_jobs(base, attempt):
        job_id = job["id"]
        annotations = ""
        log = ""
        if not job["steps"]:
            notes = api(f"check-runs/{job_id}/annotations")
            annotations = "\n".join(n["message"] for n in notes)
        elif job["conclusion"] == "failure" and not job["name"].startswith("gitee"):
            log = api(f"actions/jobs/{job_id}/logs", raw=True)
        cause = classify(job, annotations, log)
        # rerun-failed-jobs 会重跑所有失败项，不能顺带重跑代码错误。
        if not cause:
            print(f"Job {job_id} is not eligible for automatic retry.")
            return set()
        causes.add(cause)
    return causes


def eligible(run, attempt, repo):
    return (run["run_attempt"] == attempt and run["status"] == "completed"
            and run["conclusion"] == "failure" and run["event"] == "push"
            and run["head_repository"]["full_name"] == repo and run["path"] in WORKFLOWS)


def retry(run_id, attempt, repo):
    base = f"actions/runs/{run_id}"
    if not eligible(api(base), attempt, repo):
        print("Run already changed or is outside the retry policy.")
        return
    causes = reasons(base, attempt)
    if not causes:
        return
    # 按原因分别计数，手动重跑同类故障也计入上限。
    counts = dict.fromkeys(causes, 0)
    if attempt > min(POLICY[c][0] for c in causes):
        for previous in range(1, attempt):
            for cause in causes & reasons(base, previous):
                counts[cause] += 1
    for cause in sorted(causes):
        limit, _ = POLICY[cause]
        if counts[cause] >= limit:
            print(f"{cause}: retry limit {limit} reached.")
            return
    delay = max(POLICY[c][1] for c in causes)
    print(f"Run {run_id}, attempt {attempt}: {sorted(causes)}, waiting {delay}s.", flush=True)
    time.sleep(delay)
    if eligible(api(base), attempt, repo):
        api(base + "/rerun-failed-jobs", post=True)
        print("Requested a retry of failed jobs.")
    else:
        print("Run changed while waiting, skipping retry.")


if __name__ == "__main__":
    retry(int(os.environ["RUN_ID"]), int(os.environ["ATTEMPT"]), os.environ["GITHUB_REPOSITORY"])
