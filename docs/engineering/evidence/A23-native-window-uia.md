# A23 真实 Wails 原生窗口 UIA 验证（2026-12-16）

## 环境与边界

- 启动 `build/bin/ViralMind.exe`（A19/A20 重建版，SHA256 6d7cbeb2…1206），`VIRALMIND_DATA_DIR=C:\temp\vm-native-cua-d8d21407` 隔离空库；未接触正式数据。
- 用 CUA 在真实 Windows Wails 窗口上读取 Window accessibility tree 并 `Invoke`/`setValue`：windowId 527480，title `ViralMind AI`。窗口截图 1638×1004（CUA 返回的窗口画面，含原生标题栏）。不是 headless 静态桥。
- 截图存 `docs/engineering/screenshots/a23-native-window-*.webp`（4 张真实窗口画面）：workbench、knowledge、settings、product-validation。

## 实际执行的原生交互

1. 从工作台（空库真实状态）通过 UIA Invoke `产品库` → 显示 `0 个产品 · 0 条原始案例`、`还没有产品`。
2. UIA Invoke `新增产品` → 产品表单出现；setValue 写入名称 `A23 原生窗口验证产品`、标签 `A23原生`，Toggle 白底确认，Invoke `保存产品` → 页面显示 `请先选择产品白底图。`（必填校验，未保存）。
3. Invoke `取消保存产品` → 回产品页；Invoke `创意知识库` → 真实空态 `还没有原始案例`；Invoke `系统设置` → 模型管理空态/标签；Invoke `创意工作台` → 首页。
4. Invoke 原生窗口标题栏 `关闭` → 进程退出。未写正式数据，未调用外部模型；临时目录在 %TEMP%/C:\temp 之外未提交。

## 仍然没有做的事（不能冒充）

- 这是原生 UIA 导航 + 表单必填校验截图，不是完整九项流程的 native 点击 E2E；没有在 native 文件中做文件选择器上传并完成产品保存。产品创建/保存通过 `wails dev` HTTP DevServer 的无 mock 浏览器烟测单独验证（A23-real-backend-browser-smoke.md）。
- 没有 Windows 原生 125% DPI 缩放实机对照、没有同尺寸参考 HTML 逐项像素 diff/键盘全流程；DPR 1.25 图是 Chromium deviceScaleFactor 模拟。A23 仍不能声称完全关闭。
