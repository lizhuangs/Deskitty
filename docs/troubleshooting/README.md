# 故障排查

按现象选择排查记录。可在仓库根目录运行 `rg -n '关键词' docs/troubleshooting` 检索日志事件、函数名和测试名。

| 现象 | 适用范围 | 排查记录 |
|---|---|---|
| 切换动态壁纸详情后窗口无响应 | Windows | [播放器重复关闭死锁](windows-video-deadlock.md) |
| 视频播放时进程内存升高或黑屏 | Windows | [视频内存诊断](windows-memory-diagnostics.md) |
| 播放动态壁纸时主窗口点击无响应 | Linux | [多窗口输入问题](linux-input-fix.md) |
| 设置静态壁纸耗时较长 | Linux | [静态壁纸性能排查](linux-static-performance.md) |
| 滚动两次却请求多批推荐数据 | 跨平台 | [Viva 推荐分页回归测试](viva-pagination.md) |

维护记录时，请写明复现条件、判断根因的证据、修复方法、回归测试命令和对应的 Git 提交。相同问题优先补充原文，并标明验证过的平台。

[返回项目文档索引](../README.md)
