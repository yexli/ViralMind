import type {
  APIResult,
  AppSettings,
  Asset,
  ChatRequest,
  ChatStartResult,
  CreativeListFilter,
  CreativeVersionView,
  HealthInfo,
  Product,
  ProductDeleteImpact,
  ProductInput,
  SessionDetail,
  SessionSummary,
  TurnView,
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

  // ---------- reserved for the next round (typed DTOs will follow) ----------
  async caseList(filter: unknown = {}): Promise<unknown> {
    return callResult<unknown>("CaseList", filter)
  },
  async caseGet(id: string): Promise<unknown> {
    return callResult<unknown>("CaseGet", id)
  },
  async caseGetRevision(id: string, revision: number): Promise<unknown> {
    return callResult<unknown>("CaseGetRevision", id, revision)
  },
  async caseSave(input: unknown): Promise<unknown> {
    return callResult<unknown>("CaseSave", input)
  },
  async caseDelete(id: string, confirmed: boolean): Promise<void> {
    await callResult<unknown>("CaseDelete", id, confirmed)
  },
  async caseRestore(id: string, revision: number): Promise<unknown> {
    return callResult<unknown>("CaseRestore", id, revision)
  },
  async batchPreview(request: unknown): Promise<unknown> {
    return callResult<unknown>("BatchPreview", request)
  },
  async batchCommit(request: unknown): Promise<unknown> {
    return callResult<unknown>("BatchCommit", request)
  },
  async batchStatus(batchId: string): Promise<unknown> {
    return callResult<unknown>("BatchStatus", batchId)
  },
  async batchRetry(batchId: string): Promise<unknown> {
    return callResult<unknown>("BatchRetry", batchId)
  },
  async search(request: unknown): Promise<unknown> {
    return callResult<unknown>("Search", request)
  },
  async searchRebuild(): Promise<unknown> {
    return callResult<unknown>("SearchRebuild")
  },
  async modelList(): Promise<unknown> {
    return callResult<unknown>("ModelList")
  },
  async modelTest(input: unknown): Promise<unknown> {
    return callResult<unknown>("ModelTest", input)
  },
  async modelSave(input: unknown): Promise<unknown> {
    return callResult<unknown>("ModelSave", input)
  },
  async modelVerify(id: string): Promise<unknown> {
    return callResult<unknown>("ModelVerify", id)
  },
  async modelDelete(id: string): Promise<void> {
    await callResult<unknown>("ModelDelete", id)
  },
  async modelAssign(role: string, profileId: string): Promise<unknown> {
    return callResult<unknown>("ModelAssign", role, profileId)
  },
  async modelAssignments(): Promise<unknown> {
    return callResult<unknown>("ModelAssignments")
  },
  async embeddingGenerations(): Promise<unknown> {
    return callResult<unknown>("EmbeddingGenerations")
  },
}
