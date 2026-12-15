# 基线记录

状态：P0.1 工具链与打包链路已实测（2026-12-15，Asia/Shanghai）。后续工作包以自身证据追加。

## 实测环境

| 项目 | 实测值 |
|---|---|
| 操作系统 | Windows 11 家庭中文版 26H2，版本 10.0.26300.0，x64 |
| 硬件 | Intel Core i7-11800H，15.7 GB 内存，NVIDIA RTX 3050 Ti Laptop GPU |
| Go | go1.27.5 windows/amd64（`C:\temp\viralmind-tools\go`，官方 zip SHA-256 `d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847`） |
| Wails CLI / module | v2.17.1，`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1` |
| Node / npm | v24.20.0 / 11.19.0 |
| WebView2 | 158.0.4370.61（wails doctor Installed） |
| NSIS | 3.13（winget `NSIS.NSIS`，`C:\Program Files (x86)\NSIS`） |
| SQLite 驱动 / 引擎 | `modernc.org/sqlite v1.64.0` / SQLite 3.54.1（纯 Go，无 CGO） |
| 前端关键锁 | Vue 3.5.47、Vite 8.4.4、TypeScript 5.9.3、Vue-TSC 3.4.1、Pinia 4.1.0、Vue Router 5.7.1、@lucide/vue 1.92.0 |
| 包锁 | `go.mod` / `go.sum` / `frontend/package-lock.json`（`npm ci` 可复现） |

> 本机原无 Go/Wails/NSIS。工具安装在仓库外的 `C:\temp\viralmind-tools` 与系统 NSIS 目录，不随仓库提交。网络对 `proxy.golang.org`、`go.dev` 的 TLS/连接不稳定；通过官方 `dl.google.com` 下载 Go zip，并使用 `GOPROXY=https://goproxy.cn,https://goproxy.io,direct` 完成模块下载。只改变下载传输，不改变任何架构。

## 已执行能力验证

- `wails doctor` 退出码 0：Wails v2.17.1、Go 1.27.5、WebView2 158.0.4370.61、Node 24.20.0、npm 11.19.0、NSIS 3.13 均被识别；见 `docs/engineering/evidence/P0.1-wails-doctor.txt`。
- `go test ./internal/store/sqlite -v` 退出码 0：WAL 生效、foreign_keys=1、FTS5 trigram 中文匹配、参数化引号查询不破坏表结构、`VACUUM INTO` 一致备份可重新打开、空库关闭重开仍为零业务表；见 `docs/engineering/evidence/P0.1-sqlite-test.txt`。
- `cd frontend && npm run build` 退出码 0：vue-tsc 无错误，Vite 8.4.4 生产构建完成；见 `docs/engineering/evidence/P0.1-npm-build.txt`。
- `wails build -platform windows/amd64 -s -clean -nsis -installscope user -webview2 embed` 退出码 0：生成 `build/bin/ViralMind.exe` 与 `build/bin/ViralMind-amd64-installer.exe`；见 `docs/engineering/evidence/P0.1-wails-build.txt`。
- 真实启动 `ViralMind.exe`，窗口标题为 `ViralMind AI`；正常关闭后第二次启动成功；见 `docs/engineering/evidence/P0.1-real-start-restart.txt` 与 `P0.1-wails-empty-start.webp`。P0.1 占位 UI 无任何业务示例数据；空库与白板状态测试见上。

## 可复现命令（本机）

```powershell
$env:Path='C:\temp\viralmind-tools\gobin;C:\temp\viralmind-tools\go\bin;C:\Program Files (x86)\NSIS;'+$env:Path
Set-Location 'ViralMind-v1.3.1-final'
& wails doctor
& go test ./internal/store/sqlite -v
Set-Location frontend; & npm ci --no-audit --no-fund; & npm run build; Set-Location ..
& wails build -platform windows/amd64 -s -clean -nsis -installscope user -webview2 embed
```

## 尚未验证 / 后续门禁

- 安装包尚未在 P0.1 执行安装/升级/卸载（P6.2，G5）；安装包未签名，发布前需如实提示。
- 1366×768、1440×900、1920×1080 与 125% DPI 的 UI 对照截图、真实模型质量与完整业务回归（P6.1/P6.2）。
- 真实外部模型调用未授权且未提供密钥；后续仅在用户配置真实凭据后验证，不以伪造结果替代。

## 许可证与兼容性

- 直接运行依赖：Wails v2.17.1（MIT）、modernc.org/sqlite v1.64.0（BSD-3-Clause）；前端：Vue 3.5.47（MIT）、Pinia 4.1.0（MIT）、Vue Router 5.7.1（MIT）、@lucide/vue 1.92.0（ISC）。
- 构建/测试依赖（package-lock 锁定）：Vite 8.4.4（MIT）、TypeScript 5.9.3（Apache-2.0）、Vue-TSC 3.4.1（MIT）、Vitest 5.1.2（MIT）、Vue Test Utils 2.6.0（MIT）、jsdom 31.3.0（MIT）、playwright-core 1.66.0（Apache-2.0）。
- License 文本位于各依赖包与 npm 锁树中；发布清单和第三方声明将在 P6.2 汇总复核。
