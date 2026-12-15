import type {
  AnalysisCategory,
  APIResult,
  AppSettings,
  Asset,
  BackupFile,
  BackupManifest,
  BackupPending,
  BackupResult,
  BatchCommitRequest,
  BatchCommitResult,
  BatchPreview,
  BatchPreviewRequest,
  CaseAnalysisView,
  CaseAnalyzeStartResult,
  CaseDetail,
  CaseFilter,
  CaseListItem,
  CaseSaveInput,
  ChatRequest,
  ChatStartResult,
  CompareReport,
  CreativeFeedback,
  CreativeFeedbackInput,
  CreativeListFilter,
  CreativeProfile,
  CreativeVersionView,
  EmbeddingGeneration,
  EmbeddingSwitchResult,
  ExperienceCategory,
  HealthInfo,
  IterationDirection,
  ModelAssignments,
  ModelProfile,
  ModelProfileInput,
  ModelTestReport,
  Product,
  ProductDeleteImpact,
  PinInput,
  ProductInput,
  ReviewPreview,
  ReviewRunDetail,
  ReviewRunSummary,
  ReviewScopeRequest,
  SearchRequest,
  SearchResponse,
  SessionDetail,
  SessionPinView,
  SessionSummary,
  TaskView,
  TurnView,
  WikiDetail,
  WikiFilter,
  WikiListItem,
  WikiMergeResult,
  WikiRepairResult,
} from "../types"

export class ApiError extends Error {
  readonly code: string
  readonly retryable: boolean

  constructor(message: string, code = "UNKNOWN", retryable = false) {
    super(message)
    this.name = "ApiError"
    this.code = code
    this.retryable = retryable
  }
}

function asArray<T>(value: unknown, label: string): T[] {
  if (value === null || value === undefined) return []
  if (!Array.isArray(value)) throw new ApiError(label + "返回格式异常。", "INVALID_RESPONSE", true)
  return value as T[]
}

/** Turns any thrown value into the message that should be shown to the user. */
export function errorMessage(error: unknown, fallback = "操作未完成，请稍后重试。"): string {
  if (error instanceof Error && error.message.trim()) return error.message
  if (typeof error === "string" && error.trim()) return error
  if (error && typeof error === "object") {
    const message = (error as { message?: unknown }).message
    if (typeof message === "string" && message.trim()) return message
  }
  return fallback
}

/** Unwraps the APIResult envelope returned by Go and surfaces the real error message. */
export function unwrapResult<T>(raw: unknown): T {
  if (raw === null || typeof raw !== "object" || typeof (raw as { ok?: unknown }).ok !== "boolean") {
    throw new ApiError("本地服务返回了无法识别的响应。", "INVALID_RESPONSE", true)
  }
  const result = raw as APIResult<T>
  if (!result.ok) {
    const payload = result.error
    const message =
      payload && typeof payload.message === "string" && payload.message.trim()
        ? payload.message
        : "操作未完成，请稍后重试。"
    throw new ApiError(message, payload?.code || "UNKNOWN", Boolean(payload?.retryable))
  }
  return result.data as T
}

function getBridge(): Record<string, (...args: any[]) => unknown> | null {
  if (typeof window === "undefined") return null
  const app = window.go?.main?.App
  return (app as Record<string, (...args: any[]) => unknown> | undefined) || null
}

async function callBridge(method: string, ...args: unknown[]): Promise<unknown> {
  const bridge = getBridge()
  if (!bridge) {
    throw new ApiError("无法连接本地服务，请在 ViralMind 桌面客户端中打开。", "BRIDGE_UNAVAILABLE", false)
  }
  const fn = bridge[method]
  if (typeof fn !== "function") {
    throw new ApiError("本地服务还没有提供此功能。", "BRIDGE_METHOD_UNAVAILABLE", false)
  }
  try {
    return await fn(...args)
  } catch (error) {
    throw new ApiError(errorMessage(error, "本地服务调用失败，请稍后重试。"), "BRIDGE_CALL_FAILED", true)
  }
}

async function callResult<T>(method: string, ...args: unknown[]): Promise<T> {
  return unwrapResult<T>(await callBridge(method, ...args))
}

function normalizeHealth(raw: unknown): HealthInfo {
  if (raw === null || typeof raw !== "object") {
    throw new ApiError("本地服务状态返回格式异常。", "INVALID_RESPONSE", true)
  }
  const data = raw as Record<string, unknown>
  return {
    status: typeof data.status === "string" ? data.status : "unknown",
    version: typeof data.version === "string" ? data.version : "",
    schemaVersion: typeof data.schemaVersion === "number" ? data.schemaVersion : 0,
    dataDir: typeof data.dataDir === "string" ? data.dataDir : "",
    error: typeof data.error === "string" ? data.error : undefined,
  }
}

export const api = {
  async getHealth(): Promise<HealthInfo> {
    return normalizeHealth(await callBridge("GetHealth"))
  },

  async productList(): Promise<Product[]> {
    const data = await callResult<unknown>("ProductList")
    if (!Array.isArray(data)) {
      throw new ApiError("产品列表返回格式异常。", "INVALID_RESPONSE", true)
    }
    return data as Product[]
  },

  async productGet(id: string): Promise<Product> {
    return callResult<Product>("ProductGet", id)
  },

  async productSave(input: ProductInput): Promise<Product> {
    return callResult<Product>("ProductSave", input)
  },

  async productDeleteImpact(id: string): Promise<ProductDeleteImpact> {
    return callResult<ProductDeleteImpact>("ProductDeleteImpact", id)
  },

  async productDelete(id: string, confirmed: boolean): Promise<void> {
    await callResult<unknown>("ProductDelete", id, confirmed)
  },

  async assetImportImage(dataURL: string): Promise<Asset> {
    return callResult<Asset>("AssetImportImage", dataURL)
  },

  async assetDataURL(assetId: string): Promise<string> {
    const data = await callResult<unknown>("AssetDataURL", assetId)
    if (typeof data !== "string" || data.length === 0) {
      throw new ApiError("图片数据返回格式异常。", "INVALID_RESPONSE", true)
    }
    return data
  },

  // ---------- settings ----------
  async settingsGet(): Promise<AppSettings> {
    return callResult<AppSettings>("SettingsGet")
  },

  async settingsSave(input: AppSettings): Promise<AppSettings> {
    return callResult<AppSettings>("SettingsSave", input)
  },

  // ---------- studio / creative sessions ----------
  async studioSessions(): Promise<SessionSummary[]> {
    const data = await callResult<unknown>("StudioSessions")
    if (!Array.isArray(data)) {
      throw new ApiError("会话列表返回格式异常。", "INVALID_RESPONSE", true)
    }
    return data as SessionSummary[]
  },

  async studioStartSession(productId: string): Promise<SessionDetail> {
    return callResult<SessionDetail>("StudioStartSession", productId)
  },

  async studioSession(id: string): Promise<SessionDetail> {
    return callResult<SessionDetail>("StudioSession", id)
  },

  async studioRenameSession(id: string, title: string): Promise<void> {
    await callResult<unknown>("StudioRenameSession", id, title)
  },

  async studioChatStart(req: ChatRequest): Promise<ChatStartResult> {
    return callResult<ChatStartResult>("StudioChatStart", req)
  },

  async studioChatCancel(turnId: string): Promise<void> {
    await callResult<unknown>("StudioChatCancel", turnId)
  },

  async studioChatRetry(turnId: string): Promise<ChatStartResult> {
    return callResult<ChatStartResult>("StudioChatRetry", turnId)
  },

  async studioTurn(turnId: string): Promise<TurnView> {
    return callResult<TurnView>("StudioTurn", turnId)
  },

  async studioCreativeVersions(filter: CreativeListFilter = {}): Promise<CreativeVersionView[]> {
    const data = await callResult<unknown>("StudioCreativeVersions", filter)
    if (!Array.isArray(data)) {
      throw new ApiError("创意版本列表返回格式异常。", "INVALID_RESPONSE", true)
    }
    return data as CreativeVersionView[]
  },

  async studioCreativeVersion(id: string): Promise<CreativeVersionView> {
    return callResult<CreativeVersionView>("StudioCreativeVersion", id)
  },

  async studioCreativeSetSaved(id: string, saved: boolean): Promise<CreativeVersionView> {
    return callResult<CreativeVersionView>("StudioCreativeSetSaved", id, saved)
  },

  // ---------- cases, batch import, analysis ----------
  async caseList(filter: CaseFilter): Promise<CaseListItem[]> {
    const data = await callResult<unknown>("CaseList", filter)
    if (!Array.isArray(data)) throw new ApiError("案例列表返回格式异常。", "INVALID_RESPONSE", true)
    return data as CaseListItem[]
  },

  async caseGet(id: string): Promise<CaseDetail> {
    return callResult<CaseDetail>("CaseGet", id)
  },

  async caseGetRevision(id: string, revision: number): Promise<CaseDetail> {
    return callResult<CaseDetail>("CaseGetRevision", id, revision)
  },

  async caseSave(input: CaseSaveInput): Promise<CaseDetail> {
    return callResult<CaseDetail>("CaseSave", input)
  },

  async caseDelete(id: string, confirmed: boolean): Promise<void> {
    await callResult<unknown>("CaseDelete", id, confirmed)
  },

  async caseRestore(id: string, revision: number): Promise<CaseDetail> {
    return callResult<CaseDetail>("CaseRestore", id, revision)
  },

  async batchPreview(request: BatchPreviewRequest): Promise<BatchPreview> {
    return callResult<BatchPreview>("BatchPreview", request)
  },

  async batchCommit(request: BatchCommitRequest): Promise<BatchCommitResult> {
    return callResult<BatchCommitResult>("BatchCommit", request)
  },

  async batchStatus(batchId: string): Promise<BatchCommitResult> {
    return callResult<BatchCommitResult>("BatchStatus", batchId)
  },

  async batchRetry(batchId: string): Promise<BatchCommitResult> {
    return callResult<BatchCommitResult>("BatchRetry", batchId)
  },

  async caseAnalysisGet(caseId: string): Promise<CaseAnalysisView> {
    return callResult<CaseAnalysisView>("CaseAnalysisGet", caseId)
  },

  async caseAnalyzeStart(caseId: string, force: boolean): Promise<CaseAnalyzeStartResult> {
    return callResult<CaseAnalyzeStartResult>("CaseAnalyzeStart", caseId, force)
  },

  async analysisCategories(): Promise<AnalysisCategory[]> {
    const data = await callResult<unknown>("AnalysisCategories")
    if (!Array.isArray(data)) throw new ApiError("分析类目返回格式异常。", "INVALID_RESPONSE", true)
    return data as AnalysisCategory[]
  },

  // ---------- wiki (creative experience) ----------
  async wikiList(filter: WikiFilter): Promise<WikiListItem[]> {
    const data = await callResult<unknown>("WikiList", filter)
    if (!Array.isArray(data)) throw new ApiError("创作经验列表返回格式异常。", "INVALID_RESPONSE", true)
    return data as WikiListItem[]
  },

  async wikiGet(id: string, revision = 0): Promise<WikiDetail> {
    return callResult<WikiDetail>("WikiGet", id, revision)
  },

  async wikiRollback(id: string, revision: number): Promise<WikiDetail> {
    return callResult<WikiDetail>("WikiRollback", id, revision)
  },

  async wikiRepairStale(): Promise<WikiRepairResult> {
    return callResult<WikiRepairResult>("WikiRepairStale")
  },

  async wikiMergeNow(force: boolean): Promise<WikiMergeResult> {
    return callResult<WikiMergeResult>("WikiMergeNow", force)
  },

  async wikiCategories(): Promise<ExperienceCategory[]> {
    const data = await callResult<unknown>("WikiCategories")
    if (!Array.isArray(data)) throw new ApiError("经验类目返回格式异常。", "INVALID_RESPONSE", true)
    return data as ExperienceCategory[]
  },

  // ---------- search + profile ----------
  async search(request: SearchRequest): Promise<SearchResponse> {
    return callResult<SearchResponse>("Search", request)
  },

  async searchRebuild(): Promise<unknown> {
    return callResult<unknown>("SearchRebuild")
  },

  async profileGet(productId: string): Promise<CreativeProfile> {
    return callResult<CreativeProfile>("ProfileGet", productId)
  },

  // ---------- model connections ----------
  async modelList(): Promise<ModelProfile[]> {
    const data = await callResult<unknown>("ModelList")
    if (!Array.isArray(data)) throw new ApiError("模型连接列表返回格式异常。", "INVALID_RESPONSE", true)
    return data as ModelProfile[]
  },

  async modelTest(input: ModelProfileInput): Promise<ModelTestReport> {
    return callResult<ModelTestReport>("ModelTest", input)
  },

  async modelSave(input: ModelProfileInput): Promise<ModelProfile> {
    return callResult<ModelProfile>("ModelSave", input)
  },

  async modelVerify(id: string): Promise<ModelTestReport> {
    return callResult<ModelTestReport>("ModelVerify", id)
  },

  async modelDelete(id: string): Promise<void> {
    await callResult<unknown>("ModelDelete", id)
  },

  async modelAssign(role: string, profileId: string): Promise<EmbeddingSwitchResult | null> {
    const data = await callResult<unknown>("ModelAssign", role, profileId)
    if (data !== null && typeof data === "object") return data as EmbeddingSwitchResult
    return null
  },

  async modelAssignments(): Promise<ModelAssignments> {
    return callResult<ModelAssignments>("ModelAssignments")
  },

  async embeddingGenerations(): Promise<EmbeddingGeneration[]> {
    const data = await callResult<unknown>("EmbeddingGenerations")
    return asArray<EmbeddingGeneration>(data, "向量索引代际")
  },

  // ---------- P4.3: pins, iteration, comparison, feedback ----------
  async studioSetPins(sessionId: string, pins: PinInput[]): Promise<SessionPinView[]> {
    const data = await callResult<unknown>("StudioSetPins", sessionId, pins)
    return asArray<SessionPinView>(data, "指定参考")
  },

  async studioIterationDirections(): Promise<IterationDirection[]> {
    const data = await callResult<unknown>("StudioIterationDirections")
    return asArray<IterationDirection>(data, "迭代方向")
  },

  async studioCreativeIterate(versionId: string, direction: string, instruction: string): Promise<ChatStartResult> {
    return callResult<ChatStartResult>("StudioCreativeIterate", versionId, direction, instruction)
  },

  async studioCreativeCompare(versionId: string): Promise<CompareReport> {
    return callResult<CompareReport>("StudioCreativeCompare", versionId)
  },

  async studioCreativeFeedbackAdd(input: CreativeFeedbackInput): Promise<CreativeFeedback> {
    return callResult<CreativeFeedback>("StudioCreativeFeedbackAdd", input)
  },

  async studioCreativeFeedbackList(versionId: string): Promise<CreativeFeedback[]> {
    const data = await callResult<unknown>("StudioCreativeFeedbackList", versionId)
    return asArray<CreativeFeedback>(data, "效果反馈")
  },

  async studioCreativeFeedbackDelete(id: string): Promise<void> {
    await callResult<unknown>("StudioCreativeFeedbackDelete", id)
  },

  // ---------- P5: deep review ----------
  async reviewPreview(scope: ReviewScopeRequest): Promise<ReviewPreview> {
    return callResult<ReviewPreview>("ReviewPreview", scope)
  },

  async reviewStart(scope: ReviewScopeRequest): Promise<ReviewRunDetail> {
    return callResult<ReviewRunDetail>("ReviewStart", scope)
  },

  async reviewList(limit = 50): Promise<ReviewRunSummary[]> {
    const data = await callResult<unknown>("ReviewList", limit)
    return asArray<ReviewRunSummary>(data, "复盘列表")
  },

  async reviewGet(id: string): Promise<ReviewRunDetail> {
    return callResult<ReviewRunDetail>("ReviewGet", id)
  },

  async reviewPause(id: string): Promise<void> {
    await callResult<unknown>("ReviewPause", id)
  },

  async reviewResume(id: string): Promise<void> {
    await callResult<unknown>("ReviewResume", id)
  },

  async reviewCancel(id: string): Promise<void> {
    await callResult<unknown>("ReviewCancel", id)
  },

  async reviewRetryFailed(id: string): Promise<ReviewRunDetail> {
    return callResult<ReviewRunDetail>("ReviewRetryFailed", id)
  },

  // ---------- P6.2: knowledge tasks ----------
  async taskList(limit = 100): Promise<TaskView[]> {
    const data = await callResult<unknown>("TaskList", limit)
    return asArray<TaskView>(data, "知识任务")
  },

  async taskPause(id: string): Promise<void> {
    await callResult<unknown>("TaskPause", id)
  },

  async taskResume(id: string): Promise<void> {
    await callResult<unknown>("TaskResume", id)
  },

  async taskCancel(id: string): Promise<void> {
    await callResult<unknown>("TaskCancel", id)
  },

  async taskRetry(id: string): Promise<void> {
    await callResult<unknown>("TaskRetry", id)
  },

  // ---------- P6.2: validated backups ----------
  async backupCreate(destination = ""): Promise<BackupResult> {
    return callResult<BackupResult>("BackupCreate", destination)
  },

  async backupList(): Promise<BackupFile[]> {
    const data = await callResult<unknown>("BackupList")
    return asArray<BackupFile>(data, "备份列表")
  },

  async backupInspect(path: string): Promise<BackupManifest> {
    return callResult<BackupManifest>("BackupInspect", path)
  },

  async backupPrepareRestore(path: string): Promise<BackupManifest> {
    return callResult<BackupManifest>("BackupPrepareRestore", path)
  },

  async backupPending(): Promise<BackupPending> {
    return callResult<BackupPending>("BackupPending")
  },
}
