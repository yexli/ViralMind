# 启动与续作（任何开发工具）

## 首次开发指令（直接复制）

请作为 ViralMind AI 项目的全栈工程师，按仓库内 AGENTS.md 与 docs 下全部规范执行从零开发，不得 clone 或二开 WeKnora，不依赖任何既有知识库平台。当前项目为 Windows 优先的独立桌面应用，使用 Wails v2、Go、Vue3/TypeScript、SQLite、FTS5、本地向量及外部模型 API。以 docs/prototype/ViralMind-v1.3.1.html 为唯一 UI 基准，保持三栏布局及常驻无关闭按钮的右栏、三个业务页和已确认九项功能。原型仅用于展示，禁止将其 mock、模板生成、localStorage 当生产实现。

先读 PRODUCT、IMPLEMENTATION、REPOSITORY、DATA-CONTRACT、EXECUTION、WORKPACKAGES、ACCEPTANCE、UI-ACCEPTANCE 和 PROGRESS。检查当前目录与 Git 状态，避免覆盖已有项目。执行 P0.1，核验实际工具链，初始化新 Wails 项目、固定版本、建立目录和真实 smoke tests；按工作包依赖与质量门禁持续开发。每包完成实际代码、测试、进度记录，依赖满足则自动继续；遇到环境/模型/真实 Windows 测试阻塞要记录，不伪造成功。未经授权不推送、收费调用、破坏性操作、改变冻结架构或功能范围。最终形成可安装软件而非仅给方案。

## 后续接管指令

读取 AGENTS.md、项目实施规范、WORKPACKAGES.json、PROGRESS.md、最近的 Git 差异和实际源码。核对已完成任务的测试证据，继续首个依赖满足的未完成工作包；不重复已通过的工作，不跳过测试，不把已写未验证的代码标记为 DONE。每包记录测试、风险、真实阻塞与下一步；保持原始 UI 与架构范围。
