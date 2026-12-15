# A23 UI-ACCEPTANCE 19 状态截图覆盖清单（2026-12-16）

## 结论

- 对照 `docs/engineering/UI-ACCEPTANCE.md` 的 19 个状态：#home、#chat、#products、#detail、#edit、#cases、#batch、#wiki、#method、#compare、#feedback、#reviewed、#models、#add、#error、#assign、#defaults、#tasks、#restore。
- **19/19 状态现有至少一张可引用截图**。本轮新增 10 张 1440×900 静态桥截图（`a23-state-*.png`，9 个状态主图 + `a23-state-restore-pending.png` 支持图）；原有 29 PNG + 4 webp 未删除、未改名（现共 39 PNG + 4 webp）。
- 新图全部 `issues=[]`、`consoleErrors=[]`、`pageErrors=[]`、`scrollWidth=1440=innerWidth`。原始数据见 `docs/engineering/evidence/A23-ui-state-gap-measurements.json`。

## 19 状态逐项覆盖表

| # | 状态（原型含义） | 截图文件 | 本轮 / 说明 |
|---|---|---|---|
| 1 | #home · 创意工作台 | `a23-state-home.png`（1440 静态桥）；`a23-native-window-workbench.webp`（真实窗口空库） | **新补 1440 主图**。合成 fixture 有产品时显示「今天，想创造什么？」；native 图是首次打开空库。 |
| 2 | #chat · 创意结果 | `p31-chat-1440.png`；`p53-rail-profile.png`；`a23-workspace-1440x900-dpr100.png` | 既有，未重拍。三栏/创意卡/右栏画像。 |
| 3 | #products · 产品库 | `a23-state-products.png` | **新补**。1440 静态桥产品列表（1 个合成产品「折叠水杯」）。 |
| 4 | #detail · 产品档案 | `a23-state-detail.png`；`p4-product-profile.png`；`p43-product-tab.png` | **新补顶部主图**；既有 p4 画像与 p43 历史提示词 tab 作支持。 |
| 5 | #edit · 编辑产品 | `a23-state-edit-product.png` | **新补**。产品详情→编辑产品弹窗（预填既有名称/标签/卖点）。 |
| 6 | #cases · 原始案例 | `p4-knowledge-cases.png`；`p4-case-detail-top.png` | 既有。案例列表 + 案例详情。 |
| 7 | #batch · 批量录入 | `p4-batch-modal.png` | 既有。批量录入弹窗。 |
| 8 | #wiki · 创作经验 | `p4-wiki-list.png` | 既有。 |
| 9 | #method · 经验详情 | `p4-wiki-detail.png` | 既有。方法/适用/局限等详情。 |
| 10 | #compare · 查重差异 | `p43-compare-modal.png` | 既有。 |
| 11 | #feedback · 效果反馈 | `p43-feedback-modal.png` | 既有。 |
| 12 | #reviewed · 复盘报告 | `p5-review-report.png`；`p5-review-preview.png`（支持） | 既有。报告 + 预览/范围。 |
| 13 | #models · 模型管理 | `p4-models.png`；`a23-native-window-settings.webp`（空模型） | 既有。p4 为有一个模型的管理页。 |
| 14 | #add · 添加模型 | `a23-state-add-model.png` | **新补**。弹窗标题「添加模型连接」（原型为「添加模型」）。 |
| 15 | #error · 连接检测失败 | `a23-state-model-error.png` | **新补**。401 检测报告；显示「检测未通过，尚未保存，已有配置保持不变。」 |
| 16 | #assign · 模型角色分配 | `a23-state-assign.png` | **新补**。生产版无独立弹窗：在模型管理页内滚动到「模型角色分配」面板 + 单模型可分配按钮。 |
| 17 | #defaults · 创作默认项 | `a23-state-defaults.png` | **新补**。设置→创作默认项的设置面板。 |
| 18 | #tasks · 知识任务 | `p62-tasks.png` | 既有。 |
| 19 | #restore · 恢复 | `a23-state-restore.png`；`a23-state-restore-pending.png`；`p62-backup.png`（初始入口） | **新补**。产品实现为内联备份恢复区（非原型弹窗）；截图为已检查 manifest → 确认「下次启动恢复」；pending 图显示「存在待生效的恢复」。 |

说明：#compare/#feedback/#reviewed 等状态沿用既有 1440 静态桥图；这些图来自同一合成 fixture（折叠水杯），仅证明 UI 状态，不代表真实模型质量。

## 缺口盘点与新增文件

- 盘点前没有可用的独立语义截图（或只有间接/入口图）：**#products、#edit、#add、#error、#assign、#defaults、#restore**；#home 只有 native 窗口空库图、无 1440 静态图；#detail 只有既有 p4 画像图，本轮补充了顶部图。
- 新补文件（均在 `docs/engineering/screenshots/`）：`a23-state-home.png`、`a23-state-products.png`、`a23-state-detail.png`、`a23-state-edit-product.png`、`a23-state-add-model.png`、`a23-state-model-error.png`、`a23-state-assign.png`、`a23-state-defaults.png`、`a23-state-restore.png`、`a23-state-restore-pending.png`。
- 本轮未改动既有 29 PNG / 4 webp。

## 实际执行

```powershell
cd frontend
node e2e/a23-ui-state-gap-static-bridge.cjs
```

脚本：`frontend/e2e/a23-ui-state-gap-static-bridge.cjs`。自起 127.0.0.1:4173 静态 dist server，Playwright headless Edge，1440×900 / DPR 1，静态桥 + 同一合成 fixture（不是真实后端）。执行输出：

```
TOTAL 10 ISSUES 0 consoleErrors [] pageErrors []
```

逐屏检查：所有图 PNG IHDR=1440×900；`html.scrollWidth == innerWidth == 1440`（#detail/#edit 的纵向 scrollHeight 1432、#models 区 1203、#restore 1610 等为页面自然高度，不涉及横向溢出）。计量 JSON：`docs/engineering/evidence/A23-ui-state-gap-measurements.json`。

## 参考 HTML 同尺寸对照的限制（本轮未做完整对照）

本轮**没有完成**与 `docs/prototype/ViralMind-v1.3.1.html` 的逐状态同尺寸并排截图或像素/布局 diff，不能声称已通过该对照。原因：本轮先按 lead 要求补 19 状态缺口；参考 HTML 是固定示例数据（多产品/大量案例/示例状态），生产版同状态用真实空库或合成 fixture，部分状态还从原型弹窗实现为内联面板，直接同像素比较需先构造等语义等数据量 fixture。可明确记录的结构语义差异：本版 #assign 是内联「模型角色分配」而非弹窗；#restore 是内联备份恢复区；#add 标题为「添加模型连接」。这些是有意实现差异，不是缺失。

## 仍然不能声称的

- 19 状态有图为 **静态桥截图覆盖**，不等于全部九项交互或全部 UI-ACCEPTANCE 通过；尚未做 native 点击全流程、键盘焦点全流程。
- DPI 限制沿用 `docs/engineering/evidence/A23-dpi-screenshots.md`：DPR 1.25 是 Chromium `deviceScaleFactor` 模拟，非 Windows 原生 125% DPI；#home 等新图仅 1440×900 DPR1。
- 真实后端浏览器级烟测只覆盖启动/健康/新建产品等（见 `A23-real-backend-browser-smoke.md`），不能替代完整 E2E。
