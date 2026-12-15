# 开发进度

最后更新：2026-12-16（Asia/Shanghai）

当前状态：P0.1、P0.2 已 DONE。其余 15 个工作包仍为 IN_PROGRESS：所有工作包已有后端实现/测试与前端界面接入（task-1..4 完成；前端 typecheck、95 tests、build 通过），最新 Wails 全量构建成功并生成 exe 与 NSIS 安装包，真实启动 schema 12、安装→启动→卸载冒烟通过。2026-12-16 已用用户授权的 DeepSeek Flash 测试密钥完成真实能力探测（chat/streaming/tools passed；embedding HTTP 404 skipped；vision 未授权 skipped）、真实 401、真实取消与全链路（3 案例分析→8 个 Wiki→manual pin→v1 创意→v2 迭代→查重→feedback 0/NULL→Review 3/3 100%，78.17s）通过；真实测试暴露的 Wiki token 截断与 SQLite 单连接死锁已修复并加回归。另用用户授权的 SiliconFlow 测试密钥实测 `BAAI/bge-m3`：embedding passed 维度 1024，SwitchToProfile→rebuild job→active（5/5 chunks 含 1 Wiki；联合全链路 10/10 含 7 Wiki）→hybrid-rrf 语义查 3 条相关命中，Wiki 语义候选 0.70391 命中；真实 reranker 重排通过。**已完成**：P5.1 受限白名单 tool-call Agent（仅 search_cases/search_wiki，2轮4调用，联合全链路 PASS 63.11s，3次真实工具调用 added 2+3+2，A14 PASS）；Wiki chunks 已入向量并由中文搜索/工具使用；A19 模型四维结构复核 + A20 模型综合复盘真实通过（联合全链路 PASS 101.29s：AI insights=4；review findings=5/recommendations=4）。**尚未完成**：A27 正式盲评/基线（真实连接已验）、原生 Wails 点击 E2E、全部 UI-ACCEPTANCE/DPI 对照；因此不将剩余工作包标 DONE。

| 工作包 | 状态 | 测试证据 | 阻塞/未验证 |
|---|---|---|---|
| P0.1 新仓库、版本锁定与 Windows Wails 骨架 | DONE | evidence/P0.1-* | 无 |
| P0.2 本地存储、迁移、任务及平台基础 | DONE | evidence/P0.2-* | 无 |
| P1.1 产品、图片与多标签 | IN_PROGRESS | 后端单测 + 产品 UI tests 全通过 | 未做原生 Wails 点击 E2E |
| P1.2 案例与版本、标签、批量录入 | IN_PROGRESS | knowledge/batch 单测 + 知识库/批量 UI tests（95 tests 一部分） | 原生点击 E2E |
| P2.1 全文检索、索引生命周期 | IN_PROGRESS | FTS/短词/标签/search 生命周期单测 + 知识库真实搜索 UI | 原生点击 E2E |
| P2.2 模型配置与 OpenAI 兼容适配 | IN_PROGRESS | model/settings 单测 + 模型管理 UI tests；DeepSeek Flash 真实 probe/stream/cancel/401 通过；DPAPI/掩码 | 原生 UI 点击未做；embedding 404，vision 未授权 |
| P2.3 向量、混合检索与引用 | IN_PROGRESS | 真实 BGE-M3：1024维；5/5 chunks（含Wiki）→active，联合10/10含7Wiki；真实 WikiVectorCandidates 0.70391；hybrid-rrf 3语义命中 + 真实 reranker 重排；解绑降级/关键词回退；Wiki 关键词+向量 RRF 已接工具 | A08/A15 等统一 UI 回归未全部关闭 |
| P3.1 桌面三栏工作台与基础 RAG 创意 | IN_PROGRESS | creative 后端 + 三栏/流式/取消/重试/证据 UI tests；DeepSeek Flash 真实 v1/v2 通过 | A27a 正式基线未做；无原生点击 E2E |
| P4.1 原始案例结构化分析 | IN_PROGRESS | analysis/evidence/CAS/重试测试 + 案例/分析 UI tests；DeepSeek Flash 真实 3 案例通过 | 统计性质量评测未做 |
| P4.2 自研 Wiki 增量归纳 | IN_PROGRESS | wiki 合并/忽略/冲突/回滚/失效/修复测试 + Wiki UI tests；真实 8 个 ready Wiki（含 multi_case） | 真实测试修 token 截断后通过；质量未统计 |
| P4.3 动态创意画像和知识档案 | IN_PROGRESS | ProfileGet 六类/分母/未分类/失败测试 + 产品/右栏画像 UI tests + 产品三 tab | 原生点击 E2E |
| P5.1 领域 Agent 与指定参考/创新强度 | IN_PROGRESS | 白名单只读工具循环：2轮/4调用/8证据/60s，严格schema；真实 DeepSeek Flash tool_calls 3次（search_cases added1→search_wiki added4→search_cases added0）并用7条证据成功生成；pin 范围/版本测试 | 无任意工具；UI原生E2E仍缺；A15-18未全部关闭 |
| P5.2 完整深度复盘 | IN_PROGRESS | 冻结快照/覆盖/失败/过期/暂停恢复取消；真实 DeepSeek 模型综合 summary+5 findings+4 recs（review-synthesis-v1），失败降级；UI 显示限制 | 原生 E2E；A09/A20 完整收口等 |
| P5.3 差异化查重与创意迭代 | IN_PROGRESS | 本地四维候选 + 真实 DeepSeek AI 结构复核（4候选×四维 reason+差异建议，compare-ai-v1，失败回退）；迭代/证据/UI tests | 原生 E2E；其余迭代方向只做契约测试 |
| P5.4 实际效果反馈 | IN_PROGRESS | 版本关联/零与未填/多次观察/删除测试 + 反馈 modal UI tests | 原生点击 E2E |
| P6.1 完整 UI、业务回归与 AI 评测 | IN_PROGRESS | v2 30案例/20查询/3生成 Recall：FTS 61.84% vs BGE-M3 hybrid 96.93%，两次重复召回完全一致；29 PNG +4 原生Wails窗口webp；95 tests；真实全链路 | 人工盲评/Wiki组/性能基准未做；hybrid零相关误引1/1；native全流程与真实Windows125%DPI未做 |
| P6.2 Windows 安装、备份恢复与发布 | IN_PROGRESS | backup 测试；Wails 全量构建成功；真实启动 schema12；NSIS 静默安装→启动→卸载通过 | 包未签名（已记录 SHA256，未发布）；未做完整 A01–A27 最终回归 |

## 2026-12-16 集成结果（上表与下文为准）

- **前端 task-3/task-4**：知识库案例/批量/Wiki/分析、模型管理、画像（产品详情 + 工作台右栏）、pins、继续优化（六方向+自定义）、本地四维查重、效果反馈（未填 vs 0）、深度复盘、知识任务、备份恢复、产品三 tab 均接真实 API；`npm run typecheck` 0；`npm test` **18 files / 95 tests passed**；`npm run build` 0（2339 modules，CSS 55.77kB，JS 372.86kB）。Playwright headless Edge 静态桥冒烟无 console error；原 22 张 + 2026-12-16 增 6 张 DPI 静态桥与 1 张真实后端浏览器截图（共 29 PNG）在 docs/engineering/screenshots（前两类为合成 fixture）。
- **Wails 全量构建**：`wails build -platform windows/amd64 -clean -nsis -installscope user -webview2 embed` exit 0；生成包含 P5.1 Agent、Wiki 向量、A19 AI 查重与 A20 模型综合的最终重建版 `build/bin/ViralMind.exe` 19,902,464 bytes (SHA256 6d7cbeb2…1206) 与 `build/bin/ViralMind-amd64-installer.exe` 10,880,050 bytes (SHA256 1d91ab65…4eeb)；此前重建修复了真实模型暴露的 Wiki token 截断与 SQLite 死锁；本次加入 A19/A20 并复跑真实启动/安装卸载；重新生成 `frontend/wailsjs`（包含 StudioSetPins、StudioCreativeIterate、ReviewStart、BackupCreate、TaskList、ProfileGet 等）；日志 evidence/P6.2-wails-build.txt。
- **真实启动**：隔离数据目录启动最新 exe，窗口标题 ViralMind AI，日志 `app.ready schemaVersion=12 migrationsApplied=12`，`CloseMainWindow` 后 0.5s 退出并记录 app.closed；evidence/P6.2-real-start.txt。
- **NSIS 实装冒烟**（重建后已复跑）：静默安装 exit 0 → 实际路径 `C:\Users\叶子\AppData\Local\Programs\ViralMind AI`（产品名带空格）→ 快捷方式存在 → 已安装 exe 启动、schema 12、标题正常、关闭 → uninstall.exe /S exit 0 → 安装目录与两个快捷方式消失 → `%LOCALAPPDATA%\ViralMind` 用户数据仍存在；evidence/P6.2-install-uninstall.txt。未做签名校验（包未签名）与升级/回滚实装。
- **最终 Go 门禁**：全量 `go test ./... -count=1 -v` **64 pass / 0 fail / 0 skip**（evidence/P1-P5-go-test.txt，2026-12-16 加入 A02 重启回读与 A19/A20 测试后）；`go vet ./...` 退出 0（P1-P5-go-vet.txt）。前端 95 tests、typecheck、build 见上。
- **仍未验证/阻塞**：A27 正式三组盲评/基线（真实连接与链路已验，见下节）；真实 Wails 窗口的完整点击/E2E 流程（仅 HTTP DevServer 浏览器级烟雾通过）；`go test -race`（本机无 gcc）；Windows 原生 125% DPI 实机窗口截图（已有 3 视口×2 DPR Chromium 模拟）。上述均不能声称通过。

## A23 视口/DPR 截图与真实后端浏览器烟测（2026-12-16）

- 新增 `frontend/e2e/a23-dpi-static-bridge.cjs`：1366×768、1440×900、1920×1080 × DPR 1/1.25（Chromium deviceScaleFactor 模拟）共 6 张工作台截图；6/6 issues=[]、consoleErrors=[]；三栏 280 / 动态 / 350，无 overflow/overlap。证据 `docs/engineering/screenshots/a23-workspace-*.png`、`docs/engineering/evidence/A23-dpi-measurements.json`、A23-dpi-screenshots.md。
- 尝试对真实 exe 的 WebView2 挂 CDP 失败（9333 ECONNREFUSED；环境变量被 webviewloader 重写，不修改生产代码）。改用 `wails dev` HTTP DevServer（localhost:34115）无 mock bridge 的 Playwright 浏览器烟测：真实 GetHealth ready/schema12，经 UI 新建产品并 ProductList 回读（8 步通过），另 1 张截图。*不是* native 窗口点击 E2E。
- 后续 CUA 真实窗口 UIA 验证补 4 张实机 webp（`a23-native-window-*.webp`）：Invoke 产品库→新增产品→setValue 名称/标签→Toggle 确认→保存出现必填错误「请先选择产品白底图」→取消→知识库/设置→回工作台→原生关闭按钮退出。证据 `A23-native-window-uia.md`。仍非完整九项 native 流程。
- dev 模式出现 1 次 pageerror（/wails/ipc.js nodes null）及 host reject/runtime:ready unknown message 告警；后续 UI 操作成功。仍缺 native 窗口完整点击、真实 Windows 125% 缩放实机截图，A23 仍 PARTIAL。

## A19/A20 模型查重复核与模型综合复盘（2026-12-16）

- A19：`CompareCreative` 保留全量本地四维候选，再对前 4 个候选调用 chat 模型（compare-ai-v1，60s，max_tokens 8192），要求 JSON 四维 level/reason、总结、1-3 条差异建议；严格校验索引/四维/长度/禁止百分比；失败或超时仅标记 AIAnalysis failed/unavailable，不破坏本地候选。查重弹窗展示“本地结构特征 + AI 结构复核”，逐候选显示四维理由与建议、模型/模板/限制；无 AI 时隐藏并诚实标注。
- A20：`buildReviewReport` 后调用 chat 模型（review-synthesis-v1，45s，max_tokens 4096），只输入冻结确定性聚合 JSON，要求 JSON summary/keyFindings/recommendations；校验长度/数量，失败标记且聚合数字/notes 不变；取消沿 context；不回写 Wiki。复盘 UI 新增模型综合区块（摘要/发现/建议/模型限制）。
- 真实验证（`P5.2-P5.3-live-ai-compare-review.txt`，联合全链路 PASS 101.29s）：VECTOR_COVERAGE 13/13 wikiEmbedded=10；TOOL_EVENTS 4 次；COMPARE_AI status=completed insights=4，逐维 reason 与建议非空；REVIEW_MODEL status=completed findings=5 recommendations=4。
- 单测：A19 成功/无效输出安全回退各 1；A20 成功路径写入 ReviewReport 且 fake 合成调用计数；前端 typecheck + 新 UI 断言通过。

## P5.1 受限白名单工具 Agent（2026-12-16）

- 新增 `internal/creative/agent.go` + `agent_test.go`。仅 `smart` 且 profile Tools 能力 true：白名单 `search_cases` / `search_wiki`，只读；硬上限 2轮、4调用、8证据、60s、每轮 max_tokens 800；`DisallowUnknownFields` 严格参数；非法工具/越界参数拒绝；人工 pin 优先、去重、chunk_hash 复核，进入原校验/引用链；无 Tools 或工具阶段失败回退原固定检索。
- 真实 DeepSeek Flash 全链路复测 PASS 71.52s：TOOL_EVENTS count=3（search_cases added1 → search_wiki added4 → search_cases added0）；随后产出 7 条引用、迭代 v2、查重、feedback、复盘通过。证据 evidence/P5.1-live-tool-agent.txt 与 P5.1-agent-tools.md。

## A27a 风格真实评测基线（2026-12-16，LLM 生成数据）

- **数据集**：deepseek-flash 真实 API 分批生成 `docs/engineering/eval/testset-v2.json`：30 案例（fan/bag/cup 各10）、20 查询（5 near_expression／2 cross_category／1 two_char／1 no_relevant／11 normal）、3 直接生成任务；含近似重复、恶意提示原文、矛盾/过时做法。**相关标注为 LLM 草稿，未人工确认**。
- **真实基线（TestLiveEvalV2RecallAndDirectGeneration PASS 27.30s）**：`docs/engineering/eval/results-v2-live.json`。FTS keyword-only Recall@10 宏平均 **61.84%**；真实 SiliconFlow BAAI/bge-m3（30/30 chunks → active）hybrid-rrf **96.93%**；scope 忽略的全局 30 案例基线同样 61.84% / 96.93%；源 ID、revision、产品范围违规 **0**。
- **失败/风险**：零相关查询 q19（汽车胎压）FTS 0 命中、hybrid 仍返回 10 条（1/1 误引，样本 1 条）——无相关性阈值；不能隐藏。current scope 只有 10 候选会让 Recall@10 饱和，因此另报全局基线。
- **直接生成**：3/3 成功（无检索上下文，真实 deepseek-flash），全文在 results-v2-live.json；未人工评分。
- **第二次重复**（结果见 `results-v2-repeat-summary.json`）：召回宏平均/逐查询 Recall 完全一致；全局 hybrid 命中集合有 3 条变化但召回相同；直接生成 3 条文本全部变化。**仍未做**：人工确认标注、人工盲评 4/5 分、原文+Wiki 第三组、性能基准。A27 仍未通过，不能把 96.93% 机器标注 Recall 当最终质量结论。

## 真实 SiliconFlow BAAI/bge-m3 向量实测（2026-12-16，用户授权测试密钥）

- `embedding` passed，维度 **1024**（chat HTTP 400 skipped）；`SwitchToProfile` → building；经与 UI 相同的 `rebuild` job 路径 → generation **active** dimension=1024，embeddings 4/4 个 case chunks。
- 语义查询（无“风扇”字面）：`hybrid-rrf`, vectorUsed=true, degraded=false, total=3，命中露营/办公室/公园三条相关案例且不越 current 范围。
- 解绑 embedding 后同一查询：vectorUsed=false，关键词无命中；关键词“露营 帐篷 风扇”仍返回 3 条（short-substring）。
- 真实 rerank：SiliconFlow `BAAI/bge-reranker-v2-m3` probe passed；分配后同一查询 → `hybrid-rrf+rerank`, reranked=true, degraded=false（公园分数 0.00530 > 办公室 0.00127 > 露营 0.00082），确认真实重排参与排序。
- 已补 **Wiki chunks 入向量**：加入 1 个真实 ready Wiki 后 5/5 chunks 入 embeddings（wikiEmbedded=1），`WikiVectorCandidates` 真实命中 score=0.70391；联合全链路 7 个 Wiki → 10/10 chunks 入向量（wikiEmbedded=7），Wiki 语义候选 3 条（0.63809/0.61411/0.55654）。`wikiCandidates` 把 Wiki 关键词与语义结果 RRF 融合后供固定检索与 search_wiki 工具使用。证据 evidence/P2.3-live-siliconflow-vector.txt；单测 TestWikiChunksJoinVectorGenerationAndSemanticCandidates。

## 真实 DeepSeek Flash 实测（2026-12-16，用户授权测试密钥）

- **凭据与 run 隔离**：根地址 `https://api.deepseek.com/v1`、模型 `deepseek-flash`；测试 key 只放在仓库外临时文件，由 `-tags live_test` opt-in 测试读取，写入临时数据目录的 DPAPI；未写入仓库/文档/日志；证据日志已确认无 key 字面值；随后删除临时密钥文件。普通 `go test ./...` / CI 不触发外部调用。
- **能力探测**：chat passed 388ms；streaming passed 257ms（收到流式增量）；tools passed 702ms（结构化 tool_calls）；vision skipped（未授权图片上传）；embedding skipped HTTP 404（服务不提供）；OK=true。
- **真实错误/取消**：无效 key → HTTP 401 → `UNAUTHORIZED`（1 条检查后停止）；真实流式取消 → `state=cancelled`、`creatives=0`、`errorCode=CANCELLED`、`已取消生成，未写入正式版本。`
- **真实全链路**（`TestLiveDeepSeekFlashWorkflow` PASS 78.17s；evidence/P2-P5-live-deepseek-workflow.txt）：3 条原文 → 3 条有效分析（5/6/4 条逐字证据）→ 8 个 ready Wiki（3 个 multi_case_observation：3来源/2来源/2来源/2来源，其余 single_case）→ SetPins 1 条「纸带悬念开场 v1」→ StartChat：succeeded，v1 标题《纸票飘动引出的通勤折叠风扇》，5 段连续 15 秒，6 条证据采用，手动 pin 被采用（pinned=true, role=manual），另有 1 条 Wiki 证据未采用并带 unusedReason → 迭代 `sharpen_hook`：v2，parentVersionId=v1、versionNo=2，instruction 以 `[强化开场钩子]` 开头，仍采纳新证据 → CompareCreative 本地 4 候选（case:3, same_lineage:1）→ feedback views=0 / transactions=null → Review 3/3 processed、failed=0、stale=0、coverage=100、complete=true、report 有 3 个 gaps/3 个 topHooks/15 个 creativeTags → Product counts case=3, experience=8, creative=1。
- **真实测试暴露并修复的 bug**：(1) Wiki 归纳 1800 token 不足，deepseek-flash 返回 `finish=length` 空/截断 JSON；把 max_tokens 提到 8192 并限制 operations≤5/字段精简后 8 个 Wiki 正常出现，校验未放松。(2) 真实生成在 pin 后卡住：`searchWikiHits`/`wikiScopeAllowed` 在打开 SQLite rows 时重入同一单连接造成死锁；改为先关闭 rows 再做范围查，新增回归 `TestWikiEvidenceSearchDoesNotDeadlockWithScopeLookup`；修复后全链路 78 秒结束。
- **仍未做实**：正式 A27 人工盲评/三组对照未执行；v2 30案例/20查询机器标注基线与两次重复已做（AI-EVALUATION.md）；deepseek-flash 无 embedding（HTTP 404），已用 SiliconFlow BAAI/bge-m3 实测真实 case+Wiki 向量并验证 Wiki 语义候选（见上节）；vision 未授权未发送图片；rerank 用 SiliconFlow bge-reranker-v2-m3 实测通过；真实模型仅少量成功运行，不作统计性质量结论。详见 docs/engineering/AI-EVALUATION.md 与 evidence/P2-*live*.md。

## P1.1–P5.4 阶段实现记录（2026-12-15）

- **最近验证提交**：f4b81b8（P5.2–P6.2 后端/备份/文档）；此前 e4c0b83（P5.1–P5.4 后端）、6fec732（P3.1–P4.3 后端与 P3.1 前端）、9e77b7b（P1.2–P2.3 后端）。
- **数据库迁移**：0001–0012，共 12 个编号迁移（产品、案例修订、FTS、模型、向量、工作室、分析、Wiki、迭代、反馈、复盘）；迁移器在升级前会先写一致快照。
- **P1.1 产品**：图片按 magic+完整解码验证、内容哈希落盘、多标签、确认卖点/禁用说法、修订、删除影响保护；`ProfileGet`/产品查询实际返回 ExperienceCount、CreativeCount。前端含产品库、表单、详情、删除流程与系统设置默认项。证据：internal/product、internal/creative、frontend 95 tests（前后端集成后最终）。
- **P1.2 案例/批量**：原文保真、不可变修订、CAS 冲突、软删/恢复、完全重复确认、批量子事务与幂等重试；`CaseList/Get/Save/Delete/Restore/BatchPreview/Commit/Status/Retry`。测试见 internal/knowledge。
- **P2.1 检索**：FTS5 trigram + 1–2 字 `instr` 回退，组内 OR/跨组 AND，标签/产品范围；索引与案例同事务维护。
- **P2.2 模型**：凭据仅 DPAPI 引用；合成探测 chat/stream/tool/embedding/rerank；401/429/超时/取消、地址变更不复用旧密钥；角色分配与向量代际切换。测试见 internal/model；2026-12-16 已加真实 DeepSeek Flash 探测/流式/取消/401（见上节）。
- **P2.3 向量**：代际 building/validating/active/retired；旧 active 在新代际全量验证前持续服务；RRF k=60 + 可选 rerank；无向量时降级并标注。测试见 internal/retrieval。2026-12-16：Wiki chunk 已加入向量构建/激活分母，WikiVectorCandidates + RRF 已接 creative 检索。
- **P3.1 工作室**：真实会话/流式事件（chat:delta、chat:state）/取消/失败重试/输出 schema+证据+事实校验/一次修复/失败不写版本；前端三栏、历史、大纲/来源/收藏、快捷意图、产品切换草稿；最终 95 tests/typecheck/build 通过。真实模型流式只能在最终实机和用户密钥下验证。
- **P4.1 分析**：`case_analyses` 不可变记录 + `case_analysis_current` 单当前指针 + 六类 `analysis_axes`；证据 quote 必须逐字在原文；一次修复；任务重试、认证/缺模型暂停、旧 revision 响应 supersede 不发布。
- **P4.2 Wiki**：六类经验、版本页、`wiki_sources` 可回读、`wiki_links` 冲突并列、`wiki_ingestions` 增量账本；分析成功后按 auto.wiki 入队 wiki_merge；源修订/删除同事务 stale 并移除 FTS；RepairStale 保留仍有效证据创建新版本或归档；回滚也创建新版本并重验证据；未校验模型结论是否优劣。
- **P4.3 画像**：ProfileGet 仅计当前有效分析；TotalCases 是覆盖分母；Pending/Failed 分开（失败来自当前 revision 最新 analyze job）；未分类单列，六类多选，每类同案只计一次，scaleMax/缺口/覆盖率真实返回；未分析不计为 0 标签。
- **P5.1 指定参考/范围/强度**：`session_pins` 存版本快照；生成前逐 pin 验证源存在、当前修订、范围（product/similar 标签/ all）；越界或过期直接失败且不调用模型；手动证据优先并写入 turn_references(pinned, supplied, used/unusedReason)；2026-12-16 补上白名单 tool-call 循环（2轮4调用），无 Tools 时仍走固定有界检索+生成。
- **P5.2 复盘**：范围预览只读；StartReview 冻结总 case revision 快照和逐项状态；任务断点续跑；已有效分析会复用；失败/陈旧单列且只有全部 processed 才 completed/complete；源变更只追加 stale_at，不改 report_json；暂停/继续/取消通过真实 tasks 状态转换；失败项重试创建新 job。报告是真实确定性聚合（六类频次、未分类、标签、Top 开场/结构、缺口与失败清单）；2026-12-16 另加可选 DeepSeek 模型综合 summary/keyFindings/recommendations（仅基于冻结聚合，schema 校验，失败则标记且确定性数字不变，不回写 Wiki）。
- **P5.3 迭代/查重**：六种方向+自定义；新版本同一 creative 家族、parent_version_id、新 version_no、独立 evidence_refs，保留父版；继承 brief，按当前产品修订提示并复核；查重为本地四维（开场/结构/视觉/营销）候选比较，分组 same_batch/same_lineage/history/case，只返回等级与匹配片段，不输出假重复率；2026-12-16 另加可选 DeepSeek AI 结构复核（前4候选×四维 level/reason+差异建议，compare-ai-v1，schema 校验，AI 失败退回本地）。
- **P5.4 反馈**：`creative_feedback` 与版本外键关联，published_at/views/transactions 可 NULL，0 与未填独立；多次观察只追加；不参与 Wiki/检索。
- **P6.2 备份**：`backup` 包 VACUUM INTO 数据库快照 + assets + manifest；拒绝路径穿越/符号链接/重复项/大小上限/哈希/integrity/schema 不匹配；`PrepareRestore` 只登记，下次 `Runtime.Open` 在开库前原子替换并保留 `backups/prerestore-*`。UI 已接（BackupRestorePanel）；实装冒烟见 P6.2-install-uninstall.txt。
- **证据文件**：`docs/engineering/evidence/P1-P5-go-test.txt`（64 pass / 0 fail / 0 skip）、`P1-P5-go-vet.txt`、真实模型 `P2-P5-live-deepseek*`、P5.1 工具 Agent `P5.1-live-tool-agent.txt`、A19/A20 `P5.2-P5.3-live-ai-compare-review.txt`、Wails 构建/启动/安装/卸载 `P6.2-*`、29 PNG `docs/engineering/screenshots/`（其中 A23 6 DPI 静态桥 + 1 真实后端浏览器）。

## 当前未验证/阻塞（不得当作通过）

- A27 正式三组盲评/基线：真实 DeepSeek Flash 连接与全链路已通过（见上节与 AI-EVALUATION.md），但 ≥30 案例/20 任务的盲评和统计未执行；合成测试集在 docs/engineering/eval/testset-v1.json。
- 没有运行 `go test -race`（本机无 gcc，Windows race 需 CGO）；没有用真实 DPAPI 之外的方式验证所有恢复路径。
- 新 API 后的 Wails 绑定尚未重新生成（frontend 任务完成后必须执行 `wails build` 并做实机启动）；安装包实机安装/卸载、WebView2 实装与发布 hash 未验证。
- 尚未完成 UI 冻结截图（1366×768/1440×900/1920×1080 与 125% DPI）、键盘全流程及「全部九项」实机验收。
- 领域 Agent 已补受限白名单 tool-call 循环（仅 search_cases/search_wiki，2轮4调用，A14 PASS）；Wiki 已入向量并经真实工具检索；查重=本地四维候选+AI结构复核（A19 PASS）；深度复盘=冻结确定性聚合+模型综合（A20 PASS）。剩余以原生 UI E2E、A27 正式人工盲评等记 IN_PROGRESS。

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
