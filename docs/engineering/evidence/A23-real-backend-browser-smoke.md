# A23 真实后端浏览器级 E2E 尝试（2026-12-16）

## 结论

**可执行的浏览器级烟测成功，但不是 native 点击 E2E。** 通过 `wails dev` 提供 HTTP DevServer (`http://localhost:34115`) 与 `/wails/ipc.js` 桥，Playwright 驱动的 Chromium 页面调用了**真实 Go 后端**的 `GetHealth`，并通过 UI 在隔离数据目录里新建了一个产品；未使用 static bridge / addInitScript。

本次只能覆盖：启动就绪、真实 bridge、产品库空态、UI 新建产品、知识库/任务/数据安全页的基本路由。**没有**跑完整九项交互、模型配置/生成/真实模型调用，也没有做 native Wails 窗口的点击或按键 E2E；不能据此关闭 A23。

## 尝试 1：启动已构建的 ViralMind.exe + WebView2 远程调试（失败）

- 设置 `VIRALMIND_DATA_DIR` 为新的临时目录，并设置 `WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=9333 --remote-allow-origins=*`，启动 `build\bin\ViralMind.exe`（PID 28288）。
- 进程存活（窗口 `ViralMind AI`，日志 `app.ready`，version 1.3.1 / schemaVersion 12 / migrationsApplied 12），`msedgewebview2.exe` 子进程已启动；但 WebView2 的命令行没有 `--remote-debugging-port`，`127.0.0.1:9333` 一直 ECONNREFUSED，无法用 Playwright/CDP 附着。
- 原因线索：`go-webview2` 的 `webviewloader` 会重写 `WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS` 环境变量，Wails v2.17.1 的 `AdditionalBrowserArgs` 也不在公开的 `options.App` 字段里；不改生产代码无法通过该环境变量打开 CDP。随后用 `taskkill /PID 28288 /T /F` 结束该进程树。
- 这是“真实 exe 的浏览器级 CDP 附着”尝试，**没有**启动失败/卡死；但无 CDP 端口即无法自动点按，未声称完成任何 native 交互。

## 尝试 2：wails dev HTTP DevServer + 真实 Go 后端（成功）

第一次直接运行 `wails.exe dev` 报 `exec: "go": executable file not found in %PATH%`（退出 1），把 Go 加入 PATH 后成功。

实际启动命令（PowerShell 形态，数据目录为新的隔离临时目录）：

```powershell
$env:Path = 'C:\temp\viralmind-tools\go\bin;' + $env:Path
$env:VIRALMIND_DATA_DIR = 'C:\Users\叶子\AppData\Local\Temp\a23-wailsdev-e2e-1797356695310'
& 'C:\temp\viralmind-tools\gobin\wails.exe' dev -m -noreload -nogorebuild -skipbindings -loglevel Info
```

启动后 Wails 日志显示 `VITE v8.4.4 ready ... http://localhost:5173/`、`Using DevServer URL: http://localhost:34115`，并生成 `ViralMind-dev.exe`。另开 shell 运行：

```powershell
$env:A23_DEV_URL = 'http://localhost:34115/'
node e2e/a23-real-backend-browser-smoke.cjs
```

脚本：`frontend/e2e/a23-real-backend-browser-smoke.cjs`（Playwright 启动系统 Edge，无任何 mock bridge）。输出摘要：

- `httpStatus=200`，首页标题「创意工作台 · ViralMind」，页面出现「开始你的第一次创作」。
- `window.go.main.App.GetHealth()` 真实返回：
  ```json
  {"dataDir":"C:\\Users\\叶子\\AppData\\Local\\Temp\\a23-wailsdev-e2e-1797356695310","schemaVersion":12,"status":"ready","version":"1.3.1"}
  ```
- 点击侧栏「产品库」→ 真实空态「还没有产品」→ 点「新增产品」→ `setInputFiles` 上传脚本生成的 320×240 白底 PNG（后端实际存为 `image/png` 320×240，862 bytes）→ 填名称「A23 真实后端浏览器烟测产品」、标签 `A23`、勾选白底确认 → 点「保存产品」→ 页面进入 `#/products/866ed73e-d6b1-4fa1-a250-575d64242470` 并显示「产品概览」。
- 再次调用真实 `ProductList()`，`ok:true`，返回该产品（id、name、tags、image 等）；之后 hash 路由到知识库/任务/数据安全分别看到「还没有原始案例」「还没有知识任务」「备份与恢复」「当前没有待生效的恢复。」。
- 成功步骤：`home-loaded → real-health-called → products-empty-via-ui → product-created-via-ui → screenshot-saved → knowledge-empty-via-hash → tasks-empty-via-hash → data-safety-loaded`。
- 真实后端浏览器截图：`docs/engineering/screenshots/a23-real-backend-product-1440.png`（1440×900，来自 `http://localhost:34115` 的 dev server 页面，不是 native 窗口截图）。
- 临时数据目录为 `C:\Users\叶子\AppData\Local\Temp\a23-wailsdev-e2e-1797356695310`，**未提交**、不含业务数据库/凭据；仅含本次新建的测试产品和 Wails 初始化产物。

### 观察到的 dev 模式告警（不隐瞒）

- `consoleErrors=[]`；但浏览器 `pageerror` 在启动时出现一次 Wails dev 的 `/wails/ipc.js:32`：`TypeError: Cannot read properties of null (reading 'nodes')`。此后真实 `GetHealth` 与所有 UI 步骤均成功。
- wails dev 控制台出现 `Dev server request rejected: Host "wails.localhost:34115" is not an allowed host; ...`（原生窗口默认 wails host）以及多条 `Unknown message from front end: runtime:ready`。我们的浏览器测试走明确允许的 `localhost:34115` 成功；未验证 wails dev 原生窗口本身是否完全正常。启动日志摘要见 `A23-wails-dev-start.txt`。
- 第一次上传用了错误 PNG filter 导致图片未导入（UI 无「更换产品白底图」），修正生成器后重跑成功；不是产品缺陷。

## 未做 / 仍不能声称

- native Wails 窗口点击/键盘全流程 E2E（本尝试是 HTTP DevServer 的浏览器级烟测，明确不是 native-click E2E）。
- 全九项 UI-ACCEPTANCE 流程、真实模型配置/生成/查重/复盘/任务/Dpi 原生窗口验收。
- 只测试了隔离空数据目录的新建产品流程，没有操作正式数据目录或任何用户凭据。

清理：wails dev 作业/进程树已终止，5173 与 34115 监听已关闭（无遗留 job）。
