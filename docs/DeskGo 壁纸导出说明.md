# 企鹅桌面壁纸导出

1. 在企鹅桌面里预览静图，或应用壁纸以保存原图或完整视频。预览图需要达到下方的尺寸要求才会导出。
2. 在资源管理器中打开 `E:\images`，双击 `export_deskgo_wallpapers.bat`。
3. 查看窗口中的统计结果。按任意键关闭窗口。

| 保存内容 | 输出目录 |
| --- | --- |
| 达到 1080p 的静态壁纸和缓存预览图 | `E:\images\wallpaper\static` |
| 动态壁纸 | `E:\images\wallpaper\dynamic` |
| 来自 DeskWP 的动态壁纸 | `E:\images\wallpaper\dynamic\DeskWP` |

脚本读取当前 Windows 用户的 `%APPDATA%\Tencent\DeskGo`。静图按实际格式添加后缀，MP4 直接复制。可以反复双击运行，目标目录中已有同名文件时会跳过，原文件保留在企鹅桌面的应用数据目录。

所有静态图片都要求短边至少 1080 像素且长边至少 1920 像素，符合要求的预览图也会导出到 `static`。脚本从 CEF 的 `Cache_Data` 导出 PNG、JPEG 和 WebP，按内容去重。窗口中的 `Cached images saved` 显示本次新增的缓存图片数，`below 1080p` 显示因尺寸不足而跳过的数量。

窗口中的 `Saved` 表示本次新增，`already saved` 表示已存在并跳过，`errors` 表示处理失败。如果提示找不到 `python`，请确认 Python 3.10 或更高版本已安装，并且 `python` 命令可以在终端中运行。批处理文件与同名的 `.py` 文件需要放在同一目录。

脚本用 Pillow 读取图片尺寸。如果提示缺少 `PIL`，在终端运行 `python -m pip install Pillow`。

旧版导出的缓存图片和移出的低分辨率静图保存在 `E:\images\DeskGo\previous-static-export-ublwftrn`。远程列表翻页和原文件下载方法见归档的 [DeskGo 壁纸保存与下载](archive/deskgo-wallpaper-notes.md)。

## 动态壁纸首页和详情页接口

页面使用 JSON POST，请求地址为 `https://jprx.m.qq.com/api/v1/{接口编号}`。下表使用截图中的动态壁纸页参数。2026-12-06 核对了腾讯发布的前端代码，并用匿名 `X-Guid` 请求了分类树、两个榜单和详情推荐，四次均返回 `code = 0`。

| 页面入口 | 接口 | 请求与展示 |
| --- | --- | --- |
| 顶部分类栏 | `4697` | 请求体为 `{}`。从 `data.tree` 中取动态壁纸节点（树节点 ID 为 0）的 `children`，按顺序展示分类。 |
| 发现页左侧轮播 | `4663` | 传 `type=1, category_l1_id=0, category_l2_id=0`，从 `data.cards` 读取轮播卡片。 |
| 发现页下方卡片、普通分类页 | `4665` | 传 `type=1`、两级分类 ID、`cursor` 和 `page_size=24`。发现页两级 ID 均为 0，有偏好时还传 `preference_categories`。普通分类传选中的 ID，“全部”对应二级 ID 0。首屏游标为空字符串，后续按 `data.next_cursor` 取 `data.items`。 |
| 近期热门 | `4891` | `{"type":1,"limit":30}`。返回 `data.items` 和按位置对应的 `data.recent_stats`。 |
| 新品飙升 | `4892` | 同样传 `{"type":1,"limit":30}`。返回 `data.items` 和按位置对应的 `data.badges`。 |
| 查看更多 | 沿用 `4891` 或 `4892` | 首页并行加载两榜，各取前 5 项展示。“查看更多”切到“热榜”并保留当前子榜，展开该榜已有列表。两榜均成功时，客户端按壁纸类型缓存结果 5 分钟。 |
| 详情页主壁纸 | `4668` | 传当前壁纸的 `content_id`，读取 `data.detail`，包括标题、标签和各清晰度资源。 |
| 详情页右侧“热门壁纸推荐” | `4669` | 与主详情并行请求，传同一个 `content_id`。右栏取响应的 `data.hot_in_category`。 |
| 详情页底部“更多相似壁纸” | 同一次 `4669` | 取另一组 `data.similar_by_tags`。点击推荐卡片后，客户端以新卡片 ID 进入详情，重新取该壁纸的两组推荐。 |

分类树实测依次返回“发现” `-1`、“热榜” `-2`、“动漫插画” `2`、“治愈” `5`、“趣味打工人” `3`、“科幻未来” `4`、“美女人像” `7`、“萌宠” `6`、“风光美景” `1`、“游戏” `22`。例如点“治愈 → 全部”时，列表请求用 `category_l1_id=5, category_l2_id=0`。动态壁纸在分类树中的节点 ID 为 0，在列表请求体中使用 `type=1`。

以文档中已知的动态壁纸 `904419046670592` 实测，向 `4669` 发送 `{"content_id":"904419046670592"}`，一次收到 8 条分类热门和 24 条标签相似推荐。客户端只提交当前壁纸 ID，具体标签权重和排序算法无法从前端确定。

### “吉卜力乡间小楼”的底部推荐

通过 `4671` 搜索完整标题，命中动态壁纸 `876523368136960`。`4668` 返回的标题和 6 个标签均与截图一致（赛璐璐、治愈、清新、放松、居家、暖色调）。向 `4669` 提交 `{"content_id":"876523368136960"}`，本次匿名请求的 `data.similar_by_tags` 按以下顺序返回。

1. 夏日湖畔治愈村庄
2. 春日湖畔小屋
3. 乡间小屋柳下眠
4. 夏日青藤庭院
5. 吉卜力樱花山谷
6. 夏日溪畔小屋
7. 吉卜力秋山暮居
8. 夏日山谷田园
9. 吉卜力溪谷黄昏
10. 林荫街角小屋
11. 吉卜力黄昏林径
12. 夏日庭院微风
13. 夏日田园牧歌
14. 初夏花树丘陵
15. 暮光溪谷吉卜力
16. 吉卜力夏日阳台
17. 吉卜力春樱晨雾
18. 山崖木屋橘猫远眺
19. 黄昏雏菊小屋
20. 吉卜力秋日山谷
21. 夏日单车少年
22. 暖金乡村庭院
23. 吉卜力海岸微风
24. 吉卜力风夏日风景

调用关系可在发布版脚本中核对。[接口及分类树](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/index-Bo5Y95Ht.js) · [首页与榜单切换](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperRecommendPage-C7EqvrNs.js) · [详情页请求与字段分配](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/setting-black-8PwzNRxH.js) · [详情页展示](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/Detail-JuHWU9FT.js)
## 顶部搜索和结果页

小鹅桌面将联想词与壁纸结果分成两个 JSON POST 请求，地址前缀为 `https://jprx.m.qq.com/api/v1/`。输入停顿 300 毫秒后查询，最多显示 5 个联想词。按 Enter 可提交当前词或选中的建议。原版还将最近搜索保存在本机 `localStorage` 的 `wallpaper:search-history` 中。用“吉卜力”实测，两个接口均返回业务码 0。[小鹅桌面 SearchBox 实现](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/index-Bo5Y95Ht.js)

| 操作 | 接口 | 请求与响应 |
| --- | --- | --- |
| 输入关键词 | `4670` | 发送 `{"query":"吉卜力"}`，从 `data.suggestions[].source_text` 读取联想词，本次包含“吉卜力风”。 |
| 提交或翻页 | `4671` | 传 `query`、`types`、`only_4k`、`cursor`、`page_size`。动态类型为 1，静态为 2。客户端每页请求 20 张，首屏游标为空，后续使用 `next_cursor`，结合 `has_more` 停止。 |

发布版搜索页在关键词改变时还用两种壁纸类型、关闭 4K 筛选且每页 1 条查询总量。此次不限定类型的“吉卜力”查询返回 `total=500`。更换筛选条件会清空列表并回到顶部。[小鹅桌面搜索页代码](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/Search-i6s3e94-.js)

Deskitty 在顶部导航右端提供在线搜索。结果页显示当前筛选的服务端总量，支持类型和 4K 筛选、继续加载、打开详情及返回。向下滚动后显示回到顶部按钮。
## 首页轮播与标签合集

DeskGo 发现页入口：[静态壁纸](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/index.html#/static-wallpaper) · [动态壁纸](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/index.html#/dynamic-wallpaper)

按截图中的标题查询并核对详情，“深空电梯暮色”对应动态壁纸 `538265056756480`，前五个标签依次为“3D渲染、震撼、壮阔、夜间、蓝色”。这确认了壁纸身份；它是否出现在某次轮播中，仍以当次 `4663` 的响应为准。

首页读取 `4663`，动态与静态分别传 `type=1` 和 `type=2`，两个分类 ID 均为 0。发布脚本从同一条轮播记录读取标题、媒体和 `tags`。点击大图通过 `target_content_id` 打开壁纸详情，点击标签则携带 `tag_id`、名称和当前壁纸类型打开合集。[首页发布脚本](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperRecommendPage-C7EqvrNs.js)

合集使用 `4667`，提交数值型 `tag_id`、`type`、`only_4k=false`、游标和 `page_size=24`，从响应读取 `total` 和下一页游标。本次只读查询中，动态标签“治愈”（149）返回 2437 张。随机匿名 GUID 查询轮播得到空数组，使用发布脚本的公开默认 GUID 则得到 5 张动态轮播卡。线上返回内容可能变化。Deskitty 使用该公开标识读取轮播与合集。[合集发布脚本](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/Collection-ppheQxLQ.js) · [接口与默认请求头](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/index-Bo5Y95Ht.js)

### 静态壁纸发现页（2026-12-07 核对）

从 `DeskGo_5_1_6_11_full_wallpaper_S16000.exe` 提取的 `QMWallPaper64.exe` 含有线上壁纸首页地址。以下逻辑来自核对当天该地址发布的脚本，后续可随线上发布变化。[壁纸首页](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/index.html#/static-wallpaper)

静态页的分类树节点 ID 为 1，轮播请求使用壁纸类型 2。页面向 `https://jprx.m.qq.com/api/v1/4663` 发送 JSON POST，请求体为 `{"type":2,"category_l1_id":0,"category_l2_id":0}`。它按 `data.cards` 的顺序展示带 `hero_image_url` 的图片，用 `target_content_id` 打开详情。可展示的卡片为零时，轮播位置显示固定 SVG 占位图。下方推荐列表单独请求 `4665`。[静态页入口](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/StaticWallpaper-mTgCiVLx.js) · [首页渲染脚本](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperRecommendPage-BbuyI3iR.js) · [占位图](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/doudi-CQt90bAO.svg)

DeskGo 优先发送客户端 GUID，缺省时使用公开默认值，登录时可附带用户 ID。发现页可先显示 5 分钟内的会话缓存，再用接口结果更新。当天使用公开默认 GUID 查询，静态返回 0 条、动态返回 5 条；另用随机匿名 GUID 查询静态，同样返回 0 条。这些数量仅对应当次请求，未取得特定 Windows 会话的响应。[请求头与接口实现](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/index-DvMow7yl.js) · [会话缓存实现](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperRecommendPage-BbuyI3iR.js)

Deskitty 静态页使用相同的轮播接口、请求参数和图片字段。动态、静态轮播请求成功但没有可展示的卡片时，Deskitty 按下方推荐列表的顺序取前 5 张，不足 5 张时展示已有条目。

## 首页卡片的“不感兴趣”


发布版的卡片菜单触发 `dislike` 事件。首页处理函数 `Yr` 发送 JSON POST 到 `4682`，字段为 `content_ids`（当前壁纸 ID 的字符串数组）、`action=6` 和 `scene`（推荐列表为 1，分类列表为 3，轮播入口为 5）。请求成功后，客户端按 ID 移除卡片，清除以 `wallpaper:feed:` 开头的会话缓存，并提示“已减少此类推荐”。请求失败时保留卡片，提示“操作失败，请稍后重试”。这是对发布脚本的静态观察，服务端对后续推荐的加权方式未知。[卡片菜单](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperCard-oBBfAlil.js) · [行为请求](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperMediaVideo-sjjwhTb0.js) · [首页回调](https://webcdn.m.qq.com/pcmgr_webview/v18/prod/wallpaper/assets/WallpaperRecommendPage-C7EqvrNs.js)

REA 证据编号为 `ev_9608e7cf8cfa36d7cade8255a282db165e985101a3e0da06d4453ab0f8675d8b`。
