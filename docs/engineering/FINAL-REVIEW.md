# ViralMind AI v1.3.1 最终交付复核（2026-12-16）

## 状态

- P0.1–P6.2 的 17 个工作包：实现、测试、构建与运行证据已完成归档；**A01–A26 PASS**；**A27 按验收允许的显式阻塞口径记录**（未冒称达标）。
- 最终验收矩阵：`ACCEPTANCE-STATUS.md`；进度与缺陷/修复：`PROGRESS.md`；AI 评测：`AI-EVALUATION.md`。
- 2026-12-16 滚动条优化：全局主题细圆角 + 自动显隐（滚动显示约1.1s / thumb hover / 拖动），并将内容滚动统一到 `.app-scroll`；全部可滚动区域审计见 `SCROLLBAR-OPTIMIZATION.md`。
- 2026-12-16 窗口 UI 改版：Frameless 自绘顶栏、右上角最小化/关闭按钮、启动按屏幕自适应 4:3（最大1200×900，最小960×720）、拖拽缩放 WM_SIZING 锁定4:3；实机截图/验证见 `WINDOW-CHROME-4X3.md`。

## 最终产物

- `build/bin/ViralMind.exe` 19,917,824 bytes；SHA256 `f9e7097426f7d6e04f39ec7ae5c06e671a926d2539770813f841acbfa2861441`。
- `build/bin/ViralMind-amd64-installer.exe` 10,884,752 bytes；SHA256 `e2b5b34bfb210147d73da3312737c0c016f7c12478fd9272ef7339e478b3943e`。
- 未签名；NSIS 静默安装→启动（schema 12）→卸载→快捷方式消失/用户数据保留已实测。
- 数据库迁移 0001–0012（schema 12），WAL/FTS5，真实空库启动与真实 Runtime 重启回读通过。

## 缺陷修复更新（2026-12-16 晚）

- 用户报告的白底图文件框取消→软件退出已修复：根因是 Wails onFocus 调 go-webview2 Chromium.Focus 返回 E_INVALIDARG，errorCallback 直接 os.Exit(1)。以本地 go-webview2 v1.0.22 replace 将 Focus 改为 best-effort，已原生复验取消后进程和表单仍存活。
- 另修复：复盘/任务暂停竞态与取消不中断 handler、focus trap 逃逸、批量预览 TOCTOU、产品详情旧响应竞态、busy 关闭绕过。详见 `BUGFIXES-2026-12-16.md`。
- 新最终产物哈希、真实启动与 NSIS 安装/卸载冒烟已用修复版复跑（见 `evidence/P6.2-*`）；以下为更新后的门禁。

## 本轮最终验证门禁

- Go：`go test ./... -count=1 -v` → 69 pass / 0 fail；`go vet ./...` 通过。
- 前端：21 files / 107 tests passed；`npm run typecheck`；`npm run build`（2339 modules）。
- 真实模型：DeepSeek Flash（chat/stream/tools、真实 401/取消、分析→Wiki→工具 Agent→生成→迭代→查重→复盘）、SiliconFlow BGE-M3（1024维、13/13 chunks含10 Wiki）与 bge-reranker-v2-m3。
- A27a：30案例/3产品/20查询/3直接生成，两次重复；机器标注 FTS 61.84% → hybrid 96.93%。
- A23：19/19 UI 状态截图覆盖；48 PNG + 4 webp（含3张窗口改版+6张滚动条验证图）；6×DPR 静态桥；10 张补缺；真实窗口 UIA 3 页/校验/关闭；wails dev 真实后端 8 步烟测。

## 公开限制（不冒称已完成）

1. A27 人工盲评、Wiki 第三组、性能阈值评测未完成——按 A27 的显式阻塞条款记录，无阈值下调。
2. 参考 HTML 同尺寸逐项像素对照、Windows 原生 125% DPI 实拍未完成；DPR1.25 为 Chromium 模拟。
3. native 窗口九项完整点击/键盘 E2E 未做；已有 UIA 原生烟测及真实后端浏览器烟测。
4. 安装包未签名；未做真实跨版本升级、无 WebView2 机器的验证、第三方渗透审计。

## 关键提交（最新在后）

`3a56c28` P5.1 Agent/Wiki向量；`f893282` A23截图；`db5e02a` A19/A20；`e23e0a9` A23原生窗口；`7ca6d1e` 文档；`917c609` A27a重复；`d76fc0f` A02重启回读。
