# A23 DPI 静态桥截图与三栏测量（2026-12-16）

## 结论

在现有静态桥截图方案上补跑了 1366×768、1440×900、1920×1080 三个视口 × DPR 1 / 1.25，共 **6 张**工作台三栏截图；**6/6 通过三栏无溢出/无重叠检查**。

> 这是 **Playwright headless Edge + 测试桥 + 合成 fixture** 的浏览器截图，不是 Windows 原生 Wails 窗口截图，也没有使用真实模型/真实业务数据。DPR 1.25 是 Chromium 的 `deviceScaleFactor` 模拟，不等价于 Windows 125% 缩放后的原生窗口实机截图；A23 原生 DPI 验收仍不能凭此关闭。

## 实际执行

环境：Windows；`frontend` 目录；Node.js v24.20.0；`playwright-core` 1.66.0；Microsoft Edge（headless）。

```powershell
# 在 frontend 目录；脚本内置 Node HTTP static server 提供 frontend/dist（127.0.0.1:4173）
node e2e/a23-dpi-static-bridge.cjs
```

脚本：`frontend/e2e/a23-dpi-static-bridge.cjs`。
截图：`docs/engineering/screenshots/a23-workspace-<宽>x<高>-dpr<100|125>.png`。
完整原始 measure 数据：`docs/engineering/evidence/A23-dpi-measurements.json`（`issues` 全为 `[]`，`consoleErrors` 全为 `[]`）。

脚本行为：启动本地静态服务 → headless Edge → 使用与既有截图一致的合成 fixture（折叠水杯；一轮已成功会话、creative、ProfileGet 六类画像、pins、references）→ 打开「桌面折叠创意」→ 等「已分析 6 / 10」后截图并量测三栏 rect。未连接真实后端、未使用业务数据库。

## 实测结果

| 视口 (CSS px) | DPR | 截图物理像素 | 侧栏 px | 中栏 stage px | 右栏 px | htmlScrollWidth / innerWidth | 检查 |
|---|---:|---:|---:|---:|---:|---:|---|
| 1366×768 | 1 | 1366×768 | 280 | 736 | 350 | 1366 / 1366 | 通过 |
| 1366×768 | 1.25 | 1708×960 | 280 | 736 | 350 | 1366 / 1366 | 通过 |
| 1440×900 | 1 | 1440×900 | 280 | 810 | 350 | 1440 / 1440 | 通过 |
| 1440×900 | 1.25 | 1800×1125 | 280 | 810 | 350 | 1440 / 1440 | 通过 |
| 1920×1080 | 1 | 1920×1080 | 280 | 1290 | 350 | 1920 / 1920 | 通过 |
| 1920×1080 | 1.25 | 2400×1350 | 280 | 1290 | 350 | 1920 / 1920 | 通过 |

三栏边界（CSS px，均来自 `getBoundingClientRect`）：

- 1366×768：sidebar `left=0,right=280` → main/stage `left=280`，stage `right=1016 = rail.left` → rail `right=1366`；scrollWidth=1366。
- 1440×900：sidebar `0–280` → stage `280–1090` → rail `1090–1440`；scrollWidth=1440。
- 1920×1080：sidebar `0–280` → stage `280–1570` → rail `1570–1920`；scrollWidth=1920。
- 上述三组 CSS 宽度在 DPR 1 与 DPR 1.25 完全一致（只有截图像素按 `dpr` 等比放大）；`window.devicePixelRatio` 分别为 1 / 1.25。
- topbar 高 60；三组 `html.scrollHeight == innerHeight`（768 / 900 / 1080），`body.scrollWidth == innerWidth`；无 vertical/horizontal overflow 触发。
- 六个组合均检查：sidebar 左贴视口、main 从 sidebar 右边开始、`stage.right <= rail.left`、`rail.right <= innerWidth`、stage/rail 仍可见（未被 900px 断点隐藏）、截图 PNG 的 IHDR 尺寸等于 `viewport × dpr`。
- 1366×768 命中 `@media (max-height:790px)` 的紧凑间距规则，但三栏宽度与边界不变、无横向溢出。两侧 CSS 变量在该视口为 `--left: clamp(210px,20.875vw,280px)`（取 280）与 `--right: clamp(260px,26.25vw,350px)`（取 350）。

## 截图清单

- `a23-workspace-1366x768-dpr100.png`（1366×768）
- `a23-workspace-1366x768-dpr125.png`（1708×960）
- `a23-workspace-1440x900-dpr100.png`（1440×900）
- `a23-workspace-1440x900-dpr125.png`（1800×1125）
- `a23-workspace-1920x1080-dpr100.png`（1920×1080）
- `a23-workspace-1920x1080-dpr125.png`（2400×1350）

逐张目测确认：三栏（左导航 / 中对话 / 右参考）在 1366 与 1920 最小/最大组合仍完整、不裁掉右栏，文字无横向溢出；截图只是上述一个已开历史会话的状态，不含其它页面。

## 已知限制 / 未做（不构成 A23 完成声明）

- 以上均为**浏览器视口 + DPR emulation**，不是 1366×768/1440×900/1920×1080 或 125% Windows DPI 的 **原生 Wails 窗口实机对照**，也不是安装包真实运行截图。
- 未做参考 HTML（`docs/prototype/ViralMind-v1.3.1.html`）同尺寸的逐项对照；未量测独立键盘焦点/侧栏滚动行为。
- 数据是静态桥合成 fixture（有像素化/合成内容），不能作为真实模型质量或 A23 全九项交互完成证据。
- 真实后端浏览器级尝试见 `docs/engineering/evidence/A23-real-backend-browser-smoke.md`：Wails dev 的 HTTP DevServer 与真实 Go 后端打通了启动、GetHealth、UI 新建产品与页面跳转；不是 native 点击 E2E，未跑模型/全业务链。

## 回退门禁复核

本次任务只新增/修改 docs 证据与 frontend/e2e 脚本，未改生产源码。作为无回归确认：`npm run typecheck` exit 0；`npm test` 18 files / 94 tests passed。
