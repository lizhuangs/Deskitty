# 界面国际化实现与问题记录

## 启动和切换语言

语言偏好保存在用户配置目录的 `Deskitty/settings.json` 中，字段为 `language`。简体中文、英语、繁体中文、日语和韩语分别使用 `zh-Hans`、`en`、`zh-Hant`、`ja` 和 `ko`。空值表示「跟随系统」，因此旧配置缺少该字段时也能正常启动。用户在设置中选择语言后，程序先保存偏好，再更新当前语言、主窗口及设置窗口标题，并刷新界面。[启动流程](../internal/app/workspace_start.go) · [设置页](../internal/app/tray.go)

| 平台 | 「跟随系统」的语言来源 |
| --- | --- |
| Windows | 通过 `GetUserPreferredUILanguages` 读取用户的界面语言列表。[实现](../internal/app/i18n_windows.go) |
| macOS | 通过 `CFLocaleCopyPreferredLanguages` 读取系统首选语言列表。[实现](../internal/app/i18n_darwin.go) |
| Linux | 按 `LC_ALL`、`LC_MESSAGES`、`LANG` 的顺序取得区域设置，并优先尝试 `LANGUAGE` 中的语言。区域设置为 `C` 或 `POSIX` 时使用英语。[实现](../internal/app/i18n_linux.go) |

程序按顺序选择首个支持的语言。例如 `en_GB.UTF-8` 匹配英语，`zh_HK.UTF-8` 匹配繁体中文，`zh-Hans-TW` 按明确的文字标记匹配简体中文。所有候选都无法匹配时使用英语。[语言匹配与回退](../internal/app/i18n.go)

## 新增或修改界面文案

绘制控件时调用 `tr("设为壁纸")` 这样的表达式。简体中文源文案同时充当查找键；工作区、设置及其他功能在初始化时分别注册译文。每条词条的四列按英语、繁体中文、日语、韩语排列。词表缺少某个键时会显示源文案，因此检查非中文界面时也要留意意外出现的简体中文。[工作区词表](../internal/app/i18n_workspace.go) · [设置与托盘词表](../internal/app/i18n_tray.go) · [其他界面词表](../internal/app/i18n_other.go)

修改简体中文时同步更新调用处和词条键；修改格式化消息时保留各语言所需的占位符，例如计数用的 `%d`。菜单、按钮、错误提示、工具提示和无障碍标签都遵循同一规则。内部设置值和接口 ID 保持稳定，文件名、壁纸标题等内容按原文展示。[仓库五语维护约定](../AGENTS.md)

## 已遇到的问题

| 现象 | 原因与处理 |
| --- | --- |
| 日语设置页左侧的菜单文字两端被裁剪 | 侧栏原先固定为 120 像素，扣除内边距后不足以容纳较长译文。改为最小宽度 120 像素，让最长标签决定实际宽度。回归测试在最小窗口 580 × 360 下检查五种语言的标签和右侧选项。[设置页布局测试](../internal/app/tray_test.go) |
| 首页卡片和榜单上的英文预览、设为壁纸按钮溢出 | 原先固定的按钮宽度无法容纳译文。现在按字体实际测量文字宽度，并为图标、间距和内边距留出空间。宽度不足时使用图标，悬停提示和无障碍标签仍提供完整操作名称。[卡片按钮](../internal/app/workspace_cover_card.go) · [五语布局测试](../internal/app/workspace_action_layout_test.go) |
| 切换英语后，顶部在线分类仍显示中文 | 分类名称由接口返回，原先直接作为按钮文字。现在显示时通过 `categoryLabel` 映射，例如「动漫插画」对应 “Anime & Art”。初次接入时动态壁纸有 10 项，静态壁纸另有「高级设计」。筛选请求仍发送原分类 ID；遇到新分类先显示接口原名，再在分类词表中补齐译文。测试也覆盖窄窗口换行后的点击筛选。[分类词表](../internal/app/i18n_categories.go) · [筛选测试](../internal/app/i18n_categories_test.go) |

## 验证

在仓库根目录运行国际化相关测试，覆盖系统语言匹配、偏好保存、词表占位符、五语导航、卡片布局和分类筛选。

```sh
go test ./internal/app -run 'Language|TranslationCatalog|Localized|CategoryLabels' -count=1
```

调整布局后，在「设置 → 语言」中依次切换五种语言，缩小窗口，检查侧栏最长菜单；再将鼠标移到首页轮播、普通卡片和榜单卡片上，检查按钮边界和图标提示。自动化布局测试可发现尺寸回归，各平台的原生字体和缩放效果仍需在对应桌面上确认。
