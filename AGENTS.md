# ViralMind AI · 开发者 / AI 编程代理规范

适用于任何开发者、IDE 或 coding agent。先阅读 `docs/PRODUCT.md`、`docs/IMPLEMENTATION.md`、`docs/architecture/REPOSITORY.md`、`docs/architecture/DATA-CONTRACT.md`、`docs/engineering/EXECUTION.md`、`WORKPACKAGES.json`、`ACCEPTANCE.md`、`UI-ACCEPTANCE.md`、`PROGRESS.md`（后五个在 engineering 内）和最终 HTML 原型。

1. 全新独立项目：禁止 WeKnora clone/fork、运行依赖及重复服务；不使用 Docker/PostgreSQL/Redis/独立向量库。仅必要开源组件，锁定依赖，记录许可证及兼容性。
2. Windows 优先，Wails v2 + Go + Vue3/TS + SQLite；若实测不兼容先提交 ADR，重大选型变更需用户批准。新建工程不等于复制原型脚本；生产数据只能由 Go/SQLite 持久化，不使用 localStorage 存业务数据。
3. HTML 是冻结 UI 基准，三栏原位、右栏常驻无关闭按钮，三个业务页面和九项扩展不缩水、不擅自扩展。去除 WeKnora/模拟字样，生产初始为空。对话、复盘、归纳和查重必须真正实现；测试替身不得出现在生产。
4. 先读代码、确认真实 API，再改最小必要范围。模块依赖单向，核心不依赖 Wails。AI 结果需 schema 和 evidence 校验，原始案例不可被生成内容污染。任务必须幂等、可恢复、可取消；源修订/删除同步使旧索引和经验失效。
5. 不提交 API 密钥、个人资料、业务数据库、原型导入数据或日志。无任意命令/外部网页 Agent 工具。授权范围内可执行本地开发与测试；破坏性操作、外部费用、远程推送和发布需确认。
6. 从依赖已满足的未完成工作包开始；真实测试后记录证据。未验证只能标 IMPLEMENTED_UNVERIFIED，不能标 DONE。维护 PROGRESS.md，开发中断后以 Git 和实际结果恢复。不要编造执行、测试或运行结果。
7. 普通开发可连续推进，无需逐项确认；不得跳过门禁；阻塞则记录原因并可继续无依赖的任务。首轮先 P0.1，后续按 DAG 执行。交付时列出变更、测试、失败项和下一任务。
