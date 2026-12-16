
<div align="center">
  <img src="docs/engineering/screenshots/scrollbar-workbench-hidden.png" alt="ViralMind AI 创意工作台" width="860" />
  <h1>ViralMind AI</h1>
  <p><strong>从产品事实到可复用的短视频创意策略</strong></p>
  <p>Windows 本地优先的 AI 创意策略桌面工作台</p>
  <p>
    <img alt="Version" src="https://img.shields.io/badge/version-1.3.1-2563eb" />
    <img alt="Platform" src="https://img.shields.io/badge/platform-Windows%20x64-64748b" />
    <img alt="Wails" src="https://img.shields.io/badge/Wails-v2.17.1-2563eb" />
    <img alt="Go" src="https://img.shields.io/badge/Go-1.26.0-00add8" />
    <img alt="Vue" src="https://img.shields.io/badge/Vue-3.5-42b883" />
    <img alt="SQLite" src="https://img.shields.io/badge/SQLite-local--first-0f766e" />
  </p>
  <p>
    <a href="release/ViralMind-AI-v1.3.1-windows-amd64-installer.exe"><strong>⬇️ 下载 Windows 安装包</strong></a>
    ·
    <a href="#核心功能">核心功能</a>
    ·
    <a href="#技术架构">技术架构</a>
    ·
    <a href="#开发">本地开发</a>
    ·
    <a href="docs/engineering/ACCEPTANCE-STATUS.md">验收状态</a>
  </p>
</div>

---

ViralMind AI 将“产品档案 → 原始提示词案例 → 结构化分析 → 自研 Wiki 经验 → 有证据的创意大纲 → 迭代、查重与效果复盘”放进一个本机桌面应用。

它不是把内容丢给模型直接生成：每条经验都要有原文证据，每次生成都可追溯来源，源数据变化会让旧经验失效，失败和过期不会被算作完成。**默认本地运行，不需要 Docker、云端数据库或独立向量库；模型通过用户自己的 OpenAI 兼容连接提供。**

## 核心功能

| 模块 | 你会得到什么 |
|---|---|
| **产品库** | 产品图片、标签、确认卖点、禁用说法与修订历史；图片按魔数、解码和尺寸校验，以内容哈希落盘 |
| **创意知识库** | 原始提示词案例保真入库、不可变修订、批量录入、结构化分析；证据片段必须逐字出现在原文 |
| **自研 Wiki** | 从当前有效分析归纳开场钩子、视频结构、视觉表达、产品表达、营销方式与创意迁移；保留来源、冲突与版本 |
| **创意工作台** | 三段式创意大纲、逐段时长、证据回读、流式生成与取消；六种继续优化方向与自定义要求，保留父版 |
| **查重与迭代** | 本地四维候选对比，不输出伪重复率；迭代版本可对比、可收藏、可追溯 |
| **深度复盘** | 预览范围 → 冻结修订快照 → 断点续跑 → 不可改写报告；模型可做 AI 对比与综合复盘 |
| **效果反馈** | 按确切创意版本记录发布时间、播放、成交与备注；空值与 0 独立保存 |
| **模型管理** | 支持 DeepSeek、SiliconFlow 等 OpenAI 兼容连接；探测能力后按角色分配对话、向量、视觉与重排模型 |
| **本地数据保护** | SQLite WAL / FTS5 / 外键，持久任务队列，可断点取消；带校验的备份与恢复、启动前回滚保护 |
| **桌面体验** | 4:3 自适应窗口、无边框自绘标题栏、右上角最小化/关闭按钮、主题化自动显隐滚动条 |

### 界面截图

![ViralMind AI 创意工作台](docs/engineering/screenshots/scrollbar-workbench-hidden.png)

更多界面状态截图见 [docs/engineering/screenshots](docs/engineering/screenshots/README.md)。

## 下载与安装

**最新版：v1.3.1（Windows x64）**

[下载 ViralMind AI v1.3.1 安装包](release/ViralMind-AI-v1.3.1-windows-amd64-installer.exe)

- 文件大小：10,884,752 bytes
- SHA-256：`e2b5b34bfb210147d73da3312737c0c016f7c12478fd9272ef7339e478b3943e`
- 安装器：NSIS，当前用户安装；WebView2 运行时随包嵌入
- 支持：Windows 11 x64（当前构建与实机验收环境；未验证其他 Windows 版本）

**安装前校验（PowerShell）：**

```powershell
Get-FileHash .\ViralMind-AI-v1.3.1-windows-amd64-installer.exe -Algorithm SHA256
# 应输出 E2B5B34BFB210147D73DA3312737C0C016F7C12478FD9272EF7339E478B3943E
```

> 安装包未签名，Windows 可能显示“未知发布者”提示；请先核对上面的 SHA-256，不要绕过系统安全警告。哈希清单见 [release/SHA256SUMS.txt](release/SHA256SUMS.txt)。

### 首次启动

1. 运行安装器，安装后从开始菜单/桌面快捷方式打开 **ViralMind AI**。
2. 首次启动为空库工作台，不包含样例产品、案例或 API 密钥。
3. 打开左下角 **系统设置 → 模型管理**，添加自己的 OpenAI 兼容连接（HTTPS 根地址、模型 ID、别名与 API 密钥），先做能力探测，再按角色分配。
4. 不配置模型也能离线使用产品、案例、批量录入、全文检索与历史浏览；AI 生成、分析、Wiki 归纳与复盘需要可用模型。

### 用户数据在哪里？

| 路径 | 内容 |
|---|---|
| `%LOCALAPPDATA%\ViralMind\db\` | `viralmind.sqlite`（WAL、FTS5、外键；当前 schema v12） |
| `%LOCALAPPDATA%\ViralMind\assets\` | 产品图片等本地资源 |
| `%LOCALAPPDATA%\ViralMind\backups\` | 备份与恢复前保护快照 |
| `%LOCALAPPDATA%\ViralMind\logs\` | 本机运行日志 |
| `%LOCALAPPDATA%\ViralMind\credentials\` | Windows DPAPI 保护的模型凭据（数据库仅存引用） |

- API Key 不进入 SQLite 明文、不进入备份。
- 卸载不会自动删除用户数据；删除数据有二次确认。
- **备份**：系统设置 → 数据安全 → 创建备份。备份使用 SQLite `VACUUM INTO` 一致快照 + 图片资源 + SHA-256 清单。
- **恢复**：先校验清单、哈希、体积与 schema；下次启动前保留旧数据快照，新数据检查通过后再切换。
- 应用为单实例；删除/恢复等破坏性操作需要明确确认。

## 技术架构

```text
┌─────────────────────────────  Vue 3 + TypeScript  ─────────────────────────────┐
│  三栏工作台 · 产品库 · 创意知识库 · 系统设置 · 模态/抽屉 · 主题与无障碍样式    │
└───────────────────────────────┬───────────────────────────────────────────────┘
                                │ Wails bindings / runtime events
┌───────────────────────────────▼───────────────────────────────────────────────┐
│                    Go：App API → 领域服务 → 持久化与检索                        │
│  product · knowledge · wiki · creative · retrieval · review · settings · tasks │
└───────────────┬───────────────────────────────────┬───────────────────────────┘
                │                                   │
        SQLite（WAL + FTS5）               OpenAI 兼容模型连接（用户自带）
        %LOCALAPPDATA%\ViralMind              DeepSeek / SiliconFlow 等
                │                                   │
      FTS5 trigram + 本地向量检索            证据校验 · schema 校验 · 流式事件
```

- **桌面壳**：Wails v2.17.1（MIT）；Go 1.26.0；Windows x64。
- **前端**：Vue 3.5 + TypeScript 5.9 + Vite 8 + Pinia + Vue Router；图标 @lucide/vue。
- **存储**：modernc.org/sqlite v1.64.0（纯 Go，无 cgo）；WAL、FTS5 trigram、外键约束、单逻辑写入器。
- **本地检索**：FTS5 关键词检索 + 本地向量/混合检索，不依赖独立向量库。
- **后台任务**：持久任务队列，可取消、可恢复；分析/Wiki/复盘/备份等任务按断点推进。
- **模型层**：OpenAI 兼容的对话、向量、视觉、重排接口；按角色分配连接与能力探测。
- **窗口壳**：Frameless 自绘顶栏；WM_SIZING 约束 4:3；启动按屏幕逻辑尺寸自适应（最大 1200×900，最小 960×720）；全局细圆角主题滚动条，滚动约 1.1 秒后自动隐藏。
- **第三方许可**：见 [docs/engineering/DEPENDENCIES.md](docs/engineering/DEPENDENCIES.md)。

### 目录结构

```text
.
├─ main.go / app.go / api*.go     # Wails 启动、窗口与前后端桥接 API
├─ internal/
│  ├─ app/ knowledge/ product/     # 业务服务与流程编排
│  ├─ creative/ retrieval/ wiki/   # 创意版本、检索引擎、经验归纳
│  ├─ review/ tasks/ backup/       # 复盘、持久任务队列、备份恢复
│  ├─ model/ settings/ platform/   # 模型适配、设置、DPAPI 凭据与日志
│  └─ store/sqlite/                # 数据库迁移、仓储与事务
├─ frontend/
│  ├─ src/views/ components/       # Vue 3 界面
│  ├─ src/stores/ services/        # Pinia 状态与后端调用
│  ├─ src/__tests__/ e2e/          # Vitest 单测与浏览器/真实后端冒烟
│  └─ src/styles/                  # 主题、布局与自动显隐滚动条
├─ docs/
│  ├─ PRODUCT.md / architecture/   # 产品与数据契约
│  └─ engineering/                 # 验收、测试证据、截图、依赖与 ADR
├─ release/                        # 已发布 Windows 安装包与 SHA-256 清单
├─ scripts/                        # Windows 构建/测试脚本
├─ third_party/go-webview2/        # go-webview2 本地 Focus 补丁
├─ build/windows/                  # Wails/NSIS 打包资源
├─ wails.json / go.mod / frontend/package.json
└─ README.md
```

## 开发

### 环境要求

- Windows 11 x64（当前构建与验收环境；未验证其他 Windows 版本）
- Go 1.26.0
- Node.js 24.20.0 + npm（以 `frontend/package-lock.json` 为准）
- Wails CLI v2.17.1
- NSIS 3.13（仅打安装包需要）

### 常用命令

```powershell
# Go 单测与静态检查
go test ./... -count=1
go vet ./...

# 前端检查
cd frontend
npm ci
npm run typecheck
npm test
npm run build
cd ..

# Windows 应用 + NSIS 安装包
wails build -platform windows/amd64 -clean -nsis -installscope user -webview2 embed
```

也可以使用 `scripts/test.ps1` 与 `scripts/build.ps1`。`wails build` 会运行前端构建并更新 `frontend/wailsjs` 绑定；生成物位于 `build/bin/`（被 Git 忽略）。

开发前请阅读 [AGENTS.md](AGENTS.md) 与 [docs/engineering/EXECUTION.md](docs/engineering/EXECUTION.md)。

## 项目状态与验收

- **最终验收（2026-12-16）**：17/17 个工作包 DONE；A01–A26 PASS；A27 按验收原文允许的“显式阻塞”口径记录。
- **自动化门禁**：Go `69 pass` / `go vet` 通过；前端 **23 files / 107 tests**；typecheck、build、Wails 全量构建通过。
- **真实验证**：Wails 真实窗口、原生窗口 UIA、DPI 125% 截图、NSIS 安装 → 启动 → 卸载 → 用户数据保留均已验证。
- **模型实测**：在用户授权下，使用 DeepSeek Flash 与 SiliconFlow 测试密钥完成了真实能力探测及“分析 → Wiki → 工具 Agent → 迭代 v2 → AI 查重 → 反馈 → 模型综合复盘”的全链路。
- **尚未完成**：正式人工盲评（A27）；安装包未签名；仅 Windows x64。

权威记录：

- [验收状态与剩余缺口](docs/engineering/ACCEPTANCE-STATUS.md)
- [最终复核与交付说明](docs/engineering/FINAL-REVIEW.md)
- [开发进度与证据索引](docs/engineering/PROGRESS.md)
- [窗口控件与 4:3 自适应](docs/engineering/WINDOW-CHROME-4X3.md)
- [滚动条样式与自动显隐](docs/engineering/SCROLLBAR-OPTIMIZATION.md)
- [2026-12-16 缺陷修复](docs/engineering/BUGFIXES-2026-12-16.md)
- [依赖与许可证](docs/engineering/DEPENDENCIES.md)

## 质量与安全原则

- 原始案例不可被生成内容污染；AI 输出必须经过 schema 与 evidence 校验，引用片段必须逐字出现在原文。
- 源修订/删除会使相关索引、Wiki 经验与生成依据失效；不允许“过期数据”混入检索。
- 任务必须幂等、可恢复、可取消；失败/过期不被计为完成。
- 不把 API 密钥写入数据库、日志、备份或仓库；删除/恢复前必须明确确认。
- 模型输出不是事实结论；请回看证据并人工判断，尤其是在对外发布之前。

## 反馈与贡献

欢迎通过 [GitHub Issues](https://github.com/yexli/ViralMind/issues) 报告问题或提出建议。

提交变更前请：

1. 阅读 `AGENTS.md` 与相关架构/数据契约；
2. 保持改动范围最小且可验证；
3. 运行后端 `go test ./... -count=1` / `go vet ./...`，以及前端 `npm run typecheck` / `npm test` / `npm run build`；
4. 不在 Issue、提交或测试证据中放入 API Key、个人数据、业务数据库或真实用户日志。

## 许可与来源

本项目为独立实现，未使用 WeKnora 或 Docker 的代码/运行依赖；静态原型仅作为 UI 基准，不嵌入生产包。第三方依赖及许可证记录见 [docs/engineering/DEPENDENCIES.md](docs/engineering/DEPENDENCIES.md)。主项目源码当前未附独立开源许可证；如需再分发或商用，请先确认作者授权。
