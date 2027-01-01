# BaiduPCS-Desktop

<div align="center">

**网盘桌面 · 简洁、无广告的百度网盘第三方桌面客户端**

基于 Wails v3、Vue 3 和 BaiduPCS-Go，界面参考最新版百度网盘 Windows 客户端。

[功能特性](#功能特性) · [快速开始](#快速开始) · [开发与构建](#开发与构建) · [常见问题](#常见问题) · [开源许可](#开源许可)

</div>

## 简介

BaiduPCS-Desktop 可以管理网盘文件、上传下载文件夹、创建分享链接和转存他人分享的文件。关闭主窗口后，传输任务可以继续在系统托盘中运行。

项目为独立第三方客户端，与百度不存在官方隶属或授权关系。当前处于开发阶段，支持 **Windows 10/11 x64**；界面与功能仍在持续完善，尚未提供多账号切换、在线播放及同步备份。

## 功能特性

### 账号与文件管理

- **登录入口**：默认扫码，另有手动 Cookie 登录。验证边界见[迁移状态](docs/migration-status.md)。
- **文件浏览**：列表与网格视图、文件搜索、目录导航、前进后退、排序与列宽调整。
- **文件操作**：新建目录、重命名、移动、复制和确认后移入回收站。回收站的[安全验证限制](docs/recycle-verification.md)已单独记录。

### 分享

在「全部」中选中文件或文件夹，使用工具栏或右键菜单创建分享。多选时，两种操作生成的链接不同：

| 操作 | 生成方式 | 默认有效期 | 自动填充提取码 |
| --- | --- | --- | --- |
| 分享 | 最多 100 项合并为一个链接 | 永久有效 | 开启 |
| 批量分享 | 每项一个链接，一次最多 500 项 | 365 天 | 关闭 |

- 两种方式均可选择有效期，使用随机提取码或自定义 4 位英文字母、数字。实际可用期限以网盘服务返回结果为准。
- **普通分享**：创建后自动复制链接，也可生成并复制二维码。切换自动填充选项不会重复创建分享。
- **批量分享**：在右下角查看进度，逐条或批量复制链接。部分失败时可单独重试失败项。
- **我的分享**：查看提取码、复制链接、调整有效期或取消分享。
- **转存和订阅**：管理转存任务，启用、停用或删除分享订阅。

### 上传与下载

- **批量传输**：支持文件、文件夹上传下载，以及拖放上传。
- **任务管理**：暂停、继续、重试、删除任务，分别查看上传和下载的进行中及已完成记录。
- **进度与恢复**：显示传输速度和进度，保存任务状态，支持重启后恢复任务列表。
- **路径与冲突处理**：设置下载目录和同名文件处理方式，从下载任务打开对应保存位置。

### 桌面体验

- **账号与容量**：标题栏显示当前账号头像。将鼠标移到容量条上可查看已用空间、总容量和使用百分比。
- **系统托盘**：关闭窗口后可继续驻留，主动退出时保存任务并停止后台。
- **悬浮窗**：显示上传下载速度，整窗拖动、双击打开主窗口、右键菜单及拖入文件上传，可随时关闭。
- **独立设置窗口**：修改后即时保存设置。主窗口默认尺寸为 1100 × 700 逻辑像素，悬浮窗会记住上次拖动的位置。

**v0.3.0 已完成 Wails v3 与 BaiduPCS-Go 架构迁移。** 已知限制见[迁移状态](docs/migration-status.md)，代码入口、后续计划及历史验收见[开发文档](docs/README.md)。

## 快速开始

### 从源码运行

准备 Windows 10/11 x64、Node.js 24、Go 1.26.12 和 WebView2。安装与 `go.mod` 对应的 Wails CLI，并确保 `go` 和 `wails3` 均可在终端执行：

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
npm ci
npm run build   # 首次运行生成 Go 需要嵌入的 dist/；不生成安装包
npm run dev
```

如果安装后仍找不到 `wails3`，请将 `go env GOBIN` 对应目录（未设置时为 `go env GOPATH` 下的 `bin`）加入 PATH，并重新打开终端或启动终端的开发工具。无需下载独立内核。

### 下载 Windows 版

从 [GitHub Releases](https://github.com/BBplux/BaiduPCS-Desktop/releases/latest) 下载 Windows x64 安装包（`setup.exe`）或便携压缩包（`portable.zip`）。安装后从开始菜单打开，或解压后运行 `BaiduPCS-Desktop.exe`。两者均需要 WebView2。升级前请先处理旧版传输任务并退出旧客户端，勿假设旧任务可以跨版本续传。

启动后点击登录入口，选择扫码或 Cookie 登录；登录后即可浏览文件并创建传输任务。

## 开发与构建

按上面的步骤完成首次初始化后，日常用 `npm run dev` 启动桌面和前端热更新。单独运行 `npm run dev:web` 只启动网页，不具备原生窗口和 Go 服务。

使用隔离数据验证，不使用真实账号配置。例如在新的 PowerShell 会话中：

```powershell
$env:BAIDUPCS_DATA_DIR = Join-Path $env:TEMP ("baidupcs-dev-" + [guid]::NewGuid())
npm run dev
```

日常只运行与改动相关的检查。`npm run build` 检查前端类型并构建资源；`npm run build:go` 额外生成桌面可执行文件。正式发布使用 [Windows 工作流](.github/workflows/release.yml)：推送与 `package.json` 一致的版本标签后自动测试、打包、校验 SHA-256 并发布。手动触发仅构建。

## 技术栈与项目结构

- `main.go`、`internal/app/`：Wails 3.1.0 应用入口、桌面窗口、原生服务及事件。
- `internal/pcs/`、`internal/transfer/`、`internal/sharesync/`：BaiduPCS-Go 接入、传输与转存订阅；准确依赖版本见 `go.mod`。
- `internal/store/`：本地设置及持久化。
- `src/`：Vue 3、TypeScript、Ant Design Vue、Pinia 和 Vue Router；通过 Wails 绑定调用 Go 服务。
- `build/config.yml`：桌面开发启动配置。

## 常见问题

**账号和任务数据保存在哪里？**

默认目录为 `%APPDATA%\BaiduPCS-Desktop`，可通过 `BAIDUPCS_DATA_DIR` 指定其他目录。`accounts.json` 以明文保存登录凭据，`tasks.json` 保存传输记录。退出账号会清除本地登录信息，但不会删除任务记录。反馈问题时请勿上传这两个文件。

**是否能够绕过网盘限速？**

传输能力由上游内核和网盘服务提供，实际速度受账号权益、网络及服务策略影响。本项目不承诺突破服务端限制。

**关闭主窗口后，任务还会继续吗？**

默认关闭窗口后驻留托盘并继续任务，可在设置中调整。主动退出会保存任务并停止内核；下次是否自动继续由设置决定。

**是否支持 macOS 或 Linux？**

当前只针对 Windows x64 开发与验证；上游内核支持的平台不等于本桌面客户端已支持的平台。

## 贡献

欢迎提交问题、功能建议和 Pull Request。反馈时请说明系统环境、复现步骤、预期结果和实际表现；截图与日志请先移除个人信息。

提交代码前，请阅读 [项目约定](AGENTS.md)，运行受影响部分的检查，并保持第三方许可与资源清单完整。新增依赖后请同步核对第三方许可清单。

## 开源许可

本项目**原创代码**采用 [Apache License 2.0](LICENSE)，版权与适用范围见 [NOTICE](NOTICE)。

## 免责声明

本项目仅供学习和研究使用，请勿用于商业用途。使用本工具产生的任何问题与本项目无关。

## 致谢

- [BaiduPCS-Rust](https://github.com/komorebiCarry/BaiduPCS-Rust)：本项目的重要参考
- [BaiduPCS-Go](https://github.com/qjfoidnh/BaiduPCS-Go)：当前网盘内核
- Wails、Vue、Pinia、Ant Design Vue 等开源项目及其贡献者。
