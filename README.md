# ViralMind AI v1.3.1

Windows 本地优先的短视频创意策略桌面软件。它把“产品档案 → 原始提示词案例 → 结构化分析 → 自研 Wiki 经验 → 有证据的创意大纲 → 迭代、查重与效果复盘”放在一个本机应用里，不依赖 WeKnora、Docker、云端数据库或独立向量库。

技术栈：Wails v2（Go 后端）+ Vue 3 / TypeScript 前端 + 内嵌 SQLite（WAL、FTS5）。模型通过用户自己的 OpenAI 兼容连接提供；本地建档、FTS 检索、Wiki 与复盘数据始终在本机。

## 当前交付状态（请先读）

- 最终验收（2026-12-16）：**17/17 个工作包 DONE**；A01–A26 PASS；A27 按验收原文允许的“显式阻塞”口径记录（未冒称达标）。Go 69 pass、前端 107 tests、Wails 全量构建、真实启动及 NSIS 安装→启动→卸载冒烟均通过。详见 [docs/engineering/FINAL-REVIEW.md](docs/engineering/FINAL-REVIEW.md) 与 [docs/engineering/ACCEPTANCE-STATUS.md](docs/engineering/ACCEPTANCE-STATUS.md)。
- 2026-12-16 已用用户授权的 DeepSeek Flash / SiliconFlow 测试密钥完成真实能力探测与全链路实测（分析→Wiki→工具 Agent→v1/迭代 v2→AI 查重→反馈→模型综合复盘）；实测发现并修复了 Wiki token 截断与 SQLite 死锁。A27 已有两次重复的机器标注 v2 基线，但正式人工盲评未执行，不能称 AI 质量达标；普通 `go test ./...` 仍只用假 provider。
- 安装包未签名，Windows 可能显示未知发布者提示；不要绕过系统安全警告。进度、未验证项与验证命令详见 [docs/engineering/ACCEPTANCE-STATUS.md](docs/engineering/ACCEPTANCE-STATUS.md) 与 [docs/engineering/PROGRESS.md](docs/engineering/PROGRESS.md)。

**后续缺陷修复（2026-12-16）**：修复白底图/批量录入文件对话框取消导致整软件退出（go-webview2 Focus 的本地补丁），并修复运行中复盘暂停竞态、任务面板取消不中断 handler、模态焦点逃逸、批量预览 TOCTOU、产品详情加载竞态等；回归后 Go 69 pass / 前端 107 tests。详见 [docs/engineering/BUGFIXES-2026-12-16.md](docs/engineering/BUGFIXES-2026-12-16.md)。

## 窗口与缩放

- 窗口为 Frameless 自绘标题栏；右上角有最小化、关闭按钮（蓝白圆角风格，悬停高亮）。
- 初始 4:3：默认最大 1200×900，按当前屏幕逻辑尺寸自适应缩小（最小 960×720），启动后居中。
- 拖动标题栏/左侧品牌区可移动窗口；拖任一边或角缩放时通过 WM_SIZING 约束保持精确 4:3。
- 滚动条：全局细圆角蓝白主题、非滚动时透明、滚动约 1.1s 内显示、hover thumb/拖动高亮；页面内容由统一 `.app-scroll` 容器滚动，所有文本域/列表/模态同规则。详见 [docs/engineering/SCROLLBAR-OPTIMIZATION.md](docs/engineering/SCROLLBAR-OPTIMIZATION.md)。
- 详细验证见 [docs/engineering/WINDOW-CHROME-4X3.md](docs/engineering/WINDOW-CHROME-4X3.md)。

## 安装与启动

1. 运行 `build/bin/ViralMind-amd64-installer.exe`（NSIS，当前用户安装；WebView2 运行时随包嵌入）。
2. 首次打开是空库工作台，没有样例产品、案例或 API 密钥。
3. 在左下「系统设置 → 模型管理」录入自己的连接：协议、HTTPS 根地址、模型 ID、别名和 API 密钥；先用合成探测确认能力，再按角色分配。
4. 也可以不配置模型：产品、案例、批量录入、全文检索与历史浏览可离线使用。AI 生成、分析、Wiki 归纳与复盘需要可用的对话模型。
5. 用户数据位于 `%LOCALAPPDATA%\ViralMind\`（`db/`、`assets/`、`logs/`、`backups/`、`credentials/`）。密钥用 Windows DPAPI 当前用户保护，数据库仅保存凭据引用；备份不含凭据。

## 主要工作流

1. **产品库**：图片经过魔数/解码/尺寸校验并按内容哈希落盘；维护名称、多标签、确认卖点与禁用说法。修改生成新修订。有关联案例时删除会被阻止。
2. **创意知识库**：原始案例保真录入、不可变修订、批量粘贴预览/逐条提交/重试；分析任务由持久队列执行，证据片段必须逐字出现在原文。
3. **自研 Wiki**：从当前有效分析增量归纳「开场钩子、视频结构、视觉表现、产品表达、营销方式、创意迁移」；保留版本、来源、冲突链接；来源修订/删除会使相关经验变为 stale 并退出检索，可复核重建或归档；回滚创建新版本并重新校验证据。
4. **工作台**：三段式创意大纲、逐段时长、确认卖点引用与证据回读；流式生成可取消，失败可重试；手动指定参考按会话保存，超出当前范围或版本失效时明确阻止。继续优化保留父版，六种方向加自定义要求；查重为本地四维候选比较，不输出伪重复率。
5. **深度复盘**：先预览范围，再冻结案例修订快照、逐项断点处理并生成不可改写的聚合报告；源变更只追加过期标记，失败/过期不算完整。
6. **效果反馈**：按确切创意版本手动记录发布时间、播放、成交与备注；空值与 0 独立保存，不回写 Wiki 或检索。

## 开发与验证

需要 Windows 11 x64、Go（go.mod 指定版本）、Node.js/npm（锁文件）、Wails v2 CLI 与 NSIS。

```powershell
# 后端测试与静态检查
go test ./... -count=1
go vet ./...

# 前端检查
cd frontend
npm ci
npm run typecheck
npm test
npm run build

# 生成 Windows 应用与 NSIS 安装包（重新生成 Wails 绑定）
wails build -platform windows/amd64 -clean -nsis -installscope user -webview2 embed
```

也可以使用 `scripts/test.ps1` 与 `scripts/build.ps1`。`wails build` 会运行 frontend 构建并更新 `frontend/wailsjs` 绑定。

## 数据保护与恢复

- SQLite 使用 WAL、外键、busy timeout 和单逻辑写入器；迁移前对已有数据库先做一致快照。
- 备份由 Go 后端生成 ZIP：`VACUUM INTO` 数据库快照 + 图片资源 + SHA-256 清单；不含 DPAPI 凭据、日志或临时文件。备份先写增长临时文件再原子重命名。
- 恢复会拒绝路径穿越、符号链接、重复项、超限体积、清单/哈希/schema 不兼容的归档；在临时目录通过 SQLite 完整性检查后才登记「下次启动恢复」。下次启动在打开数据库前把旧 DB/资源移入 `backups/prerestore-*` 保留，再切换新数据；失败尝试回滚。
- 软件为单实例；卸载不会自动删除用户数据，删除数据需明确二次确认。

## 许可与来源

依赖版本与许可证记录见 [docs/engineering/DEPENDENCIES.md](docs/engineering/DEPENDENCIES.md)。本项目未使用 WeKnora 或 Docker 的代码/运行依赖。静态原型仅作为 UI 基准，不嵌入生产包。
