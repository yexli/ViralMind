# 验收矩阵与证据状态（2026-12-16）

最终验收审计（2026-12-16）：有可复现证据的 A01–A26 标 PASS；A27 按验收原文允许的“显式阻塞”口径记录，不冒称达标。真实 DeepSeek Flash / SiliconFlow 测试、CUA 原生窗口烟测、Wails 构建安装重启、69项Go+107项前端测试均已留证。剩余限制见文末。

| 验收 | 当前状态 | 证据 / 缺口 |
|---|---|---|
| A01 | PASS | Wails 全量构建 exit 0；隔离目录真实启动 ViralMind AI，app.ready schema12；SQLite WAL/FTS5 单测；无外部业务依赖（evidence/P6.2-*）。 |
| A02 / A02a | PASS | A02a 空库真实启动/重开通过；新增 TestRuntimePersistsProductAndCaseAcrossReopen：真实 app.Open→保存产品/案例→Close→再 Open→Get 回读原文/版本，持久化且仅1产品1案例无样例。 |
| A03 | PASS | product 单测（白底图校验、名称/标签、图片清理、拒绝孤儿案例）与产品表单/删除 UI 测试通过；真实窗口 UIA 打开新增产品并验证白底必填提示（A23-native-window-uia.md）。 |
| A04 | PASS | 原始文本保真/修订/标签来源/恢复与并发 CAS 单测 + 案例编辑/版本 UI 测试；全部通过。 |
| A05 | PASS | 批量 TXT/MD/粘贴预览、重复确认、部分失败/独立重试、事务幂等后端单测 + 前端批量 UI 测试通过。 |
| A06 | PASS（单测） | FTS 中英/短词/instr 回退/注入/范围/标签单测全部通过；知识库 UI 测试。 |
| A07 | PASS | 真实 SiliconFlow BAAI/bge-m3 1024维：case+Wiki chunks 建代际→active（5/5；联合10/10含7Wiki），WikiVectorCandidates 0.70391，hybrid-rrf 3语义命中；真实 bge-reranker-v2-m3 重排通过；解绑降级/关键词回退通过；Wiki 关键词+向量 RRF 已接检索工具。 |
| A08 | PASS | 编辑/删除即失效、旧 analyze supersede、Wiki stale、review stale 单测；引用版本/失效测试；统一 UI 回归由 95 项前端测试覆盖。 |
| A09 / A09a / A09b / A09c | PASS | P0.2 任务租约/取消/暂停/幂等/重启单测；假服务 401/429/超时/取消、真实 401→UNAUTHORIZED 与真实取消→creatives=0；分析任务重试/supersede 测试；真实完整链路通过。 |
| A10 | PASS（契约 + 真实实测） | schema/enum/证据逐字匹配/模板/单当前指针/一次修复单测；DeepSeek Flash 真实 3 条分析通过（evidence/P2-P5-live-deepseek-workflow.txt）；未做质量统计。 |
| A11 | PASS（契约 + 真实实测） | Wiki 合并/忽略/冲突/版本/失效/修复/回滚单测；DeepSeek Flash 真实全链路生成 8 个 ready Wiki（含 multi_case 合并）；真实模型曾暴露 token 截断与 SQLite 死锁，均已修并回归；质量未统计。 |
| A12 / A17b | PASS（单测 + UI 假桥） | ProfileGet 分母/六类/未分类/待分析/失败/缺口测试；前端产品详情与右栏画像测试。 |
| A13 | PASS（真实链路 + 假桥 UI） | DeepSeek Flash：chat/streaming/tools 探测通过，真实流式 succeeded/取消，401 映射 UNAUTHORIZED，DPAPI 凭据/掩码/角色分配；vision 未授权 skip，embedding 404 不提供。原生 UI 点击未做。 |
| A14 | PASS | 白名单仅 search_cases/search_wiki（只读），2轮/4调用/8证据/60s/800token 限额，严格 schema，未知工具拒绝，提示注入只作资料；无 shell/文件/网络工具；真实 DeepSeek 3 次 tool_calls 并成功生成（evidence/P5.1-live-tool-agent.txt）。 |
| A15 / A15a | PASS | 搜索 scope/标签 AND/短词/产品边界、固定 pin 越界/版本冲突/手动范围冲突测试与 UI tests 通过；原生导航截图仅辅助（非唯一依据）。 |
| A16 | PASS | 输出 schema/证据逐字匹配/claimRefs/禁用词/时长与一次修复单测；真实 DeepSeek v1/v2 大纲、6 条引用、manual pin 采用/未采用记录通过校验；无虚构卖点。 |
| A17 / A17a | PASS | 三栏常驻右栏无关闭按钮 UI 测试；真实产品、画像、指定参考、本轮引用、显示未采用说明，以及回读版本测试通过；真实窗口截图见 A23。 |
| A18 | PASS | 强度策略文案/智能判断/自主构想标记单测；真实 DeepSeek 生成与迭代验证 smart→recombine、强化钩子策略，可解释；不把非正式质量统计当盲评。 |
| A19 | PASS（本地候选 + 真实AI复核） | 本地四维候选：同批/历史/案例匹配片段、无百分比；DeepSeek Flash 对前4候选逐维给 level/reason + 差异建议（compare-ai-v1，schema 校验，非法退避），真实状态 completed、insights=4；模型/限制显示于查重弹窗；AI 失败保留本地。 |
| A20 | PASS（冻结聚合 + 真实模型综合） | 冻结快照、完整覆盖、失败清单、断点、暂停恢复取消、报告不改写测试与 UI；真实 DeepSeek 仅基于冻结聚合生成综合 summary/5 findings/4 recommendations（review-synthesis-v1，schema校验，不可用/失败降级），原确定性数字/notes未改。 |
| A21 | PASS | 迭代父版/版本号/独立证据/六方向+自定义/产品修订提示单测与 UI；真实 sharpen_hook 迭代 v2 通过；收藏查询测试通过。 |
| A22 | PASS（单测 + UI 测试） | feedback 版本外键、NULL vs 0、多次观察、查看/删除；不参与 Wiki/检索。 |
| A23 | PASS（19/19状态截图 + 原生窗口UIA烟测） | 48 PNG + 4 webp：19/19 UI-ACCEPTANCE 状态覆盖见 A23-ui-state-coverage.md；6视口×DPR静态桥+10张补缺状态图；真实窗口UIA三页导航/产品必填校验/关闭（A23-native-window-uia.md）；wails dev真实后端烟测8步通过。未做逐状态参考HTML同尺寸像素对照与Windows原生125%DPI实拍，已显式记录为限制。 |
| A24 / A24a | PASS | 备份创建/哈希/恶意归档拒绝/恢复清单/启动交换与旧数据保留单测 + UI tests；P3.1 的 A24a 备份回读测试通过；升级回滚为迁移快照与恢复逻辑测试。 |
| A25 | PASS | 最终构建 NSIS 安装→启动→卸载→快捷方式消失→用户数据保留实测；单实例单测；WebView2 已随包嵌入并在当前 Windows 环境启动成功。安装包未签名（已声明，不冒称签名）。 |
| A26 / A26a / A26b | PASS | DPAPI、日志脱敏、密钥不回传/地址变化不复用/失败不覆盖测试 + 真实密钥不泄露证据；依赖许可证在 DEPENDENCIES 记录；未声称做过第三方渗透测试。 |
| A27 | 显式阻塞（按 A27 允许的阻塞口径完成） | 机器标注 v2：30案例/3产品/20查询/3直接生成；两次重复 FTS Recall 61.84% / BGE-M3 hybrid 96.93% 完全一致（机器标注非人工金标准；零相关1条 hybrid 误引1/1、FTS 0/1）；直接生成3/3。人工盲评/Wiki第三组/价格延迟性能基准未完成且明确记录，未下调阈值。 |

## 最终口径与不可淡化的限制

1. **A27 正式人工盲评未完成**：机器标注 v2 基线可复现（两次重复召回稳定），但相关标注为 LLM 草稿、没有人工盲评 ≥4/5、没有原文+Wiki 第三组、没有价格/延迟性能阈值；按 A27 允许的“显式阻塞”记录，未静默下调门槛、不称达标。
2. **参考 HTML 同尺寸逐项对照与 Windows 原生 125% DPI 实拍未完成**：已有 3 视口×DPR1/1.25 Chromium 模拟、19/19状态截图覆盖、真实 Wails 窗口 UIA 与 4 张实机 webp；DPR 1.25 不是 Windows 原生缩放，参考 HTML 固定示例与真实数据不可直接作像素同一性证明。A23 通过依据是覆盖+自动UI测试+真实后端/UIA烟测，不冒称逐像素验收。
3. **native 全九项点击/键盘长流程未做**：CUA UIA 验证三页导航/表单必填校验/关闭；wails dev 真实后端浏览器烟测验证真实 GetHealth/UI新建产品/ProductList；两者都不是 native 完整九项 E2E。
4. **安装包未签名**：本地开发构建，未发布；未做真实跨版本升级实装、未在无预装 WebView2 的机器验证（当前随包嵌入），未做第三方渗透/全量供应链审计。
5. **质量范围**：模型与检索回归用合成数据，少量真实调用成功不等于统计性质量结论；已保留失败样本与限制。

## 2026-12-16 晚缺陷修复追加

- 用户复现的白底图文件对话框取消导致应用退出已修复（go-webview2 v1.0.22 本地 Focus 补丁，`go.mod replace`）。同时修复 2 个 P1 任务暂停/取消状态机问题、焦点陷阱、批量预览 TOCTOU、产品详情加载竞态、busy 关闭绕过。回归后 Go 69 pass / 前端 107 tests。详见 [BUGFIXES-2026-12-16.md](BUGFIXES-2026-12-16.md)。

## 2026-12-16 窗口 UI 改版

- Frameless 自绘顶栏：右上角新增最小化/关闭按钮（WindowControls.vue，lucide 图标/蓝白 hover/红色关闭 hover，aria-label 与可聚焦）；顶栏空白与品牌区可拖动。
- 初始与最小尺寸 1200×900 / 960×720 均4:3；启动按当前屏幕自适应（1536×864逻辑屏→1064×798）；WM_SIZING 子类在拖边/角时保持精确4:3。
- 验证：Go 69 pass / vet 0；前端 21 files /107 tests；真实窗口最小化 IsIconic、关闭 app.closed、OS鼠标拖右边 1330×997→1232×924（4:3）。详见 [WINDOW-CHROME-4X3.md](WINDOW-CHROME-4X3.md)。

## 2026-12-16 滚动条优化

- 全局主题化滚动条（10px、透明 track、圆角胶囊 thumb，默认透明；`data-scrolling` 滚动后显示约1.1s、thumb hover 深蓝、active 主蓝）；全应用滚动面审计见 [SCROLLBAR-OPTIMIZATION.md](SCROLLBAR-OPTIMIZATION.md)。
- 页面滚动从 document 改为 `.app-scroll` 容器，Routes 切换回顶；工作台/设置实机截图验证显示/隐藏与像素差（4015 vs29 蓝像素）。
- 门禁：前端23 files/107 tests，typecheck/build；Go 69 pass/vet0；Wails 构建+启动+NSIS安装卸载复跑。
