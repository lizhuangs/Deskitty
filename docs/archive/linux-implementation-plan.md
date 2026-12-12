# Linux 支持实施计划

依据：`docs/architecture/linux-support-design.md`；用户已授权开始实施。
执行方式：使用 writing-plans、subagent-driven-development 技能；按模块实施并独立审查。

## 全局约束

- 目标为 Deepin 25 / amd64 / X11，保留 Windows 编译路径。
- 共享 Go/Viva 界面；原生能力置于平台后缀文件。
- 每次文件写入不超过 100 行，新增源码和文档纳入 Git。
- 测试新增成功场景；原生桌面效果必须实测，不能以编译通过代替。
- 构建产物输出到忽略目录；不得将本机绝对依赖路径写入发布配置。

## 任务 1：依赖和共享界面

- [x] 核实本机 Viva 新版本及视频 API，固定兼容提交。
- [x] 共享 `main_windows.go`、`preview_windows.go` 中的平台无关部分。
- [x] 增加平台默认目录、提示和视频创建函数，保持 Windows 的原生实现。
- [x] 运行 `go test ./...`、Linux 构建和 Windows 交叉编译。

## 任务 2：Linux 壁纸和视频

- [x] `wallpaper_linux.go`：DDE 服务识别、主屏背景设置和持久图片导入。
- [x] `video_linux.go` 等：实现视频解码、时长、定位和播放资源清理。
- [x] `thumbnail_linux.go`：通过 FFmpeg 生成限尺寸缩略图。
- [x] `dynamic_linux.go` 等：验证 DDE 桌面图层，完成无焦点动态会话和退出清理。
- [x] 新增正常图片导入、视频解码/定位、平台参数测试，原生能力以显式环境开关验收。
- [x] 记录实际桌面切换、图层可见性和关闭结果；未单独进行最小化交互验收。

## 任务 3：安装包与交付

- [x] `scripts/build-deb.sh`：固定依赖构建、包目录生成、运行时依赖和 SHA-256。
- [x] `packaging/`：桌面启动项、图标、版权说明。
- [x] `docs/development/linux-usage.md`：安装、使用、卸载、支持限制和构建方法。
- [x] 验证包结构、动态库依赖、安装和启动；完成独立代码审查并修复问题。
- [x] 将实际验证结果和最终产物路径写入 `docs/development/linux-validation.md`。

## 当前发现

- `/data/workspace/ai/viva-motty-upstream-check` 含 `ui/video`；该版本的原生视频引擎未支持 Linux。
- 可用 `video.NewDecoder` 接入自定义帧解码；本机已有 FFmpeg 和 libmpv2，按原型结果选择。
- DDE 已暴露 `SetCurrentWorkspaceBackgroundForMonitor` 和主显示器属性，使用实际服务核验结果实现。

## 完成记录

实际实现与验证结果见 `docs/development/linux-validation.md`；安装包输出至 `dist/`。
视频使用 FFmpeg 自定义 Decoder；动态壁纸使用 KWin 管理的桌面窗口、透明背景租约和恢复守护进程。
