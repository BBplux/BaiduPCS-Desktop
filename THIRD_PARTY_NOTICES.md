# 第三方声明

BaiduPCS-Desktop 的原创代码和文档采用 [Apache-2.0](LICENSE)。第三方组件、图片、图标、标识和字体保留各自的版权及许可条件，不因被本项目使用而重新授权。

## Go 内核与桌面框架

当前分支通过 Wails 在进程内调用 BaiduPCS-Go。依赖版本及校验信息见 [go.mod](go.mod) 和 [go.sum](go.sum)。以下是主要组件随模块提供的许可原文：

- [BaiduPCS-Go](licenses/BaiduPCS-Go-LICENSE)
- [baidu-tools](licenses/baidu-tools-LICENSE)
- [Baidu-Login](licenses/Baidu-Login-LICENSE)
- [Wails](licenses/wails-LICENSE)

## JavaScript 依赖

构建前运行 `npm run licenses:generate`，依据锁定文件和本机安装的非开发依赖生成 [licenses/npm-THIRD-PARTY-NOTICES.txt](licenses/npm-THIRD-PARTY-NOTICES.txt)，保留包名、版本、来源、许可声明及可取得的原始许可文本。清单是保守的依赖范围，部分包可能在构建时被裁剪。

主要组件包括 @wailsio/runtime、Vue、Vue Router、Pinia、Ant Design Vue 和 Ant Design Icons。部分 npm 包没有随包附带许可文件，补充来源如下：

- Ant Design Icons：保留 [原许可](licenses/ant-design-icons-LICENSE)。
- array-tree-filter：保留 [上游许可](licenses/array-tree-filter-LICENSE)，来源为 [上游 LICENSE](https://github.com/afc163/array-tree-filter/blob/master/LICENSE)。
- dom-scroll-into-view：上游包和 README 声明为 MIT，但没有独立许可文件；[声明记录](licenses/dom-scroll-into-view-NOTICE) 保留原有信息，没有自行补写版权人。
- Rolldown 平台绑定：使用同项目随包提供的 LICENSE，收入依赖清单。

## 百度网盘静态资源

界面参考最新版百度网盘。项目使用的部分文件类型图标、操作图标、空态图片、标识、程序及托盘图标、图标字体属于百度或相应权利人，主要位于 `src/assets/official/` 和 `build/appicon/`。

资源清单、权属归属及 SHA-256 校验值见 [official-assets-manifest.json](docs/official-assets-manifest.json)，对应使用位置见 [assets.md](docs/assets.md)。本项目的 Apache-2.0 许可不覆盖这些资源，也不授予第三方商标或专有资源的使用、修改及再分发权；再分发应另行取得适用授权或替换为可合法分发的资源。

本项目是独立第三方客户端，并非百度官方产品。

## 随包许可文件

发布前核对实际构建包含的 Go 和前端依赖，补齐对应许可文件。更新依赖时重新生成 npm 许可清单，保留原始版权和声明。
