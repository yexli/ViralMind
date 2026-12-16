# UI 截图证据（2026-12-16）

这些截图主要来自前端开发的 Playwright headless Edge 冒烟，使用**仅测试用的桥接替身与合成 fixture 数据**（如折叠水杯），仅用于证明 UI 状态与布局，不是生产默认数据，也不能当作真实模型生成质量的证据。例外：`a23-real-backend-product-1440.png`（真实 Wails dev 后端浏览器级烟测，仍不是 native 窗口截图）以及 4 张 `a23-native-window-*.webp`（CUA 读取真实 ViralMind.exe 窗口的截图，见 `../evidence/A23-native-window-uia.md`）。

- 基线视口 1440×900（`p31-chat-390.png` 为 390 宽移动端）。A23 新增 1366×768、1440×900、1920×1080 × DPR 1 / 1.25 的静态桥工作台三栏截图共 6 张（`a23-workspace-*.png`）；这是 Chromium `deviceScaleFactor` 模拟，**不是 Windows 原生窗口 / 原生 125% DPI 实机对照**。命令、测量与限制见 `../evidence/A23-dpi-screenshots.md` 与 `../evidence/A23-dpi-measurements.json`。
- 真实后端验证：最新 Wails exe 以隔离数据目录启动（schema 12，app.ready → app.closed，见 `../evidence/P6.2-real-start.txt`）。2026-12-16 另以 `wails dev` HTTP DevServer `http://localhost:34115` 运行 Playwright 浏览器级烟测（真实 Go 后端 `GetHealth` → 产品库空态 → UI 新建产品 → 知识库/任务/数据安全路由），见 `../evidence/A23-real-backend-browser-smoke.md`；该截图 `a23-real-backend-product-1440.png` 是 dev server 页面，不是 native WebView2/window 点击 E2E。
- 覆盖：P3.1 会话/大纲/证据；P4.1 案例、分析、批量；P4.2 Wiki 详情；P4.3 产品画像、右栏画像与指定参考、迭代弹窗、查重弹窗、效果反馈弹窗、产品 tab；P5.2 复盘范围/预览/报告；P6.2 任务页与备份恢复区；A23 DPI 的 6 个三栏工作台组合。
- 19 状态覆盖清单见 `../evidence/A23-ui-state-coverage.md`；2026-12-16 新补 10 张 `a23-state-*.png` 静态桥缺口截图（#home/#products/#detail/#edit/#add/#error/#assign/#defaults/#restore 及 restore-pending），均为 1440×900、合成 fixture、不是真机。
- 2026-12-16 晚些通过 CUA 在真实 ViralMind.exe 窗口（隔离空库）用 UIA 完成 产品库→新增产品→填名称/标签/确认→保存必填校验→取消→创意知识库→系统设置→创意工作台→关闭，保存 4 张真实窗口 webp：`a23-native-window-workbench.webp`、`a23-native-window-knowledge.webp`、`a23-native-window-settings.webp`、`a23-native-window-product-validation.webp`。这是真实窗口的 UIA 烟测，不是完整九项 native 点击全流程。
- 未覆盖：Windows 原生 125% DPI 对照、native 文件选择/保存全流程、与参考 HTML 的同尺寸逐项对照、真实模型质量全部 UI-ACCEPTANCE 状态；以上仍需实机验收。模型管理 1440 静态桥截图见 `p4-models.png`。

- 2026-12-16 窗口改版：`window-chrome-4x3-initial.png`（CUA 截图 1330×997，初始自适应 1064×798 逻辑 / 125% DPI）与 `window-chrome-4x3-resized.png`（1232×924，真实 OS 鼠标拖右边缘后严格 4:3）；另有 `window-chrome-4x3-min-960x720.png`（960×720 最小逻辑尺寸，物理截图 1200×900）。均来自真实 Wails 窗口。

- 2026-12-16 滚动条优化截图：`scrollbar-workbench-hidden/scrolling/hidden-after.png` 与 `scrollbar-settings-hidden/scrolling/hidden-after.png`；均真实窗口 CUA 截图。滚动时截图右缘蓝胶囊显现，1.5s 后消失。原 `window-chrome-4x3-*` 是优化前旧灰滚动条对照。
