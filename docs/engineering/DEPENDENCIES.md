# 直接依赖与许可证基线

| 组件 | 固定版本 | 许可证（包元数据/源码核对） | 用途 |
|---|---|---|---|
| Wails | v2.17.1 | MIT | Windows 桌面窗口、Go 绑定、事件、NSIS 打包 |
| modernc.org/sqlite | v1.64.0 | BSD-3-Clause | 纯 Go SQLite、FTS5、WAL、事务 |
| Vue | 3.5.47 | MIT | 前端框架 |
| Pinia | 4.1.0 | MIT | 会话界面状态 |
| Vue Router | 5.7.1 | MIT | 三个业务页与设置路由 |
| @lucide/vue | 1.92.0 | ISC | 界面图标（替代已弃用的 lucide-vue-next） |
| Vite | 8.4.4 | MIT | 前端构建 |
| TypeScript | 5.9.3 | Apache-2.0 | 类型检查（因 vue-tsc 3.4.1 不兼容 TS 7 的 exports，回退 5.9.3） |
| vue-tsc | 3.4.1 | MIT | Vue 类型检查 |
| Vitest | 5.1.2 | MIT | 前端单元测试 |
| Vue Test Utils | 2.6.0 | MIT | 组件测试 |
| jsdom | 31.3.0 | MIT | 测试 DOM 环境 |
| playwright-core | 1.66.0 | Apache-2.0 | 浏览器契约截图（使用系统 Edge） |
| Node.js | 24.20.0 | MIT 及第三方声明 | 前端工具链（开发/构建） |
| NSIS | 3.13 | zlib/libpng | 仅安装包构建（本机工具） |

以上版本全部精确固定；`frontend/package-lock.json` 由 `npm install` 后以 `npm ci` 复验生成。完整传递依赖许可证保留在 npm 锁文件和 Go 模块缓存中；发布前复核并产出第三方声明。

## go-webview2 本地补丁（2026-12-16）

- `github.com/wailsapp/go-webview2` v1.0.22（MIT，版权见 `third_party/go-webview2/LICENSE`）经 `go.mod replace` 指向 `third_party/go-webview2`。仅 `pkg/edge/chromium.go` 的 `Chromium.Focus` 改为 best-effort，不再在 `MoveFocus` 返回 `E_INVALIDARG` 时 `os.Exit(1)`；其余文件保留上游原样。原因、复现与验证见 `BUGFIXES-2026-12-16.md`。
