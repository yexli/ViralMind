# 真实 DeepSeek Flash 连接与全链路实测（2026-12-16）

## 范围与凭据处理

- 用户授权使用其提供的 DeepSeek 测试密钥进行真实模型调用；模型 `deepseek-flash`，OpenAI 兼容根地址 `https://api.deepseek.com/v1`。
- 测试密钥仅放在仓库外临时文件、由 opt-in go test 读取并用 DPAPI 写入临时测试数据目录；未写入源码、数据库迁移、文档、日志或 git；证据日志已扫描不含密钥字面值。测试结束删除临时密钥文件。
- 测试使用 `-tags live_test`，不进入普通 `go test ./...` / CI，不会自动产生外部调用。普通测试仍全部为假 provider。

## 结果

| 项目 | 实测结果 | 证据 |
|---|---|---|
| 连接能力探测 | chat / streaming / tools：passed；vision 因未授权上传而 skipped；embedding：HTTP 404（服务未提供）→ skipped；OK=true | P2-P5-live-deepseek-workflow.txt 头部 PROBE 行 |
| 真实 401 | 无效密钥返回 `UNAUTHORIZED`、HTTP 401，不继续浪费探测 | P2.2-live-deepseek-cancel-401.txt |
| 真实流式单轮创意 | `TestLiveDeepSeekFlashChatTurn` PASS；流式 succeeded，1 条创意，15 秒分段；模型=deepseek-flash | P2-P5-live-deepseek-chat.txt |
| 真实取消 | 启动后立即取消：state=cancelled、creatives=0、CANCELLED | P2.2-live-deepseek-cancel-401.txt（尾部） |
| 全链路 | `TestLiveDeepSeekFlashWorkflow` PASS（78.17s）：3 条原文 → 3 条有效分析 → 8 个 ready Wiki（含 multi_case_observation 合并、单案例），manual pin + 自动证据，真正生成 v1，迭代 v2，本地 4 候选查重，feedback views=0/transactions=NULL，Review 完整 3/3 100%，产品计数 case=3 experience=8 creative=1 | P2-P5-live-deepseek-workflow.txt |

## 真实测试发现并修复的问题（有回归测试）

1. **Wiki 提示词预算不足导致 JSON 截断**：deepseek-flash 在 Wiki 归纳时出现 `finish=length`，返回 content 0 或截断 JSON（重试 5 次失败）。把 Wiki 归纳 `max_tokens` 提高为 8192，并在提示中要求 operations≤5、文字字段精简。修复后全链路一次生成 8 个 ready Wiki 页面，部分合并为多案例观察；后续真实运行全部成功。此截断是测试中真实观察，不是凭猜测放宽校验。
2. **SQLite 单连接死锁**：真实全链路在 pin 后生成阶段卡死。根因是 `searchWikiHits` / `wikiScopeAllowed` 在打开 rows 游标时再次查询同一单连接 SQLite。改为先收集并关闭 rows 再做范围子查询；新增 `TestWikiEvidenceSearchDoesNotDeadlockWithScopeLookup` 回归测试。修复后同条真实链路 78 秒完成。

## 未因此宣称通过的部分

- A27/A27a 正式评测（≥30 案例、≥20 任务、三组盲评、Recall@10、人工 4/5 分等）仍未执行；本次是连接与真实链路实测 + 合成场景，不能代替盲评。
- DeepSeek 不提供 embedding（404），所以向量代际/混合检索仍只有假 provider 契约测试；没有把 embedding 分配给 deepseek-flash。
- vision 上传未授权（默认关闭），未发送图片；rerank 未测。
- 真实模型输出可能随运行变化；未将任何生成内容写入生产默认库或提交。

## 复现方式（需要用户授权密钥）

```powershell
$env:VIRALMIND_LIVE_KEY_FILE='<仓库外的仅当前用户可读密钥文件>'
go test -tags live_test ./internal/model -run TestLiveDeepSeekFlashProbe -v -timeout 5m
go test -tags live_test ./internal/app -run TestLiveDeepSeekFlashChatTurn -v -timeout 8m
go test -tags live_test ./internal/app -run TestLiveDeepSeekFlashWorkflow -v -timeout 10m
go test -tags live_test ./internal/app -run TestLiveDeepSeekFlashCancelAndUnauthorized -v -timeout 6m
```
