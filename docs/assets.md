# 界面资源：先核实使用位置，再替换

界面参考最新版百度网盘 Windows 客户端。每次替换先确认页面、平台、控件和状态的真实引用，再核对画面与尺寸。文件名相似、资源来自官方、功能相同，均不足以证明可替换。通用按钮也遵循此规则；未确认的部位保留现状并记录，不用图标库自动替代。

## 本次已核实的对应关系

下列编号用于关联本地历史参考记录。界面对齐以对应页面和状态的实际表现为准；历史记录不代表已验证后续所有更新。

本次参考最新版 Windows 客户端，按组件实际引用重新定位资源。项目使用的 39 个常规文件类型图标在统一换行后均与默认组一致。回收站文件夹使用独立资源，不计入这组图标。本次对照个人空间的“全部”、传输和“我的分享”截图。分享加载圆环、复制和取消图标尚未确认新的个人页资源引用，保留现有资源，不使用团队空间同名素材。回收站独立资源尚未复核。

| 位置                                       | 引用证据                                                                                                             | 本项目用法                                                                                                    |
| ------------------------------------------ | -------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| 文件类型与黄色文件夹                       | 个人文件列表 UFileIcon → 默认 SVG 组（与小图标组分开核对）                                                           | `file-types/`；共用 FileIcon，沿用已确认的文件图标                                                            |
| 文件目录空态                               | `47.js` 模块 7037 → list-tip 的 3272，size=96px                                                                      | `empty-files.png`，96px；上次图片正确，尺寸偏大，已校正                                                       |
| 个人网盘下载/上传空态                      | `57.js` 模块 3338 的 downloadingEmpty→2889、uploadingEmpty→3339；个人页面 7049/7067 引用它们                         | 灰色 JPG、96px；下载当前运行截图及既有上传完成截图均吻合                                                      |
| 企业页空态（不用于本客户端）               | `87.js` 模块 7064 →6575；`93.js` 模块7159→6572                                                                       | 上次误用的蓝色 PNG 已移除                                                                                     |
| 工具栏上传、新建、下载、开始、暂停、删除等 | 个人文件工具栏 newFolder 对应 16px 画布，上传、下载和批量分享按各自按钮映射核对                          | `controls/` 原 SVG + CSS mask，继承按钮状态颜色，保留按钮交互                                                 |
| 任务行暂停/开始/重试、查看位置、清除记录、打开文件        | 5816/5790样式 →2037/2036/2562、2549、1759、3355                                                                                 | 32px原画布保留自带留白；清除图标16px居中；正常图形为黑色，悬停背景由任务按钮承担                              |
| 排序、列表、网格                           | SortBtn 2244→CSS2172→2173（16px）；视图切换CSS2176→1874/1875                                                         | 对应 SVG，取代库图标                                                                                          |
| 搜索、分享提示                             | renderer中搜索组件1679使用 u-icon-search；CSS1067映射E689，字体1069                                                  | 官方 union-design-icons 字体，搜索使用 E689，普通分享和批量分享的提取码自动填充提示使用 u-icon-warning-outline（E6C0）                                                          |
| 个人回收站 | 参考最新版个人回收站客户端模式：工具栏操作、刷新、行操作和空站分别引用专用资源 | `controls/recycle-*.svg`；工具栏与行操作 16px，刷新图形 14px、按钮 28px，空态插画 96px。空站隐藏工具栏，不展示会员推广。 |
| 文件列表右上角刷新 | 参考最新版文件工具栏的刷新控件（2519、1920），对照文件页截图 | `file-list-refresh.svg` 自带边框，28×28；悬停和按下分别叠加 `#f5f7fa` 和 `#f1f3f8`，与搜索栏导航刷新分开。 |
| 后退、刷新及菜单                           | 7030的baseIconBtn配置2350–2361；4659的icon-ver-more引用2167–2169                                                     | 30px画布及原始正常、悬停、按下、禁用资源；前进也使用其独立的2354–2357资源                                     |
| 左侧首页、传输 | 首页 28px；传输使用 pc-icon-transfer 的默认、悬停、按下、选中四态 | 传输默认态使用 20px 灰蓝色轮廓，选中为蓝底白箭头；四态均按 20px 显示 |
| 标签栏标识                                 | renderer模块27 首页标签 icon→431                                                                                     | 独立透明SVG，不使用EXE图标                                                                                    |
| 悬浮窗                                     | 76.js模块7073的seston组件；4513普通样式背景→4514                                                                     | 专用36px蓝色圆形SVG；160×40主体、图标右侧12px间距。保留已验证的拖动、双击和右键行为；不启用会员金色、广告形态 |
| 窗口与EXE图标                              | main.js Windows图标工厂引用 static/logo_win.ico；另检查本机已安装 BaiduNetdisk.exe 与 BaiduNetdiskUnite.exe 的图标组 | 保留完整ICO多尺寸帧。官方EXE图标本来就有白底板，不能将其用作侧栏或悬浮窗图标                                  |
| Windows托盘                                | 本机BaiduNetdisk.exe的APPSMALL_ICON、ONLINE_ICON的16×16 RGBA完全相同，且与static/online_icon.ico像素哈希一致         | 解码原生16×16帧为tray.png；不再由256px EXE图标缩小。Electron直接读取ICO在本机返回256px，因此使用已核对的PNG帧 |

参考最新版 Windows 客户端，`src/utils/fileType.ts` 集中维护文件图标与类型列。更新时按 UFileIcon 的匹配顺序核对后缀，保留首次匹配（如 chm → code），再从常规 80px 画布组核对同名 SVG 和哈希，包括 ic_fcb.svg、ic_pand.svg。列表、详情和排序按末尾后缀显示类型，例如 md文件；图标单独按分组选择，例如 md → ic_code.svg。SVG 按仓库约定使用 LF 换行，清单记录入库文件的 SHA-256；更新后执行 `npm run check:assets`。其他图片按原始字节导入，只有托盘原帧解码为 PNG，无缩放或重绘。资源权属和SHA-256见 [official-assets-manifest.json](official-assets-manifest.json)；详细来源与选择记录保留在本地参考资料中。

## 尚未确认的部位

文件列表表头已单独核对：个人文件页 `47.js` 模块7037使用 `.fileTitleWrap`，样式5451实际引用1763（默认双三角）及1750（当前排序）；降序原图、升序旋转180度，均为16px。表头高48px，悬停整行背景 `#f7f9fc`，并显示可排序列的默认箭头；文件名14px，其他列12px。计数使用renderer模块232→1247的14px、`#495366`及左间距10px；大小/类型列左右留白16px，日期列右对齐并为箭头保留16px空间，列宽参考1892的12%及最小140px。对照 `artifacts/official-files-20261115.png`。当前内核接口只接入名称、大小、时间排序，类型列保留文字，不呈现无效的排序按钮；此项尚不与官方完全一致。列宽拖动已接入：边界竖线按5451使用2×24px、#a2abbd，命中区域12px；参考1892的当前列调整与水平滚动行为。最小列宽参考1764：文件信息含选择框300px、大小/类型100px、修改时间150px。表头和文件行共用同一表格列宽，超出视口时在文件区横向滚动；拖动、取消捕获、切换视图和窗口失焦时清理拖动状态。名称列最小宽度用于防止计数与操作区被压缩到不可用。

账号默认头像、扫码入口、关于正文提示图标及设置窗口以外的通用关闭小按钮等，尚未完成与官方对应位置的逐项确认，暂保留已有 Ant Design Icons。这些是待核对项，不宣称已还原。悬浮窗本轮以运行代码的真实引用及样式为依据，尚未获取其当前运行状态的新截图；托盘以本机EXE原生资源帧核对，不宣称完成所有DPI下的系统托盘截图验收。

## 导入与验证

网格视图按个人文件页7037→gridItem2246→样式2210、5451核对：80×80px图标区域，10px圆角；图标使用同一UFileIcon239默认组，原始画布74px（保留图内留白）；文件名13px、20px行高、两行40px，距图标区域2px；网格列间距40px、行间距12px。悬停/选中底色只作用于图标区域；勾选框位于左上角4px，悬停或存在选中项时显示。网格顶部独立显示全选、文件名及计数，不显示列表排序箭头。对照用户截图 `codex-clipboard-f88ac474-d0ad-442f-952b-88614a529457.png`，其中100px图标区域对应125%缩放的80px布局尺寸。

日常网格修改构建后用 `npm run test:grid -- --force-device-scale-factor=1.25` 定向验证，只运行隔离文件页的布局、勾选、全选、视图切换、目录打开和窄窗口检查；该检查也纳入发布时的全量桌面测试。

网格全选框的部分选中态沿用官方CheckBox292→样式1240实际引用的1241/1242（正常/悬停），16px蓝底白横线SVG，替换此处组件库默认的小方块符号；正常勾选仍由现有控件处理。

资源更新工具保留在本地参考目录。更新时先核实控件的实际使用状态，再更新图片、字体及哈希清单。普通构建直接使用已纳入仓库的资源，不依赖本地参考资料或 Python。

对照资料：`artifacts/official-download-empty-20261116.png`、`official-upload-completed.png`、`official-transfer-review.png`。`verified-ui-assets.png` 展示原画布资源；桌面 smoke 和 acceptance 截图检查实际使用结果，不以“文件成功打包”代替外观核对。

来源与权属见 [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)。本地参考资料、账号数据和分析缓存不进入程序。

## 2026-11-17 样式复核新增资源

确认个人设置组件 `66.js` 模块7036的 `menuIcons` 和 render 实际引用后，接入以下资源：

| 位置             | 官方模块           | 本地资源                       | 显示尺寸                              |
| ---------------- | ------------------ | ------------------------------ | ------------------------------------- |
| 网盘设置标题     | 2972（66.js）      | controls/settings-caption.svg  | 22px（原画布18px，按5221放大）        |
| 启动设置         | 5202（66.js）      | controls/settings-startup.svg  | 16px                                  |
| 传输设置         | 5204（66.js）      | controls/settings-transfer.svg | 16px                                  |
| 关于分类         | 5209（66.js）      | controls/settings-about.svg    | 16px                                  |
| 设置关闭         | 2477（57.js）      | controls/settings-close.svg    | 20px mask，颜色#566278；hover #030b1a |
| 文件排序菜单勾选 | 401（renderer.js） | controls/sort-check.svg        | 13×8px                                |

设置资源核对链：7036个人SetBase → menuIcons/openSet、transferSet、aboutApp；5221 `.setPageWrap .body .menus`；Windows标题字重由7036 `titleWeightStyle` 覆盖为550，而非CSS中的500。对照 `artifacts/official-settings-startup.png`、`official-settings-transfer.png`，本地渲染见 `ui-audit-settings-*.png`。

排序菜单核对链：个人文件页的sort-btn模块2244 → 样式2172 → 勾选图片401；按字段与正序/倒序分组，选择字段保留排序方向。不支持的文件类型排序继续不显示。完成时间排序复用5816/5790实际引用的1750，替换字符三角，方向与文件表头一致。

完整差异和验证范围见 [本轮界面复核](ui-style-audit.md)。

## 目录路径栏修正

个人文件页 `47.js` 模块7037实际使用renderer模块294 `ListStatusBar`，传入 `show-load-number:false`，未传hasBack（默认false）；因此此处不应显示单独返回箭头及右侧数量。294 → 236 `BreadCrumbs` → 1234样式 → 991分隔图片；新增 `controls/breadcrumb-arrow.svg`（原画布10px，官方显示12px），替换字符“›”。5451中虽然有 `.list-status-bar` 的边框规则，但7037实际传入的是 `status-bar` 类，不能把组件标签名当成运行时CSS类。根据用户对官方实际界面的确认，此处无上下分隔线；已移除前轮误加的边框。保留38px栏高，根目录#495366；1234路径为14px/500，当前#030b1a，祖先#818999，单级最大219px。保持Windows字体。

`FileBreadcrumb.vue` 按此引用接入；当前位置只显示，不重复请求；祖先可导航。窄窗口路径过长时保留根目录与末两级，中间目录通过省略入口展开；本地采用现有Ant菜单承载，支持键盘操作，弹出项目布局未宣称逐像素复刻官方tips。根目录不显示整条路径栏。搜索提示是本项目扩展。

定向验证：构建及 `npm run test:breadcrumb -- --force-device-scale-factor=1.25` 通过，涵盖目录进入/前后退、路径栏几何与内容、当前位置不重载、窄窗折叠和隐藏祖先导航；截图 `artifacts/breadcrumb-single.png`、`breadcrumb-collapsed.png`、`breadcrumb-expanded.png` 已查看。没有运行其他页面、真实下载或全量测试。

## 文件删除确认框

官方个人文件删除组件 `45.js` 模块3454（SharedFileDel）实际引用提示图片2179，已导入 `controls/delete-warning.svg`，显示20×20px。关闭按钮沿用Union Design模块1067的官方字体图标E60A。样式依据3169/3171：宽360px、高156px、圆角12px，标题16px/600，正文14px/24px，按钮88×32px、间隔12px。取消按钮按用户截图显示浅灰底（官方CSS普通态为白底、悬停为浅灰），删除按钮为#258aff。

`FileDeleteDialog.vue` 替换此处原有Windows原生确认框，打开时冻结所选路径，确认后才调用删除IPC；取消、关闭和Esc均不删除，点击背景保留弹窗。提交中防止重复确认，失败后保留弹窗允许重试。主进程仍校验路径数量和禁止删除根目录。

定向验证：构建及 `npm run test:file-delete -- --force-device-scale-factor=1.25` 通过。仅用隔离模拟文件，在后端删除请求边界拦截并模拟成功/失败，覆盖几何、按钮、取消、关闭、Esc、背景、重复提交和失败重试，没有删除真实文件。已核对 `artifacts/file-delete-dialog.png`（125%缩放下450×195像素）；结果在 `artifacts/file-delete-dialog-result.json`。未运行全量测试。

“我的分享”列表：对照最新版 Windows 客户端的个人分享页，文件夹使用蓝色 `ic_folder.svg`，按 36px 画布保留图内留白；其他文件视图继续使用原有配色。分享时间表头复用 `header-sort-active.svg`。更新时核对个人分享页，不以协作空间列表为参照。

“我的分享”文件列：参考最新版 Windows 个人分享页。单条记录包含多个文件或文件夹时，优先使用 UFileIcon 默认组的 `file-types/ic_polymer.svg`，单文件夹使用蓝色 `ic_folder.svg`。更新时用同一分享包含多项、单文件夹两种记录核对截图：125% 缩放下，40px 图标槽内的叠页可见区域约 30×33 像素，文件夹约 34×30 像素。勾选多条记录不改变各自图标。

“我的分享”选中工具栏：`share-toolbar-{copy,cancel,export}.svg` 来自客户端分享工具栏图标，对照最新版 Windows 个人分享页的单选及多选状态核对，按 16px 显示。批量复制与单条复制使用同一图标。

分享记录行内的复制和取消按钮使用 `share-row-{copy,cancel}.svg`。对照个人分享页悬停态，沿用分享工具栏的图形轮廓，改为行内深色，移除取消图标的外围白边；16px 图像独立于按钮文字行高。

个人分享页提取码旁的闭眼睫毛和睁眼瞳孔，依据最新版个人分享列表的显示、隐藏状态重绘为 `share-eye-hidden.svg` 和 `share-eye-visible.svg`，用于表头。行内改用参考最新版个人分享列表提取码控件的四个 SVG（`share-row-eye-*.svg`），按收起、展开各取常态和悬停态；更新时核对这四个状态的背景图及其 12px 渲染尺寸。有效期菜单复用 `sort-check.svg` 表示当前选项。

“全部”列表的文件行悬停时，删除右侧的重命名按钮使用 `controls/file-row-rename.svg`，保留 `controls/edit.svg` 原路径，将画布扩至 16px，viewBox 从 (-1.6, -1.6) 开始，让外框四边保留透明间距。参考最新版 Windows 客户端，更新时核对方框内的 I 形笔画、13px 图形、32px 按钮及“重命名”提示。

“全部”列表行内分享使用 `controls/file-row-share.svg`；选中后的工具栏分享使用 `controls/toolbar-share.svg`。更新时核对个人文件工具栏的 share 映射与选中截图，使用 16px 原画布，不缩放行内图标代替。新建文件夹使用 `controls/folder-plus.svg`，按 16px 显示，保留画布内留白。

“全部”的选中工具栏与列表行共用现有的 `more` 三点图标。对照最新版客户端，选区非空时才显示工具栏三点；按钮菜单与文件右键菜单分别排列命令。
选中多项时，工具栏在普通分享右侧显示独立的批量分享按钮，使用最新版客户端对应的 `controls/batch-share.svg`。

文件导航末尾的自定义按钮使用最新版对应的 `controls/nav-customize-{normal,hover,pressed}.svg`，画布为 24px。分类和功能之间的分隔线高 14px，选中标签下方的指示线固定为 20 × 4px。 自定义菜单复选框使用 `controls/nav-option-{checked,unchecked}.svg`；更新时核对参考最新版 Windows 文件导航菜单的勾选、未勾选图形，均按 16px 显示。固定项沿用勾选图，整行降低透明度。

“全部”列表、网格加载采用参考最新版文件加载控件的 `controls/file-loading.png`（72 帧 APNG，30px 画布）；更新时核对“文件加载中...”上方圆环及 6px 间距。回收站按截图复用相同圆环，32px 画布，无文字，独立资源引用尚未确认。

“我的分享”整页加载使用最新版的蓝色渐变圆环动图 `controls/content-loading.gif`，以 32px 画布居中显示在导航下方；追加分页时保留列表。

主窗口右上角菜单只保留设置、退出。设置复用最新版菜单的 `controls/settings.png`；退出使用对应的 `exitGroup` 字形轮廓 `controls/main-menu-exit.svg`。

设置「关于」正文使用最新版对应的 `brand/about.png`，以 68px 居中显示，和侧栏「关于」分类图标区分。

### Wails 窗口与托盘图标

`main.go` 将 `build/appicon/logo.ico` 的完整多尺寸资源传给应用窗口，用于运行中的任务栏按钮；`build/appicon/tray.ico` 的 16×16 原帧只传给 `SetupTray`。更新时分别核对上表的 Windows 窗口与通知区域来源，不要用托盘帧生成大图。此处不负责安装包或固定快捷方式的图标。

个人回收站的文件名列在桌面模式使用 44×44px 图标画布。普通文件夹单独使用 `file-types/recycle-folder.svg`（`homeFolderIcon` → `cd69`），保留 SVG 内部留白；不套用通用文件图标的 150% 放大。

回收站行内「还原」「删除」使用个人页 `.is-client` 的两张专用遮罩（`recycle-row-restore.svg`、`recycle-row-delete.svg`），图形 16px、点击区域 32px；默认 `#030b1a`、悬停底色 `#e8ebf2`。选中行与未选中行均在悬停或键盘聚焦时显示单项按钮。

搜索框左侧的导航按钮和右侧主菜单：按钮与状态图共用 30×30px 画布，导航按钮间距及刷新到搜索框间距均为 8px；悬停和按下背景由对应图像提供，不叠加按钮底色。

主窗口三个系统按钮按 Windows 标题栏截图的线形绘制，最大化和还原分别呈现；不使用普通操作按钮的悬停图或手形指针。个人文件列表行操作图标悬停保持深色，32px 按钮的悬停/按下背景为 `#e8ebf2` / `#ccd4df`。文件操作提示使用上方深色气泡（500ms）；列表文件名使用独立白色提示（1s、最多四行）；搜索栏历史导航按钮不显示气泡。

传输页右上角「传输设置」复用 `controls/settings-transfer.svg`。更新时对照最新版 Windows 传输页按钮：圆圈内左右分别为向上、向下箭头，按钮内使用 14px 画布。

### 文件更多菜单的弹窗

参考最新版 Windows 客户端的移动、复制、下载和详细信息窗口。`MoveFolderTree.vue` 和 `FileActionDialog.vue` 复用 FileIcon（移动和复制目录树与“全部”列表共用 32px 文件夹控件，仅裁剪名称）、工具栏的 folder-plus 和确认框的 E60A 关闭字形。路径选择按钮暂用已有 folder-outline，目录展开箭头和选中标记使用样式与文字；这些控件的原始资源尚未确认。更新时分别核对目录选中、展开以及下载路径选择状态。

传输列表：失败任务的重试按钮使用 `controls/row-retry.svg`，已完成任务的打开文件按钮使用 `controls/row-open.svg`。更新时参考最新版 Windows 客户端的上传、下载对应状态，核对 `TransferRow.vue` 中的 32px 按钮、4px 间距、悬停和按下背景。

### 悬浮窗右键菜单

参考最新版 Windows 客户端悬浮窗的个人网盘菜单，按主面板、上传、开始、暂停、隐藏、设置、退出七项的实际引用核对 SVG，保存到 `src/assets/official/float-menu/`，由 `FloatingMenu.vue` 使用。更新时对照右键截图检查 188px 菜单宽度、36px 行高和禁用态 40% 不透明度。暂停和隐藏图形分别保留 8×12 和 14×14 原尺寸，在 16×16 区域居中。同步更新资源清单并运行 `npm run check:assets`。

### Windows 系统托盘菜单

参考最新版 Windows 个人网盘托盘菜单，对照右键截图核实主面板、上传、退出分别使用 `tray_open_home.png`、`menu_upload.png`、`tray_exit.png`。保留 16×16 PNG，存入 `src/assets/official/tray-menu/`，由 `src/views/TrayMenu.vue` 按 16 DIP 显示。用 Pillow 的 Lanczos 从原图直接生成 20、24、32 像素版本（文件名后加 `-20`、`-24`、`-32`），通过 srcset 匹配 125%、150%、200% 缩放。托盘图标和菜单窗口由 `internal/app/tray.go` 管理。更新时按上述菜单项逐一核对、更新资源清单并运行 `npm run check:assets`。账号行不显示未经核实的会员标志。

### 登录窗口

参考最新版 Windows 客户端登录窗口，右侧登录面板采用 543px 宽度与 514px 最小高度，去除左侧推广海报、第三方社交账号入口及商业协议勾选区，保留第三方客户端标识。已核实并按原始字节导入 `src/assets/official/login/` 的 17 项 PNG 资源：

- 底部登录方式切换按钮：`account-icon.png`、`phone-icon.png`、`qrcode-icon.png` 及其 `@2x` 资源，分别对应账号登录、短信登录、扫码登录，按 20×20 DIP 显示；`Cookie 登录` 属于第三方客户端扩展，无对应官方图标，保持纯文字按钮，不使用图标库替代。
- 输入框与历史账号下拉操作：`clear-btn.png`（60×20，`@2x` 为 120×40）为输入框右侧清除按钮水平三态精灵图，单帧 20×20 DIP；`delete-account.png`（48×16，`@2x` 为 96×32）为历史账号下拉项悬停蓝底行右侧的白色删除按钮水平三态精灵图，单帧 16×16 DIP。
- 错误提示：`error-tip.png` 及其 `@2x` 资源，按 16×16 DIP 与 `#ff4040` 错误文案并排显示。
- 扫码登录状态与引导：`qrcode-guide.png`（160×152）位于 154×154 二维码框右侧；`scan-success.png` 及其 `@2x` 资源按 46×46 DIP 用于扫码成功遮罩；`qrcode-reload.png`（138×46，`@2x` 为 276×92）为二维码失效或加载失败遮罩中的刷新按钮水平三态精灵图，单帧 46×46 DIP。

登录主按钮的常态、悬停、按下蓝色横向渐变与禁用态 `#99d5ff`、输入框圆角边框与聚焦色 `#0095ff`，均按最新版登录面板对应控件采样还原。更新时同步维护 `official-assets-manifest.json` 并执行 `npm run check:assets`。
