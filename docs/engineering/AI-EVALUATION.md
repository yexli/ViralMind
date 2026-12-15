# AI 评测与基线记录（P6.1 / A27）

最后更新：2026-12-16

## 当前状态

- **真实连接与链路实测已执行**：用户于 2026-12-16 授权使用 DeepSeek 测试密钥；`deepseek-flash`、`https://api.deepseek.com/v1` 的真实能力探测、真实流式生成、取消、401、3 案例分析→Wiki→pin→生成→迭代→查重→反馈→复盘全链路均通过。原始日志与结论见 `docs/engineering/evidence/P2-P5-live-deepseek*.txt` 与 `P2-P5-live-deepseek.md`。
- **A27 / A27a 的正式评测尚未执行**：没有按 ACCEPTANCE 的 AI 评估章节完成 ≥30 个原始案例、≥20 项查询/任务、三组盲评、人工 4/5 评分、Recall@10 和波动重复运行。不能把“链路通过”写成“AI 质量达标”。
- 测试密钥只放在仓库外临时文件，由显式 `-tags live_test` 的 opt-in 测试读取，临时库内 DPAPI 加密；未写入源码/文档/git/数据库迁移。日志已扫描不含密钥字面值。

## 已执行（2026-12-16）

| 测试 | 结果 |
|---|---|
| `TestLiveDeepSeekFlashProbe`（模型探测） | PASS：chat / streaming / tools passed；vision skipped（未授权上传）；embedding HTTP 404 skipped；OK=true。 |
| `TestLiveDeepSeekFlashChatTurn`（真实流式单轮） | PASS 14.93s：succeeded、1 条 15 秒创意，逐段时长有效，无证据时标为自主构想。 |
| `TestLiveDeepSeekFlashWorkflow`（真实全链路） | PASS 78.17s：3 条原文→3 条有效分析→8 个 ready Wiki（含 multi_case 合并）→ manual pin + 自动证据 6 条采用→1 个 v1 创意→迭代 v2→本地 4 候选查重→feedback views=0 / transactions=NULL→Review completed/complete 3/3=100%→产品计数 case=3, experience=8, creative=1。 |
| `TestLiveDeepSeekFlashCancelAndUnauthorized` | PASS：无效密钥真实 401→UNAUTHORIZED；真实取消 state=cancelled、creatives=0、CANCELLED。 |

## 真实测试发现的缺陷及修复

1. Wiki 归纳 `finish_reason=length` 导致空/截断 JSON（原 1800/4096 预算）。将归纳 max_tokens 提高为 8192，并限制 operations≤5、字段尽量精简。修复后真实全链路成功；原有 schema/证据校验没有放松。
2. 生成阶段 `searchWikiHits` / `wikiScopeAllowed` 在打开 SQLite rows 时重入同一单连接导致死锁。改为先收集/关闭后范围查询，并新增 `TestWikiEvidenceSearchDoesNotDeadlockWithScopeLookup`。修复后真实全链路 78 秒结束。

## A27 / A27a 仍缺的正式评测

1. 使用 `docs/engineering/eval/testset-v1.json` 的独立合成集（当前 8 案例/3 任务；A27 要求至少 30 个原始案例、20 项查询/任务、3 类产品）扩展并冻结正式版本。
2. 对同一模型、产品、输出条数目标分别跑直接生成、基础检索、原文+Wiki 三组；至少两次重复观察波动。
3. 人工盲评并记录样本数、模型、prompt/schema、失败样本；商品适配、创意差异、叙事完整、知识利用的评分；可采用率、改稿耗时、事实错误、同批重复、引用支持结论抽检。
4. Recall@10 按人工相关集合宏平均、按案例去重并记录每项分母；零相关查询误引率单列；相关项>10 时记录理论上限；范围/版本真实性 100% 校验；复盘覆盖与实际处理 100% 一致。
5. 性能基准与阈值须在文档中给定并保存原始输出，不能静默下调。

没有执行/没有人工评分的部分保持未通过；解除授权阻塞不等于 A27 达标。Retrieval quality 的具体人工分数、Recall@10、价格/延迟基准尚未记录。
