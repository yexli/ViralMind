# 验收矩阵与证据状态（2026-12-16）

本文件不是最终签字。只有实际执行并留有可复现证据的事项才写 PASS；其余写 PARTIAL / 未完成。2026-12-16 已用用户授权的 DeepSeek 与 SiliconFlow 测试密钥完成真实连接与全链路实测（evidence/P2-P5-live-deepseek*、P2.3-live-siliconflow*、P5.1-live-tool-agent.txt、P5.2-P5.3-live-ai-compare-review.txt）；A27 已有机器标注 v2 基线，正式人工盲评仍未执行。

| 验收 | 当前状态 | 证据 / 缺口 |
|---|---|---|
| A01 | PASS | Wails 全量构建 exit 0；隔离目录真实启动 ViralMind AI，app.ready schema12；SQLite WAL/FTS5 单测；无外部业务依赖（evidence/P6.2-*）。 |
| A02 / A02a | PASS | A02a 空库真实启动/重开通过；新增 TestRuntimePersistsProductAndCaseAcrossReopen：真实 app.Open→保存产品/案例→Close→再 Open→Get 回读原文/版本，持久化且仅1产品1案例无样例。 |
| A03 | PARTIAL | product 单测 + 前端产品表单/删除测试；未做原生 Wails 点击 E2E。 |
| A04 | PARTIAL | 案例修订/保真/恢复/标签来源单测 + 案例 UI 测试；原生 E2E 未做。 |
| A05 | PARTIAL | 批量预览/提交/重试/本地文件文本 UI + 后端单测；原生 E2E 未做。 |
| A06 | PASS（单测） | FTS 中英/短词/instr 回退/注入/范围/标签单测全部通过；知识库 UI 测试。 |
| A07 | PASS | 真实 SiliconFlow BAAI/bge-m3 1024维：case+Wiki chunks 建代际→active（5/5；联合10/10含7Wiki），WikiVectorCandidates 0.70391，hybrid-rrf 3语义命中；真实 bge-reranker-v2-m3 重排通过；解绑降级/关键词回退通过；Wiki 关键词+向量 RRF 已接检索工具。 |
| A08 | PARTIAL | 编辑/删除失效、旧 analyze supersede、wiki stale、review stale 测试；统一 UI/实机回归未完成。 |
| A09 / A09a / A09b / A09c | PARTIAL | P0.2 任务租约测试；模型 401/429/超时/取消假服务；真实 401→UNAUTHORIZED 与真实取消→creatives=0 通过；分析任务重试/supersede 测试；A09 完整端到端回归未做。 |
| A10 | PASS（契约 + 真实实测） | schema/enum/证据逐字匹配/模板/单当前指针/一次修复单测；DeepSeek Flash 真实 3 条分析通过（evidence/P2-P5-live-deepseek-workflow.txt）；未做质量统计。 |
| A11 | PASS（契约 + 真实实测） | Wiki 合并/忽略/冲突/版本/失效/修复/回滚单测；DeepSeek Flash 真实全链路生成 8 个 ready Wiki（含 multi_case 合并）；真实模型曾暴露 token 截断与 SQLite 死锁，均已修并回归；质量未统计。 |
| A12 / A17b | PASS（单测 + UI 假桥） | ProfileGet 分母/六类/未分类/待分析/失败/缺口测试；前端产品详情与右栏画像测试。 |
| A13 | PASS（真实链路 + 假桥 UI） | DeepSeek Flash：chat/streaming/tools 探测通过，真实流式 succeeded/取消，401 映射 UNAUTHORIZED，DPAPI 凭据/掩码/角色分配；vision 未授权 skip，embedding 404 不提供。原生 UI 点击未做。 |
| A14 | PASS | 白名单仅 search_cases/search_wiki（只读），2轮/4调用/8证据/60s/800token 限额，严格 schema，未知工具拒绝，提示注入只作资料；无 shell/文件/网络工具；真实 DeepSeek 3 次 tool_calls 并成功生成（evidence/P5.1-live-tool-agent.txt）。 |
| A15 / A15a | PARTIAL | 搜索范围/标签 AND/短词/产品边界测试；pin 越界和版本冲突测试；未完整 native UI 回归。 |
| A16 | PARTIAL | schema/证据/claimRefs/禁用词/时长单测；DeepSeek Flash 真实 v1/v2 大纲通过校验、6 条真实证据、手动 pin 被采用、1 条未采用；无统计性质量结论，原生 UI 点击未做。 |
| A17 / A17a | PARTIAL | 三栏常驻右栏无关闭按钮 UI 测试；真实产品、画像、指定参考和本轮引用显示；原生点击 E2E 未验。 |
| A18 | PARTIAL | 强度策略文案、智能判断、自主构想标记单测；真实 DeepSeek 生成/迭代验证了 smart→recombine 与强化钩子策略；未做三组盲评。 |
| A19 | PASS（本地候选 + 真实AI复核） | 本地四维候选：同批/历史/案例匹配片段、无百分比；DeepSeek Flash 对前4候选逐维给 level/reason + 差异建议（compare-ai-v1，schema 校验，非法退避），真实状态 completed、insights=4；模型/限制显示于查重弹窗；AI 失败保留本地。 |
| A20 | PASS（冻结聚合 + 真实模型综合） | 冻结快照、完整覆盖、失败清单、断点、暂停恢复取消、报告不改写测试与 UI；真实 DeepSeek 仅基于冻结聚合生成综合 summary/5 findings/4 recommendations（review-synthesis-v1，schema校验，不可用/失败降级），原确定性数字/notes未改。 |
| A21 | PARTIAL | 迭代父版/版本号/独立证据/六方向+自定义/产品修订提示单测与 UI；真实 sharpen_hook 迭代 v2 通过；收藏可查询测试通过；其余方向模型实测未做。 |
| A22 | PASS（单测 + UI 测试） | feedback 版本外键、NULL vs 0、多次观察、查看/删除；不参与 Wiki/检索。 |
| A23 | PARTIAL（实机截图已补） | 29 PNG（22 原静态桥+6 DPR模拟静态桥+1真实后端浏览器）+4张真实Wails窗口webp：原生 UIA 三页导航/产品表单必填校验/关闭成功（A23-native-window-uia.md）；wails dev真实后端烟测8步通过。仍缺 native 文件选择+保存全流程、真实Windows125%DPI对照与九项native E2E；dev有1次ipc.js噪声。 |
| A24 / A24a | PARTIAL | 备份创建/哈希/恶意归档拒绝/恢复清单/启动交换与旧数据保留单测 + UI；未做真实 Wails 备份按钮点击；升级回滚只到迁移备份逻辑。 |
| A25 | PARTIAL | NSIS 安装→启动→卸载→快捷方式消失→用户数据保留实测；单实例有单测；未单独验证无 WebView2 机器的系统依赖（当前随包嵌入）。安装包未签名。 |
| A26 / A26a / A26b | PARTIAL | DPAPI、日志脱敏、密钥不回传/地址变化不复用/失败不覆盖测试；依赖许可证在 DEPENDENCIES；未做真实第三方渗透/全量依赖审计。 |
| A27 / A27a | PARTIAL | 已有 LLM 生成 v2：30 案例/3 产品/20 查询/3 直接生成；真实 FTS Recall@10 61.84% vs BGE-M3 hybrid 96.93%（机器标注非人工金标准；全局同值；零相关 1 条 hybrid 误引 1/1、FTS 0/1）；直接生成 3/3 已保存。第二次重复召回完全一致（直接生成文本变化）；仍缺人工盲评、Wiki 组、性能基准；未下调阈值。 |

## 不可在最终报告中淡化的缺口

1. A27 正式人工盲评尚未执行；机器标注 v2 基线已跑（真实连接与全链路已通过，见 AI-EVALUATION.md）。
2. A14 已实现并真实验证白名单 tool-call 循环；但其“可调预算/更多工具”未做 UI 配置，且不能称为通用 Agent。
3. A19/A20 已补模型 AI 复核/综合并通过真实测试；正式盲评和更大样本质量统计仍未做，不能把一次成功当统计结论。
4. 未做原生 Wails 窗口的完整点击 E2E、完整 DPI 截图对照。
5. 未签名安装包；未做真实升级路径与完整 A01–A27 回归。
