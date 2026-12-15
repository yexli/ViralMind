# 数据设计与一致性契约
字段为设计约束，不是已执行 DDL。ID 使用 UUID/ULID（选定一个），时间 UTC ISO8601，前端本地化。所有 revision 单调递增，应用事务保护并发；FK、unique、check 由真实迁移实现。JSON 字段只存不参与关联的结构，重要关联通过关系表。SQLite 迁移编号、备份策略、最小可用 schema 逐阶段实施。

| 表 | 核心字段与约束 |
|---|---|
| products | id, name, description, image_asset_id, created_at, updated_at, deleted_at；有效产品必须有图片、名称、至少一个标签 |
| assets | id, hash unique, rel_path, mime, size, width, height；禁止任意绝对路径 |
| tags / product_tags | id, normalized_name unique；product_id/tag_id unique；产品标签随产品变化实时关联 |
| cases | id, product_id FK, current_revision, created_at, deleted_at；先有产品再有案例 |
| case_revisions | case_id, revision unique, title, raw_text, raw_sha256, source_url, note, created_at；原文不可覆盖，hash 重复同产品提示（不同商品允许用户确认） |
| case_revision_tags | case_id/revision/tag_id unique；标签来源 manual 或 analyzed，用户确认覆盖 AI 标签；原始案例标签单独保存 |
| chunks | id, case_id/revision 或 wiki_id/revision（互斥），ordinal, text, start_rune, end_rune, chunk_hash；引用可回读 |
| search_fts | FTS5，当前有效 chunk/title/tags 对应 rowid；维护与原文提交原子；全量重建可验证 |
| embedding_generations | id, provider/model, dimension, config_fingerprint, state；单一 active 代际 |
| embeddings | chunk_id/generation_id unique, vector BLOB, norm, created_at；维度检查、零/NaN拒绝 |
| case_analyses | case_id/revision/schema_version/model_fingerprint/template_version, structured_json, status；记录证据及未分类 |
| wiki_pages | id, normalized_topic, category, current_revision, state（ready/stale/archived） |
| wiki_revisions | wiki_id/revision unique, title, method, conditions, transfer, limitations, confidence_kind, created_at, model, template |
| wiki_sources | wiki_id/revision, case_id/revision, start/end_rune, excerpt_hash；来源证据必须能验证 |
| wiki_links | wiki_id/revision, target_wiki_id, relation；排除自链接 |
| sessions / messages | session id, title, product_id, created/updated；message id, session_id, turn_id, role, content, state, mode, scope_json, strength, created_at |
| session_pins | session_id, source_type, source_id, revision；跨产品允许显式拓宽范围 |
| creatives / creative_versions | creative id, product_id, session_id；version id, creative_id, parent_version_id, version_no, outline_json, user_instruction, model, status, saved_at, created_at；禁止覆盖旧版本 |
| evidence_refs | owner_kind/owner_id, evidence_type, source_id/revision, chunk_id, excerpt_hash, source_role（manual/auto）；通过业务校验多态 FK，历史/过期可辨 |
| creative_feedback | version_id, rating, outcome, views nullable >=0, orders nullable >=0, note, observed_at, updated_at；每版当前反馈与必要历史，和案例隔离 |
| reviews / review_items | review_id, scope, snapshot_at, total, state, report_json；case_id/revision、batch、state、error、checkpoint；实际统计由 items 聚合 |
| jobs | id, kind, idempotency_key unique, payload_json, state, attempts, lease_owner, lease_until, next_run, last_error, created_at, updated_at |
| job_items | job_id/item_key unique, state, checkpoint, error；用于批量和复盘断点 |
| model_profiles / settings | role, base_url, model, credential_ref, capabilities, config_fingerprint；非密钥设置，日志脱敏 |

原始知识的当前态与历史版本分离。正常编辑创建 revision；逻辑删除同步隐藏当前搜索结果，历史证据明确标记归档。用户彻底删除数据仅在显式二次确认及依赖处理后执行，源已消失则引用展示不可用而非伪造原文。版本更新、删除与相关索引失效、任务入队在同一事务内完成。任务结果采用 expected revision + generation CAS。标签来源可区分且产品标签不拷贝成案例标签。SQLite 单进程写入序列化，外部网络在事务外。数据库与文件存储不存在跨介质原子事务，使用临时写入/哈希命名+引用事务+启动清理与延迟 GC 恢复。

## 本地存储
```
%LOCALAPPDATA%/ViralMind/
  db/viralmind.sqlite (+ SQLite 自管 WAL/SHM)
  assets/products/<sha256>.<ext>
  logs/  # 轮转，不记录原文/API key
  backups/  # 一致快照 + 图片 + manifest，不含密钥
  tmp/  # 原子落盘和导入暂存
```
不将个人数据提交 Git；生产初始库为空，不附带模拟案例。测试只用临时目录。

## R2 数据契约增补（实施时与上表合并，以下为细化约束）
- products 增 revision，product_facts(product_id, fact_id, text, kind, state) 保存已确认或禁用条目。产品名、说明、标签、图、事实变化递增 revision。sessions.product_id 建立后固定。turns(id, session_id, product_revision, facts_snapshot, brief_json, effective_scope, strength_requested, strength_used, state, created_at)。messages.turn_id 与 creative_versions.turn_id 外键关联；创意与会话须同产品。版本号在 creative_id 内唯一，父版同属该创意。重试中断轮次时不重复写成功结果。
- turn_references(turn_id, source_kind, source_id, revision, pinned, supplied, unused_reason) 描述指定与实际输入，采用情况由 evidence_refs 按创意版本关联。evidence_refs 补 field, purpose, start_rune, end_rune，采用原文左闭右开区间，哈希与摘录一致。商品事实 ID 限定在本轮快照内。只存必要内容，彻底删除时处理关联快照。
- case_analyses 增 analysis_id；case_analysis_current 对 case_id/revision 只允许一个有效指针。analysis_axes 以 analysis_id 和 axis_code 去重，记录字典版本。review_items 固定 analysis_id、group_membership，reviews 固定分析配置和轴字典。复用结果需版本一致。重绑产品或标签变更后重新验证范围，依赖变动时刷新 FTS 和失效标记。发布时校验源修订、产品版本、任务领取令牌与索引代际。
- creative_compare_fts 以 version_id 关联已完成版本的四维查重文本，与知识全文表和普通检索隔离。历史版本彻底删除时同步清理。creative_feedback 增 observation_id、publish_state、published_at，按 version_id + observed_at 唯一；未发布不填发布时间，已发布允许无评价。编辑单次记录不覆盖其他观察时间。播放、订单均可为空，零独立保存。
- import_items(batch_id, ordinal, original_hash, state, created_case_id) 防止重试重复创建；同文异产品允许确认。jobs 增 paused、pause_reason 和 lease_token。错误暂停、主动暂停、恢复后待确认区分原因。恢复数据不携带可用凭据。
- model_profiles 每条独立连接 id, display_name, protocol, base_url, model, credential_ref, capabilities, dimension, config_fingerprint, verified_at。原表 role 拆到 model_assignments(role PK, profile_id FK)。同一配置可兼任多角色。settings 保存模式、范围、强度、数量、自动处理、视觉授权；不保存 API 密钥和跨会话临时创作条件。
