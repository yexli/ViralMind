# 窗口右上角控件与 4:3 自适应（2026-12-16）

## 实现

- **Frameless 自绘窗口**：`main.go` 设置 `Frameless: true`，移除系统标题栏；原来的 `AppTopbar` 成为应用内的顶部窗口区。默认 `1200×900`（4:3），最小 `960×720`（4:3）。
- **右上角按钮**：`frontend/src/components/WindowControls.vue` 在 `.app-topbar .topbar-right` 末尾加入 `最小化窗口`（Minus 图标）和 `关闭窗口`（X 图标）两个按钮。沿用当前蓝白/圆角/细边框样式：浅色背景上方为中性图标，hover 变蓝；关闭 hover 使用既有危险色浅红。带 `aria-label` + `title`，Tab 可聚焦。
- **行为**：最小化调用 `window.runtime.WindowMinimise()`；关闭调用 `window.runtime.Quit()`，会走 Wails 正常退出并写 `app.closed`、释放运行时可关闭数据库。
- **可拖动**：`.app-topbar` 与 `.app-sidebar .brand` 设置 `--wails-draggable: drag`，所有顶栏按钮设置 `no-drag`；拖动顶部空白可移动无边框窗口。
- **4:3 自适应初始尺寸**：`app.startup` 调 `fitInitialWindow(ctx)`；用 Wails `ScreenGetAll` 的当前屏幕逻辑尺寸（当前 125% 缩放的 1536×864）计算 4:3 尺寸并 `WindowSetSize` + `WindowCenter`。有 48/64 边距并最大 1200×900、最小 960×720；在 1536×864 下得到 **1064×798**（物理 1330×997），不会像旧默认 1440×900 一样超出屏幕高度。
- **缩放拖拽保持 4:3**：`window_ratio_windows.go` 在启动后对 `wailsWindow` 窗口用 `SetWindowLongPtrW` 装 `WM_SIZING` 子类，读取 lParam RECT 并约束后写回（`RtlMoveMemory`）。左右/角拖动以宽度为准，上下边拖动以高度为准；宽度归到 4 的倍数保证宽高严格为 4:3。其他消息原样转回 Wails 原窗口过程；不支持/失败时只记日志，窗口仍可按初始 4:3 使用。
- **响应式 CSS**：侧栏宽度 `clamp(...)`，`desk` 中栏 1fr + 右栏 clamp，现有 `max-width` 断点保留；960×720 实测三栏无横向溢出，工作台表单在窄高下按现有规则换行、页面纵向可滚动。

## 验证（最终构建）

- Go `go test ./... -count=1 -v`：**69 pass / 0 fail**；`go vet ./...` 通过。新增 `window_size_test.go` 覆盖多种屏幕尺寸与全部边/角的 WM_SIZING 数学（4:3 精确）。
- 前端 `npm test`：**21 files / 107 tests passed**（新增 `window-chrome.spec.ts` 两个测试：右上角按钮存在并调用 Wails runtime、无 runtime 时安全）；typecheck、build 通过。
- 真实 Wails 窗口（当前屏幕逻辑 1536×864、125% DPI）启动：日志 `app.ready` → `window.aspect_hook_installed`；CUA 窗口 1330×997，即逻辑 **1064×798**，严格 4:3。居中：Win32 GetWindowRect 逻辑 x=236、y=10。初始截图：`screenshots/window-chrome-4x3-initial.png`。
- 真实 OS 鼠标（SetCursorPos/mouse_event，非 window-message 模拟）在窗口前台从右边缘向左拖：窗口 **1232×924**（物理），= 4:3；截图 `screenshots/window-chrome-4x3-resized.png`。WM_SIZING 调试日志（最终版已移除 println，仅保留证据）见 `evidence/WINDOW-CHROME-wm-sizing-debug.txt`：例如 `before 295 12 1600 1009` → `after 295 12 1599 990`；系列 after 矩形宽度均为 4 的倍数且 width×3=height×4。
- 最小化按钮：窗口 `IsIconic=true`，恢复后仍可导航；关闭按钮：进程退出并记录 `app.closed`。在缩放→最小化→恢复→关闭链路上也复验成功（`app.closed` 21:56:05）。
- 最终哈希：exe 19,917,824 bytes SHA256 `f9e70974…1441`；installer 10,884,752 bytes SHA256 `e2b5b34b…943e`。完整值见 `evidence/P6.2-artifact-hashes.txt`。

## 备注

- 用户可见的主要变化：系统标题栏移除，顶栏首行左侧仍显示页面标题，右上角变成与当前 UI 风格一致的自绘最小化/关闭按钮；窗口初始尺寸会按屏幕收缩，拖拽改变大小保持 4:3。
- `window_ratio_windows.go` 的窗口过程子类只在 Windows 编译；当前产品目标为 Windows amd64。
