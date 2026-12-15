# ADR-001：Windows 桌面技术栈与工程工具链

- 状态：已接受（P0.1 实测）
- 日期：2026-12-15

## 决定

1. 采用 Wails v2.17.1 + Go 1.27.5 + Vue 3.5.47 / TypeScript 5.9.3 / Vite 8.4.4 的独立工程，模块名 `viralmind`。
2. SQLite 采用 `database/sql` + `modernc.org/sqlite v1.64.0`（无 CGO）。单进程、单连接池、显式 SQL 与编号迁移；不引入 ORM、不引入服务型数据库。
3. Windows 安装包由 Wails NSIS 模板生成，NSIS 3.13；采用用户安装范围，正式发布前补齐签名/哈希说明。
4. 前端图标采用维护中的 `@lucide/vue`；不使用 TDesign 或前端模拟业务存储。TypeScript 从最新 7.0.2 回退到 5.9.3，因为实测 vue-tsc 3.4.1 无法解析 TypeScript 7 的 `./lib/tsc` 导出。

## 理由与实测

- `wails doctor` 显示环境 WebView2 158.0.4370.61、Node 24.20.0、npm 11.19.0 可用。
- SQLite 实测 WAL、foreign_keys、FTS5 trigram、`VACUUM INTO` 备份和空库重开通过；SQLite 3.54.1。
- Wails x64 构建和 NSIS 生成成功，真实应用窗口启动并可重新启动。
- 未变更 Wails/Go/Vue3/TS/SQLite 的冻结架构，亦未引入 WeKnora、Docker、PostgreSQL、Redis 或独立向量库。

## 影响

- 工程目录按规范按需生成，不预建空包；纯 Go SQLite 使 Windows 不需要 gcc/CGO。
- `go.mod` 的 `go 1.26.0` 为模块最低语言版本；实际构建工具链锁定 Go 1.27.5，记录于 BASELINE。
- 真实模型凭据与外部付费调用不在本 ADR 内，仍遵循后续用户配置与授权门禁。
