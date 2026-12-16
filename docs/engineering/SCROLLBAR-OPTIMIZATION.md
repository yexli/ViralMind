# 滚动条样式与自动显隐优化（2026-12-16）

## 目标

- 与当前蓝白 UI 一致的主题化细滚动条（代替 Windows 默认粗灰滚动条）。
- 非常驻：滚动时短暂显示，停止约 1.1s 后淡出为透明；鼠标移到滚动条 thumb 上或拖动时显示（可用鼠标抓取）。
- 检查并统一其他界面的滚动条（工作台、设置、知识库、模态、列表、textarea、抽屉等）。

## 实现

### 主题样式（`frontend/src/styles/base.css`）

- 新 token：`--scrollbar-thumb:#c2d4ef`、`--scrollbar-thumb-hover:#91b1e4`、`--scrollbar-thumb-active:#5f86d6`。
- 全局 `*::-webkit-scrollbar`：宽/高 10px（原系统约 15px）；track/track-piece/corner 透明；button 隐藏。
- `*::-webkit-scrollbar-thumb`：透明、3px 透明边框 + content-box、999px 圆角、min-height/min-width 34px 的细胶囊。
- 状态：`*[data-scrolling="true"]::-webkit-scrollbar-thumb` → `--scrollbar-thumb`；`:hover` → `--scrollbar-thumb-hover`；`:active` → `--scrollbar-thumb-active`。无滚动条时轨道与背景融合，不抢内容。
- 不使用 `scrollbar-color`/`scrollbar-width`，避免 Chromium 中标准属性覆盖 `::-webkit-scrollbar` 自定义样式。

### 自动显隐（`frontend/src/composables/useAutoHideScrollbars.ts`）

- `App.vue` mounted 时 `installAutoHideScrollbars()`，unmount 清理 listener/timer/attribute。
- 以 capture 监听 `window` 的 `scroll`，取真正滚动元素；设置 `data-scrolling="true"`；重复滚动会重置计时。
- `SCROLLBAR_ACTIVE_MS = 1100`；停止滚动 1.1s 后移除属性，CSS 立刻回到透明（非常驻）。捕获 document/window scroll 兼容 root；同时防止主体滚动兜底。
- 鼠标只悬在滚动条 thumb 上会显示；滑过内容区不会常亮。

### 统一滚动容器（解决根滚动条无法动态显色）

- 原先设置/知识库等整页滚动是 document/根滚动条：WebView2 中设置 `html[data-scrolling]` 后 computed style 已变，但根滚动条没有稳定重绘（实际截图仍无滚动条）；workbench 的 `.stage` 元素滚动条则可以。
- 将 `<RouterView/>` 放入新增 `<div id="main-scroll" class="app-scroll">`；`.app-main` 变为 `height:100dvh; display:flex; flex-direction:column; overflow:hidden;`；`.app-scroll { flex:1; min-height:0; overflow-y:auto; overflow-x:clip; }`。顶栏留在滚动容器外（始终固定）。
- `App.vue` watch `route.fullPath` 后对 `.app-scroll` 设 `scrollTop=0`，保持切换页面回到顶部。
- 所有页面滚动现在都是普通元素滚动，被同一套 `data-scrolling` 规则覆盖；`scroll` 事件 target 为 `.app-scroll`。

## 全部可滚动区域审计

通过 `grep overflow:auto|scroll`（frontend/src/styles）+ textarea 原生滚动 + 实际页面排查：

| 区域 | 选择器 | 优化后 |
|---|---|---|
| 主页面内容（新增） | `.app-scroll` | 自定义主题滚动条 + 自动显隐；路由切换回顶 |
| 侧栏 / 历史 | `.app-sidebar`、`.hist` | 全局样式生效；窄高时自动显隐 |
| 工作台舞台 / 右栏 | `.stage`、`.rail` | 全局样式；截图验证自动显隐 |
| 模态正文 | `.inner` | 全局样式；长表单自动显隐 |
| 参考抽屉 / 移动导航 | `.drawer-panel`、`.mobile-nav-panel` | 全局样式 |
| 原始案例代码块 | `.case-raw` | 全局样式（纵向） |
| 批量条目 / 摘录 code | `.batch-items`、`.batch-excerpt code` | 全局样式（含 code 横向滚动条） |
| 复盘项目 / 备份列表 | `.review-item-list`、`.backup-list`、`.backup-file-list` | 全局样式 |
| 案例/Wiki 选择列表 | `.picker-list` | 全局样式 |
| 文本域 | 全部 `textarea` | 同主题细圆角并自动显隐 |

说明：系统 `<select>` 下拉菜单/原生窗口菜单不是页面滚动条，不上主题；无其他额外滚动条。

## 验证

- 前端 `npm test`：**23 files / 107 tests passed**（新增 `scrollbar-auto-hide.spec.ts` 3 tests + `app-scroll-container.spec.ts` 1 test）；`npm run typecheck`、`npm run build` 通过。
- Go 既有门禁仍为 69 pass / vet 0；本次仅前端与文档改动。
- 真实窗口（1330×997，125% DPI）系统设置页：静止截图右30px的蓝色像素 29（只来自顶部健康点）；滚动后 200ms 截图 **4015** 个蓝色像素，纵向贯穿右侧；停止 1.5s 后又回 29，确认为自动显隐。截图：`screenshots/scrollbar-settings-hidden.png`、`scrollbar-settings-scrolling.png`、`scrollbar-settings-hidden-after.png`。
- 工作台（`.stage`）：同样三张截图 `scrollbar-workbench-hidden/scrolling/hidden-after.png`，滚动时右侧细蓝胶囊出现、1.5s 后消失。
- 路由 reset：从滚动的系统设置切回创意工作台时 scrollTop=0（单元测试 + 实际截图可见顶部内容）。
- Wails 最终构建 exit 0；真实启动 app.ready → window.aspect_hook_installed → app.closed；NSIS 安装→启动→卸载→快捷方式消失/用户数据保留复跑通过。
- 最终 exe 19,917,824 bytes SHA256 `f9e70974…1441`；installer 10,884,752 bytes SHA256 `e2b5b34b…943e`（完整值见 `evidence/P6.2-artifact-hashes.txt`）。

## 说明

- 之前截图 `window-chrome-4x3-initial.png` / `window-chrome-4x3-resized.png` 拍摄于本次滚动条优化前，可见旧的 Windows 粗灰滚动条，可作为优化前对照。
- 滚动条在停止后透明但仍占 10px 稳定槽位，避免内容横向跳动；轨道与页面同色，视觉上不再常驻。
