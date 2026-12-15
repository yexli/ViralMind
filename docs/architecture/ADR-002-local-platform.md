# ADR-002：本地平台基础实现（P0.2）

- 状态：已接受并实测
- 日期：2026-12-15

## 决定

1. **数据目录**：`ResolvePaths` 从 `%LOCALAPPDATA%` 派生 `ViralMind/`，创建 db/assets/products/logs/backups/tmp/credentials 子目录；`VIRALMIND_DATA_DIR` 只用于测试/诊断隔离。路径校验 `WithinRoot` 防止外部路径逃逸。
2. **单实例**：在打开数据库之前持有 Windows named mutex（`Local\ViralMind.AI.v1.3.1.Instance`，测试用唯一名称）。第二个进程收到 `ErrAlreadyRunning`，显示原生提示后退出，不会打开第二份数据库。
3. **凭据**：定义 `credentials.Store` 端口，生产使用 Windows DPAPI 当前用户范围（`CryptProtectData`/`CryptUnprotectData`，禁止 UI 提示）加密后保存到 `credentials/<ref>.dpapi`。SQLite 只保存 ref。未选 Credential Manager 的原因是 P0 无额外 C 依赖即可通过 DPAPI 达到相同用户级保护；该选择记录于此 ADR，并在接口下可替换。DPAPI 失败不改写数据库配置。
4. **日志**：`log/slog` JSON 输出到轮转文件（2 MiB × 4），handler 层对消息和属性做密钥形状脱敏；不记录原文与完整请求。错误消息在任务表中一行化并截断 500 rune。
5. **持久任务**：SQLite `jobs` / `job_items` 为唯一事实来源；租约 owner/token/until、CAS 完成、fencing token、指数退避+抖动、Retry-After、显式暂停原因、取消请求、检查点子项。空转/长网络不持有写事务。关闭时 worker 取消并 `Release` 回 queued，不消耗尝试次数；下次启动 `RecoverOnStartup` 回收 running 残留。
6. **SQL 迁移**：`migrations/NNNN_name.sql` embed 进 Go，排序唯一版本号；每个迁移一个事务；已应用版本写入 `schema_migrations`；已有库升级前通过 `VACUUM INTO` 生成快照，快照失败则中止迁移。

## 证据

- `docs/engineering/evidence/P0.2-go-test.txt`、`P0.2-go-vet.txt`、`P0.2-evidence.md`。
- 所有测试使用临时目录；不读取/写入真实用户数据与真实密钥。
