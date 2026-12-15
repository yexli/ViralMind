# 目标仓库结构（Wails v2，P0 实际初始化后锁定）

```text
ViralMind/
├── AGENTS.md                  # 工具无关的开发规范
├── README.md                  # 开发及运行说明
├── START.md                   # 启动 / 接管
├── .gitignore
├── go.mod / go.sum
├── main.go                    # Wails 启动、生命周期、composition root
├── wails.json                 # Wails 工程配置
├── build/                     # Wails 生成的构建模板，Windows 资源与 NSIS
│   └── windows/               # 按 Wails 实际生成结构维护
├── internal/
│   ├── app/                   # 初始化、依赖注入、关闭顺序
│   ├── bridge/                # Wails bindings、DTO、事件、错误映射
│   ├── domain/                # Product/Case/Wiki/Creative/Job 实体与规则
│   ├── product/               # 产品、标签、图像、画像用例
│   ├── knowledge/             # 原文、版本、批量导入、索引生命周期
│   ├── retrieval/             # 分块、FTS、向量、RRF、检索/引用
│   ├── wiki/                  # 分析、归纳、证据、合并、失效
│   ├── agent/                 # 工具注册、执行循环、执行上限、上下文、校验
│   ├── creative/              # 创作/迭代/差异化/收藏/反馈/复盘
│   ├── tasks/                 # SQLite queue、worker、lease、retry
│   ├── model/                 # 角色接口、provider 能力与配置
│   │   └── openai/            # HTTP/stream/tool/embedding 适配
│   ├── store/                 # Repository 接口按需由使用者定义
│   │   └── sqlite/            # SQL、事务、repositories、迁移
│   │       └── migrations/    # 0001_*.sql…（嵌入到 Go）
│   └── platform/              # path、image、keyring、backup、lock、logs
├── frontend/
│   ├── package.json / package-lock.json
│   ├── vite.config.ts / tsconfig.json
│   ├── src/
│   │   ├── main.ts / App.vue
│   │   ├── layouts/           # ShellLayout、StudioLayout
│   │   ├── pages/
│   │   │   ├── studio/        # 对话、composer、常驻参考栏、创意卡片
│   │   │   ├── products/      # 列表/编辑/详情/画像
│   │   │   ├── knowledge/     # 案例与经验、导入、复盘
│   │   │   └── settings/      # 模型、任务、数据保护
│   │   ├── components/        # 共享 UI、状态、引用、模态
│   │   ├── stores/            # Pinia 会话 UI、产品选择、任务视图
│   │   ├── services/          # Wails bindings 包装、events
│   │   ├── types/             # UI DTO 与 generated 类型适配
│   │   ├── styles/            # 原型设计 token、布局、响应式
│   │   └── assets/
│   ├── wailsjs/               # Wails 自动生成，不手工改
│   └── tests/                 # UI unit / contract tests
├── tests/
│   ├── integration/           # 临时真实 SQLite、假 HTTP provider
│   ├── e2e/                   # 浏览器 UI 与 Windows 实机 smoke
│   ├── eval/                  # AI 评估工具、数据集与结果
│   └── fixtures/              # 合成/脱敏测试案例，不进入生产
├── scripts/                   # bootstrap.ps1, test.ps1, build.ps1 等由 P0 创建
├── .github/workflows/         # CI：Go、Vue、Windows 打包
└── docs/
    ├── IMPLEMENTATION.md
    ├── prototype/             # 不改动的原型
    ├── architecture/          # 本文件、数据契约、ADR
    └── engineering/           # 任务依赖、验收、进度、基线记录
```

以上是规划，不是已存在的代码；Wails 实际模板生成的 `wailsjs`、build 路径等优先以真实生成结果为准，调整需记录。禁止为树形整齐预建大量空包或空接口。先创建真实使用的目录，测试与源码就近放置；跨模块测试才放 tests。禁止创建 backend 微服务目录、frontend 独立 HTTP API 或 Docker 编排。应用仅有一个进程内业务服务；复盘、索引和 Wiki 共用持久任务模块。存储层和模型层是可替换适配器，不能反向依赖 UI。

## IPC 契约
使用 Wails 可导出的 Go method + 生成的 TypeScript 绑定，DTO 不暴露 SQL 类型、密钥或底层错误。命名为设计语义，P0 验证实际绑定机制后锁定：ProductList/Get/Save/Delete、CaseList/Get/Save/Delete、BatchPreview/BatchCommit、WikiList/Get/Rebuild、ChatStart/Cancel/Load/List、CreativeIterate/Compare/Save/Feedback、ReviewStart/Get、JobList/Retry/Cancel、ModelTest/Save、BackupExport/Restore。同步调用返回结果或结构化错误（code/message/retryable）；长任务返回 task_id 或 stream_id，事件包含 id/seq/type/payload，UI 订阅后请求状态快照、去重、按 ID 取消、结束退订；历史重载从 SQLite 读取而非依赖事件重放。模型输出安全转义 Markdown，禁止执行 HTML/JS。

## R2 接口补全
沿用上述模块，按使用场景增加方法。ModelList/ModelTest/ModelSave/ModelDelete/ModelAssign、SettingsGet/Save、JobPause/Resume、ProfileGet、PinValidate/Set、CreativeList/Versions/FeedbackList、ReviewPreview、WikiRollback、BackupValidate。ChatStart 接收创建轮次时的产品版本、创作要求、参考项和有效范围，拒绝静默切换产品。消息在 DTO 中区分中断、部分生成、已完成。事件不传密钥。模型密钥仅在配置提交时从安全输入框单向传入，不能从 Go 读回。外部工具不能直接执行写入方法。
