# 开发进度

最后更新：2026-12-15（Asia/Shanghai）

当前状态：P0.1、P0.2 已通过工程门禁并记为 DONE；P1.1 进行中。真实外部模型、实机安装与最终发布验收仍待后续工作包。所有结论只对应实际运行过的命令与产物。

| 工作包 | 状态 | 测试证据 | 阻塞 |
|---|---|---|---|
| P0.1 新仓库、版本锁定与 Windows Wails 骨架 | DONE | `docs/engineering/evidence/P0.1-*`；SQLite 测试、npm build/test、wails doctor、Wails x64 + NSIS 构建、真实启动重启 | 无 |
| P0.2 本地存储、迁移、任务及平台基础 | DONE | `P0.2-go-test.txt`、`P0.2-go-vet.txt`、`P0.2-evidence.md`；迁移/备份/DPAPI/日志脱敏/租约 worker/恢复通过 | 无 |
| P1.1 产品、图片与多标签 | IN_PROGRESS | 待追加 | — |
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

P1.1：产品图片真实验证/存储、产品档案 CRUD 与多标签、已确认卖点/禁用条目/产品修订、关联依赖删除保护、产品库和编辑弹窗真实 UI；通过 A03 后继续 P1.2。

## P0.2 完成记录（2026-12-15）

- **范围**：编号 SQL 迁移器（`0001_foundation.sql`）、SQLite 独占连接/写事务/备份、路径布局与 `WithinRoot`、Windows named mutex 单实例、DPAPI 凭据存储、脱敏轮转 JSON 日志、持久任务 store + worker。
- **主要文件**：`internal/store/sqlite/{migrations.go,migrations/*.sql,db.go}`、`internal/tasks/{store.go,worker.go,store_test.go,worker_test.go}`、`internal/platform/{paths.go,singleinstance_windows.go,messagebox_windows.go,*_test.go}`、`internal/platform/credentials/{store.go,dpapi_windows.go,credential_test.go}`、`internal/platform/logging/{logging.go,logging_test.go}`、`internal/app/{runtime.go,runtime_test.go}`、`app.go`、`main.go`、`docs/architecture/ADR-002-local-platform.md`。
- **迁移**：`schema_migrations` 记录版本；首个迁移含 settings 默认值（default.mode/scope/strength/quantity、auto.analyze、auto.wiki、vision.upload_enabled）与 jobs/job_items 表。已有库存在待迁移项时先 `VACUUM INTO` 快照，失败即中止。重复执行应用 0 条。
- **命令与结果**：
  - `go test ./... -count=1 -v` → 退出码 0；详见 `docs/engineering/evidence/P0.2-go-test.txt`（sqlite 4、tasks 9、platform 3、credentials 1、logging 4、app 2 项）。
  - `go vet ./...` → 退出码 0；`docs/engineering/evidence/P0.2-go-vet.txt`。
  - 前端 `npm test`、`npm run build` → 退出码 0（`P0.2-frontend-test.txt` / `P0.2-frontend-build.txt`）。
  - 真实启动测试（隔离临时数据目录）：启动窗口标题 `ViralMind AI`，日志 `app.ready` 记录 `schemaVersion=1, migrationsApplied=1`；窗口关闭退出码 0，日志 `app.closed`；关闭后 `db/viralmind.sqlite` 49152 bytes、WAL 已合并。详见 `P0.2-evidence.md`。
- **验收**：A09a PASS（领取/过期租约/取消/暂停/幂等/重启恢复/原子完成/并发上限，无长事务；内存假实现未进入生产）；A26a PASS（凭据端口 + DPAPI 加密不落明文 + ref 校验 + 日志脱敏 + 数据目录边界；单实例真实主进程链路已接线，单元实测互斥）。
- **未验证/限制**：未执行 `go test -race`（本机无 gcc，Windows race 需 CGO），将补入最终验收风险；真实模型、安装包实装仍待后续。DPAPI 为当前 Windows 用户范围，更换 Windows 用户需重配凭据。


## v1.3.1 设计交付

产品方案与静态展示基准已定稿。原型目录、示例配置、固定数据与页面跳转仅用于展示，不计入任何业务验收；生产初始库为空。
