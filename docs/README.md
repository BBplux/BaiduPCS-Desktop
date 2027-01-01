# 开发文档

启动和构建见[项目说明](../README.md#快速开始)。v0.3.0 已完成架构迁移，使用 Wails、Vue 和 BaiduPCS-Go，功能范围与实际验收分开记录。

| 要查的内容 | 文档 |
| --- | --- |
| 产品范围、暂缓事项 | [需求与约束](requirements.md) · [文件预览](file-preview.md) · [回收站安全验证](recycle-verification.md) |
| 哪些能力已验收、哪些仍需测试 | [迁移状态](migration-status.md) · [界面复核](ui-style-audit.md) |
| 图片、字体和图标的来源与校验 | [资源维护](assets.md) · [第三方许可](../THIRD_PARTY_NOTICES.md) |

## 代码入口

| 目录 | 职责 |
| --- | --- |
| `src/views`、`src/components` | 页面和界面组件 |
| `src/composables`、`src/store.ts` | Vue 交互逻辑和跨页面状态 |
| `src/utils` | 文件类型与排序、格式化、分享链接、传输任务计算等可复用逻辑 |
| `src/api.ts`、`src/types.ts`、`internal/app` | 桌面调用、命令契约及 Go 分发；`src/bindings` 由 Wails 生成 |
| `internal/pcs`、`internal/transfer`、`internal/sharesync`、`internal/store` | 网盘访问、传输调度、分享同步、本地存储 |

目录与搜索各请求一次完整列表，前端每次展示 100 条。目录在分页前排序，搜索保留返回顺序。分享和回收站使用各自的服务端分页。

## 历史资料

[界面参考](history/ui-reference.md)、[传输验收](history/transfer-acceptance.md)和[验证记录](history/validation.md)仅说明当时的实现。旧测试命令不适用于当前分支。

旧内核取消下载问题、Go 迁移调研、旧版发布说明及配套脚本保留在迁移前的 Git 提交 `f2b3b18`。用 `git ls-tree --name-only f2b3b18:docs` 查找文件，再用 `git show f2b3b18:docs/go-backend-migration.md` 等命令查看。
