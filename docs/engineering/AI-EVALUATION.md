# AI 评测与基线记录（P6.1 / A27）

最后更新：2026-12-16

## 当前状态

- **真实连接与链路实测已执行**：用户于 2026-12-16 授权使用 DeepSeek 测试密钥；`deepseek-flash`、`https://api.deepseek.com/v1` 的真实能力探测、真实流式生成、取消、401、3 案例分析→Wiki→pin→生成→迭代→查重→反馈→复盘全链路均通过。原始日志与结论见 `docs/engineering/evidence/P2-P5-live-deepseek*.txt` 与 `P2-P5-live-deepseek.md`。
- **A27a 风格基线已真实执行（2026-12-16）**：LLM 生成 `testset-v2.json`（30 案例、3 产品、20 查询、3 直接生成任务），真实跑 FTS 与 BGE-M3 hybrid 的 Recall@10 与 3 条直接生成，并做了第二次重复（指标完全一致，直接生成文本变化）。**但相关标注是机器生成的草稿，未做人工确认**；三组盲评（无 Wiki 组）、人工 4/5 评分和性能基准仍未完成，A27 仍不标通过。
- 测试密钥只放在仓库外临时文件，由显式 `-tags live_test` 的 opt-in 测试读取，临时库内 DPAPI 加密；未写入源码/文档/git/数据库迁移。日志已扫描不含密钥字面值。

## 已执行（2026-12-16）

| 测试 | 结果 |
|---|---|
| `TestLiveDeepSeekFlashProbe`（模型探测） | PASS：chat / streaming / tools passed；vision skipped（未授权上传）；embedding HTTP 404 skipped；OK=true。 |
| `TestLiveDeepSeekFlashChatTurn`（真实流式单轮） | PASS 14.93s：succeeded、1 条 15 秒创意，逐段时长有效，无证据时标为自主构想。 |
| `TestLiveDeepSeekFlashWorkflow`（真实全链路） | PASS 78.17s：3 条原文→3 条有效分析→8 个 ready Wiki（含 multi_case 合并）→ manual pin + 自动证据 6 条采用→1 个 v1 创意→迭代 v2→本地 4 候选查重→feedback views=0 / transactions=NULL→Review completed/complete 3/3=100%→产品计数 case=3, experience=8, creative=1。 |
| `TestLiveDeepSeekFlashCancelAndUnauthorized` | PASS：无效密钥真实 401→UNAUTHORIZED；真实取消 state=cancelled、creatives=0、CANCELLED。 |

## v2 合成数据集与真实召回基线（2026-12-16）

- 数据集：[docs/engineering/eval/testset-v2.json](eval/testset-v2.json)。由 deepseek-flash 真实 API 分 3 次生成（每次 10 案例）+ 1 次查询生成；共 30 案例（fan/bag/cup 各10）、20 条查询（near_expression 5、cross_category 2、two_char 1、no_relevant 1、normal 11）和 3 条直接生成任务。包含近似重复、恶意提示原文、矛盾/过时做法；**标签为模型草稿，非人工金标准**。
- 真实评测：`TestLiveEvalV2RecallAndDirectGeneration` 两次 PASS（27.30s / 29.53s）；30 案例写入临时 Runtime，先 keyword-only（未分配 embedding），再配置真实 SiliconFlow BAAI/bge-m3 1024 维构建 30 case chunks → active，再 hybrid-rrf；关闭 auto analyze/wiki，排除额外模型调用。
- **Recall@10（19 条有相关集合查询的宏平均）**：FTS = **61.84%**；BGE-M3 hybrid = **96.93%**。由于 current scope 只有 10 个候选会让 Recall@10 饱和，另跑 scope 忽略的全局 30 案例基线（`globalFts`/`globalHybrid`，命中列表与 scoped 不同），宏平均仍为 61.84% / 96.93%。源 ID/revision/产品范围校验：0 个问题（100%）。
- **零相关查询 q19（汽车轮胎胎压）误引**：FTS 0 条命中（0/1）；hybrid 仍返回 10 条（1/1，误引率 100%，样本只有1）。这是当前无相关性阈值导致的真实问题，不能隐藏。
- **直接生成基线**：3/3 成功，真实 deepseek-flash 无检索上下文输出，完整存入 `results-v2-live.json`，未人工评分（不可据此声称可采用率）。
- **重复波动**：同数据集同模型重复第2次（`results-v2-live-run2.json`）：FTS/hybrid Recall 宏平均均完全一致（61.84% / 96.93%），各查询 Recall 变化 0 条；全局 hybrid 命中集合 20 条中 3 条变化但 Recall 相同；直接生成 3 条文本全部不同（LLM 采样）且 3/3 成功。重复对比：[results-v2-repeat-summary.json](eval/results-v2-repeat-summary.json)。
- 原始逐查询结果与完整输出（第1次）：[results-v2-live-run1.json](eval/results-v2-live-run1.json)（另保留旧路径 results-v2-live.json）、第2次 [results-v2-live-run2.json](eval/results-v2-live-run2.json)、[P6.1-live-eval-v2.txt](evidence/P6.1-live-eval-v2.txt)。

## 真实测试发现的缺陷及修复


1. Wiki 归纳 `finish_reason=length` 导致空/截断 JSON（原 1800/4096 预算）。将归纳 max_tokens 提高为 8192，并限制 operations≤5、字段尽量精简。修复后真实全链路成功；原有 schema/证据校验没有放松。
2. 生成阶段 `searchWikiHits` / `wikiScopeAllowed` 在打开 SQLite rows 时重入同一单连接导致死锁。改为先收集/关闭后范围查询，并新增 `TestWikiEvidenceSearchDoesNotDeadlockWithScopeLookup`。修复后真实全链路 78 秒结束。

## A27 / A27a 仍缺的正式评测

1. `testset-v2.json` 的 30 案例/20 查询/3 生成任务已生成并用于一次真实基线；但其相关集合与查询类型为 LLM 草稿，**未人工确认/冻结**；`testset-v1.json` 保留为小型独立集。
2. 对同一模型、产品、输出条数目标分别跑直接生成、基础检索、原文+Wiki 三组（目前无 Wiki 组）；两次重复已做且检索指标稳定（直接生成文本变化），仍无人工盲评。
3. 人工盲评并记录样本数、模型、prompt/schema、失败样本；商品适配、创意差异、叙事完整、知识利用的评分；可采用率、改稿耗时、事实错误、同批重复、引用支持结论抽检。
4. Recall@10 按人工相关集合宏平均、按案例去重并记录每项分母；零相关查询误引率单列；相关项>10 时记录理论上限；范围/版本真实性 100% 校验；复盘覆盖与实际处理 100% 一致。
5. 性能基准与阈值须在文档中给定并保存原始输出，不能静默下调。

没有执行/没有人工评分的部分保持未通过；解除授权阻塞不等于 A27 达标。Recall@10 的机器标注基线及两次重复已记录（见上），但人工确认的相关集合、人工盲评评分、三组对照与价格/延迟性能基准尚未执行。
