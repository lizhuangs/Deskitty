import unittest
from unittest.mock import patch

import retry_actions as retry


class RetryActionsTest(unittest.TestCase):
    def test_capacity_and_network_schedules(self):
        cases = []
        for name, label in (("macos", "macos-15"), ("windows", "windows-2025"),
                            ("linux", "ubuntu-24.04"), ("gitee / sync", "ubuntu-24.04")):
            job = {"name": name, "labels": [label], "steps": [], "conclusion": "cancelled"}
            cases.append((job, "The job was not acquired by Runner of type hosted", "", 20, 300))
        network = {"name": "linux", "conclusion": "failure",
                   "steps": [{"name": "Install video test dependencies", "conclusion": "failure"}]}
        cases.append((network, "", "E: Failed to fetch https://packages.microsoft.com/noble  403  Forbidden", 5, 60))
        for job, note, log, limit, delay in cases:
            with self.subTest(job=job["name"]):
                cause = retry.classify(job, note, log)
                self.assertEqual(retry.POLICY[cause], (limit, delay))
                with patch.object(retry, "reasons", return_value={cause}), \
                        patch.object(retry, "api") as api, patch.object(retry.time, "sleep") as sleep:
                    for attempt in range(1, limit + 2):
                        api.return_value = self.run_info(attempt)
                        retry.retry(42, attempt, "owner/project")
                    self.assertEqual(sleep.call_count, limit)
                    sleep.assert_called_with(delay)
                    posts = [c for c in api.call_args_list if c.kwargs.get("post")]
                    self.assertEqual(len(posts), limit)
                    self.assertEqual(posts[0].args, ("actions/runs/42/rerun-failed-jobs",))

    def test_manual_rerun_takes_precedence(self):
        with patch.object(retry, "api", side_effect=[self.run_info(1), self.run_info(2)]) as api, \
                patch.object(retry, "reasons", return_value={retry.CAPACITY}), \
                patch.object(retry.time, "sleep"):
            retry.retry(42, 1, "owner/project")
            self.assertEqual(api.call_count, 2)

    @staticmethod
    def run_info(attempt):
        return {"run_attempt": attempt, "status": "completed", "conclusion": "failure",
                "event": "push", "head_repository": {"full_name": "owner/project"},
                "path": ".github/workflows/release.yml"}
