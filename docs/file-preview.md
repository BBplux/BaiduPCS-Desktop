# 文件预览

**状态：待评估，2026-12-12。** 本文记录参考最新版百度网盘 Windows 客户端时观察到的行为，不代表 BaiduPCS-Desktop 已支持这些格式，也不作为交付承诺。

## 参考范围

官方通用预览入口按后缀匹配，忽略大小写。以下是静态核对的 6 类预览器、174 个去重后的后缀名。命中规则只表示客户端会尝试打开对应预览器；文件内容、编码、账号权限和服务端能力仍可能影响结果。尚未逐个格式实测。

| 预览器 | 后缀数 | 后缀（省略开头的点） |
| --- | ---: | --- |
| 图片 | 20 | jpg jpeg png gif bmp webp heic heif avci livp tif tiff raf orf rw2 cr2 nef arw dng nrw |
| 视频 | 32 | wmv rmvb mpeg4 mpeg2 flv avi 3gp mpga ts qt rm wmz wmd wvx wmx wm mpg mp4 mkv mpeg mov asf m4v m3u8 webm vob mts dat m3u mtv amv m2ts |
| 音频 | 18 | wma ra ram flac ape aiff mp2 ogg aif mpega amr mid midi wav mp3 aac ac3 m4a |
| 文档及代码 | 68 | 见下表 |
| 压缩包 | 3 | zip rar tar |
| CAD 及三维模型 | 33 | dxf dwg par psm sldprt prt ipt catpart cgr model 3dxml x_b x_t xmt xmt_txt sat sab igs iges stp step jt xcgm 3dm stl obj 3mf fbx vda rvm glb gltf 3ds |

### 文档及代码

| 类型 | 后缀 |
| --- | --- |
| PDF、纯文本、Markdown | pdf txt md |
| 文字处理 | doc docx dot wps wpt dotx docm dotm |
| 演示文稿 | ppt pptx pptm ppsx ppsm pps potx potm dpt dps |
| 表格 | xls xlsx xlt et xltx csv xltm xlsm |
| 网页及样式 | asp css jsp xhtml html sass scss less wml ejs vue jsx |
| 数据、配置及补丁 | json sql xml yml diff patch |
| 编程语言及脚本 | as sh c cpp h cs pas erl groovy java js pl php py rb scala vb lua go bat cc |

### 行为和限制

- 图片和视频可获取同目录的同类文件列表，音频有独立播放入口。文档区分 PDF、普通文档和 Markdown 预览。
- 压缩包走在线查看和解压流程，受会员等级、解压券及文件大小限制。个人空间解压上限最高为 20 GiB，并非所有账号都可用。
- CAD 及三维模型要求功能开关开启、账号为超级会员且文件不超过 30 MiB。分享链接内不能直接预览，需先保存到网盘。带数字版本号的文件（如 `part.prt.1`）也按 `prt` 处理。
- 文件图标、缩略图和双击预览是不同能力。例如 `ts` 在此入口按视频处理；未见 `svg`、`log`、`yaml`、`epub`、`7z` 等后缀的独立匹配规则。未命中时，普通网盘入口提示下载后查看。

## 候选实施顺序

是否启动、每阶段支持哪些格式，留待后续按需求决定。

1. **图片、文本、代码、PDF**：先建立统一的预览入口。图片支持缩放、旋转和同目录切换；文本支持编码识别、代码高亮；PDF 支持翻页、缩放和搜索。
2. **音频和视频**：评估播放列表、进度拖动、音量和倍速，先验证大文件按需读取与取消播放。
3. **Office 文档和压缩包**：评估文档排版兼容性和压缩包目录浏览。区分只读预览与编辑、解压操作。
4. **CAD 及三维模型**：暂缓，待有明确需求和可用方案再评估。

如实施，文件内容统一通过 BaiduPCS-Go 当前账号会话的 `DownloadFile` 接口读取。首次读取、跳转和重试均禁止先获取直链，失败时明确提示。代码和脚本只作文本展示，不执行。验证时使用隔离测试账号，分别记录实际可打开的格式、限制和失败表现。
