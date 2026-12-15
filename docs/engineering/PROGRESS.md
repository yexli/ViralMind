# 开发进度

最后更新：2026-12-15（Asia/Shanghai）

当前状态：P0.1 已通过工程门禁并记为 DONE；P0.2 进行中。真实外部模型、实机安装与最终发布验收仍待后续工作包。所有结论只对应实际运行过的命令与产物。

| 工作包 | 状态 | 测试证据 | 阻塞 |
|---|---|---|---|
| P0.1 新仓库、版本锁定与 Windows Wails 骨架 | DONE | `docs/engineering/evidence/P0.1-*`；SQLite 测试、npm build/test、wails doctor、Wails x64 + NSIS 构建、真实启动重启 | 无 |
| P0.2 本地存储、迁移、任务及平台基础 | IN_PROGRESS | 待追加 | — |
| P1.1 产品、图片与多标签 | NOT_STARTED | — | — |
| P1.2 案例与版本、标签、批量录入 | NOT_STARTED | — | — |
| P2.1 全文检索、索引生命周期 | NOT_STARTED | — | — |
| P2.2 模型配置与 OpenAI 兼容适配 | NOT_STARTED | — | — |
| P2.3 向量、混合检索与引用 | NOT_STARTED | — | — |
| P3.1 桌面三栏工作台与基础 RAG 创意 | NOT_STARTED | — | — |
| P4.1 原始案例结构化分析 | NOT_STARTED | — | — |
| P4.2 自研 Wiki 增量归纳 | NOT_STARTED | — | — |
| P4.3 动态创意画像和知识档案 | NOT_STARTED | — | — |
| P5.1 领域 Agent 与指定参考/创新强度 | NOT_STARTED | — | — |
| P5.2 完整深度复盘 | NOT_STARTED | — | — |
| P5.3 差异化查重与创意迭代 | NOT_STARTED | — | — |
| P5.4 实际效果反馈 | NOT_STARTED | — | — |
| P6.1 完整 UI、业务回归与 AI 评测 | NOT_STARTED | — | — |
| P6.2 Windows 安装、备份恢复与发布 | NOT_STARTED | — | — |

## P0.1 完成记录（2026-12-15）

- **范围**：在 `ViralMind-v1.3.1-final` 全新初始化独立 Git 仓库（无既有 `.git`，未覆盖旧项目）；读取并保留全部规范/冻结原型；引入 Wails v2.17.1 官方 Vue-TS 骨架；模块名 `viralmind`。没有 clone/fork WeKnora。
- **版本**：Go 1.27.5、Wails v2.17.1、Node 24.20.0、npm 11.19.0、Vue 3.5.47、Vite 8.4.4、TypeScript 5.9.3、Pinia 4.1.0、Vue Router 5.7.1、@lucide/vue 1.92.0、modernc.org/sqlite v1.64.0（SQLite 3.54.1）、NSIS 3.13。锁文件：`go.mod`/`go.sum`/`frontend/package-lock.json`。
- **变更文件**：`main.go`、`app.go`、`wails.json`、`internal/store/sqlite/db.go`、`db_test.go`、`frontend/{package.json,package-lock.json,vite.config.ts,index.html,src/*}`、`scripts/{test,build}.ps1`、`.github/workflows/ci.yml`、`docs/engineering/{BASELINE,PROGRESS,DEPENDENCIES}.md`、`docs/architecture/ADR-001-toolchain.md`。P0.1 业务占位页仅为白板启动壳，后续会被正式三栏工作台替换。
- **命令与结果**：
  - `go test ./internal/store/sqlite -v`：退出码 0；WAL、外键、FTS5 trigram、恶意引号参数化、`VACUUM INTO` 备份重开、空库关闭重开仍 0 业务表全部通过（SQLite 3.54.1）。日志 `docs/engineering/evidence/P0.1-sqlite-test.txt`。
  - `cd frontend; npm run build`：退出码 0（`vue-tsc --noEmit` + `vite build`）。日志 `docs/engineering/evidence/P0.1-npm-build.txt`。`npm test`：1 个文件 1 个烟测通过；后续测试将在各工作包增加。
  - `wails doctor`：退出码 0，检测 WebView2 158.0.4370.61、Node/npm、Go、NSIS 3.13；日志 `docs/engineering/evidence/P0.1-wails-doctor.txt`。
  - `wails build -platform windows/amd64 -s -clean -nsis -installscope user -webview2 embed`：退出码 0。生成 `build/bin/ViralMind.exe`（约 12.2 MB）及 `build/bin/ViralMind-amd64-installer.exe`（约 7.7 MB）；日志 `docs/engineering/evidence/P0.1-wails-build.txt`。**未在 P0.1 执行安装，留 P6.2。**
  - 真实启动 `ViralMind.exe`：进程存活，主窗口标题 `ViralMind AI`，窗口截图 `P0.1-wails-empty-start.webp`；关闭后二次启动成功，`P0.1-real-start-restart.txt`。
- **验收**：A01 通过（独立 Wails 启动，无服务依赖，版本锁定，SQLite WAL/FTS5 实测）；A02a 通过（空库全新/重开 0 业务表；真实 Wails 首启/重启；P0.1 壳无业务样本）。
- **风险/限制**：安装包未签名、未做安装/升级/卸载；UI 为 P0.1 白板启动壳，正式三栏在 P3.1 实现；真实外部模型质量和 DPI 截图对照未开始。

## 下一步

P0.2：编号 SQL 迁移、数据库连接与事务、单实例、本地目录、图片基础、任务队列（lease/暂停/取消/重试/恢复）、凭据抽象（DPAPI 保护测试）、脱敏日志；补 A09a/A26a 证据后继续 P1.1。

## v1.3.1 设计交付

产品方案与静态展示基准已定稿。原型目录、示例配置、固定数据与页面跳转仅用于展示，不计入任何业务验收；生产初始库为空。
