import { afterEach } from "vitest"
import { flushPromises, mount, type VueWrapper } from "@vue/test-utils"
import { createPinia, setActivePinia } from "pinia"
import { createMemoryHistory, type Router } from "vue-router"
import { nextTick } from "vue"
import App from "../../App.vue"
import { createAppRouter } from "../../router"
import type {
  AppSettings,
  Asset,
  CapabilitySet,
  CaseAnalysisView,
  CaseDetail,
  CaseListItem,
  CreativeBrief,
  CreativeOutline,
  CreativeProfile,
  CreativeVersionView,
  EmbeddingGeneration,
  EvidenceRef,
  ModelAssignments,
  ModelProfile,
  ModelTestReport,
  Product,
  SessionDetail,
  SessionSummary,
  TurnReferenceView,
  TurnView,
  WailsAppBridge,
  WikiDetail,
  WikiListItem,
} from "../../types"

type Handler = (...args: any[]) => unknown
export type Bridge = Record<string, Handler>

const wrappers: VueWrapper[] = []
const DEFAULT_DATA_URL = "data:image/png;base64,iVBORw0KGgo="

export const TEST_ANALYSIS_CATEGORIES = [
  { code: "pain_contrast", label: "痛点与反差" },
  { code: "immersive_quality", label: "沉浸与质感" },
  { code: "real_life", label: "真实生活" },
  { code: "story_twist", label: "故事与反转" },
  { code: "challenge_experiment", label: "挑战与实验" },
  { code: "humor_persona", label: "幽默与拟人" },
]

export const TEST_ITERATION_DIRECTIONS = [
  { code: "sharpen_hook", label: "强化开场钩子", instruction: "只强化开场钩子的停留力，保持其余结构、时长和事实引用不变。" },
  { code: "tighten_pace", label: "加快节奏", instruction: "只精简铺垫、加快节奏，保留原有核心创意、时长上限和事实引用。" },
  { code: "boost_product", label: "增强产品关联", instruction: "只增强产品与使用场景的关联，保持原有故事线与事实依据。" },
  { code: "new_perspective", label: "换一个视角", instruction: "只改变叙事视角，保留原有目标、时长、产品事实和必要限制。" },
  { code: "increase_difference", label: "提高差异化", instruction: "只替换最相似的结构或表现手法以拉开差异，保留其余要求与已确认事实。" },
  { code: "tighten_ending", label: "精炼收尾", instruction: "只调整收尾的记忆点与产品落点，保留开场、中段、时长和事实依据。" },
  { code: "custom", label: "自定义调整", instruction: "" },
]

export const TEST_WIKI_CATEGORIES = [
  { code: "hook", label: "开场钩子" },
  { code: "structure", label: "视频结构" },
  { code: "visual", label: "视觉表现" },
  { code: "product_expression", label: "产品表达" },
  { code: "marketing", label: "营销方式" },
  { code: "transfer", label: "创意迁移" },
]

// jsdom does not implement scrolling; the router scroll reset calls it after navigation.
window.scrollTo = (() => undefined) as typeof window.scrollTo

export function ok<T>(data: T): { ok: true; data: T } {
  return { ok: true, data }
}

export function fail(message: string, code = "INVALID_INPUT", retryable = false) {
  return { ok: false, error: { code, message, retryable } }
}

export function installBridge(overrides: Bridge = {}): Bridge {
  const bridge: Bridge = {
    GetHealth: () => ({ status: "ready", version: "1.3.1", schemaVersion: 1, dataDir: "C:/Users/Test/AppData/Local/ViralMind" }),
    ProductList: () => ok([]),
    ProductGet: () => fail("产品不存在或已删除。", "NOT_FOUND"),
    ProductSave: () => fail("测试未提供 ProductSave 响应。"),
    ProductDeleteImpact: () => fail("测试未提供 ProductDeleteImpact 响应。"),
    ProductDelete: () => ok(null),
    AssetImportImage: () => fail("测试未提供 AssetImportImage 响应。"),
    AssetDataURL: () => ok(DEFAULT_DATA_URL),
    SettingsGet: () => ok(makeSettings()),
    SettingsSave: (input: AppSettings) => ok(input),
    StudioSessions: () => ok([]),
    StudioStartSession: () => fail("测试未提供 StudioStartSession 响应。"),
    StudioSession: () => fail("会话不存在。", "NOT_FOUND"),
    StudioRenameSession: () => ok(null),
    StudioChatStart: () => fail("测试未提供 StudioChatStart 响应。"),
    StudioChatCancel: () => ok(null),
    StudioChatRetry: () => fail("测试未提供 StudioChatRetry 响应。"),
    StudioTurn: () => fail("测试未提供 StudioTurn 响应。"),
    StudioCreativeVersions: () => ok([]),
    StudioCreativeVersion: () => fail("创意版本不存在。", "NOT_FOUND"),
    StudioCreativeSetSaved: () => fail("测试未提供 StudioCreativeSetSaved 响应。"),
    CaseList: () => ok([]),
    CaseGet: () => fail("案例不存在。", "NOT_FOUND"),
    CaseGetRevision: () => fail("案例版本不存在。", "NOT_FOUND"),
    CaseSave: () => fail("测试未提供 CaseSave 响应。"),
    CaseDelete: () => ok(null),
    CaseRestore: () => fail("测试未提供 CaseRestore 响应。"),
    BatchPreview: () => fail("测试未提供 BatchPreview 响应。"),
    BatchCommit: () => fail("测试未提供 BatchCommit 响应。"),
    BatchStatus: () => fail("测试未提供 BatchStatus 响应。"),
    BatchRetry: () => fail("测试未提供 BatchRetry 响应。"),
    CaseAnalysisGet: () => fail("暂无有效分析。", "NOT_FOUND"),
    CaseAnalyzeStart: () => fail("测试未提供 CaseAnalyzeStart 响应。"),
    AnalysisCategories: () => ok(TEST_ANALYSIS_CATEGORIES),
    WikiList: () => ok([]),
    WikiGet: () => fail("创作经验不存在。", "NOT_FOUND"),
    WikiRollback: () => fail("测试未提供 WikiRollback 响应。"),
    WikiRepairStale: () => ok({ repaired: 0, archived: 0 }),
    WikiMergeNow: () => ok({ jobId: "merge-job-1" }),
    WikiCategories: () => ok(TEST_WIKI_CATEGORIES),
    Search: () => ok({ query: "", terms: [], mode: "keyword", usedShortWords: false, vectorUsed: false, reranked: false, degraded: false, hits: [], total: 0 }),
    SearchRebuild: () => ok(0),
    ProfileGet: (productId: string) => ok(makeCreativeProfile({ productId, productName: "" })),
    StudioSetPins: () => ok([]),
    StudioIterationDirections: () => ok(TEST_ITERATION_DIRECTIONS),
    StudioCreativeIterate: () => fail("测试未提供 StudioCreativeIterate 响应。"),
    StudioCreativeCompare: () => fail("测试未提供 StudioCreativeCompare 响应。"),
    StudioCreativeFeedbackAdd: () => fail("测试未提供 StudioCreativeFeedbackAdd 响应。"),
    StudioCreativeFeedbackList: () => ok([]),
    StudioCreativeFeedbackDelete: () => ok(null),
    ReviewPreview: () => ok({ total: 0, samples: [], scope: {} }),
    ReviewStart: () => fail("测试未提供 ReviewStart 响应。"),
    ReviewList: () => ok([]),
    ReviewGet: () => fail("复盘不存在。", "NOT_FOUND"),
    ReviewPause: () => ok(null),
    ReviewResume: () => ok(null),
    ReviewCancel: () => ok(null),
    ReviewRetryFailed: () => fail("测试未提供 ReviewRetryFailed 响应。"),
    TaskList: () => ok([]),
    TaskPause: () => ok(null),
    TaskResume: () => ok(null),
    TaskCancel: () => ok(null),
    TaskRetry: () => ok(null),
    BackupCreate: () => fail("测试未提供 BackupCreate 响应。"),
    BackupList: () => ok([]),
    BackupInspect: () => fail("测试未提供 BackupInspect 响应。"),
    BackupPrepareRestore: () => fail("测试未提供 BackupPrepareRestore 响应。"),
    BackupPending: () => ok({ pending: false }),
    ModelList: () => ok([]),
    ModelTest: () => fail("测试未提供 ModelTest 响应。"),
    ModelSave: () => fail("测试未提供 ModelSave 响应。"),
    ModelVerify: () => fail("测试未提供 ModelVerify 响应。"),
    ModelDelete: () => ok(null),
    ModelAssign: () => ok(null),
    ModelAssignments: () => ok({ chat: "", embedding: "", vision: "", rerank: "" }),
    EmbeddingGenerations: () => ok([]),
    ...overrides,
  }
  window.go = { main: { App: bridge as unknown as WailsAppBridge } }
  return bridge
}

export function clearBridge(): void {
  delete window.go
}

// ---------- Wails runtime event test double ----------

export interface RuntimeBus {
  emit(eventName: string, payload?: unknown): void
  listenerCount(eventName: string): number
}

let runtimeBus: RuntimeBus | null = null

export function installRuntimeBus(): RuntimeBus {
  const listeners = new Map<string, Set<(...data: any[]) => void>>()
  window.runtime = {
    EventsOnMultiple(eventName, callback, maxCallbacks) {
      const set = listeners.get(eventName) ?? new Set<(...data: any[]) => void>()
      listeners.set(eventName, set)
      if (maxCallbacks > 0) {
        let calls = 0
        const wrapped = (...data: any[]) => {
          calls += 1
          callback(...data)
          if (calls >= maxCallbacks) set.delete(wrapped)
        }
        set.add(wrapped)
        return () => set.delete(wrapped)
      }
      set.add(callback)
      return () => set.delete(callback)
    },
    EventsOn(eventName, callback) {
      return window.runtime!.EventsOnMultiple!(eventName, callback, -1)
    },
    EventsOff(eventName, ...additionalEventNames) {
      for (const name of [eventName, ...additionalEventNames]) listeners.delete(name)
    },
  }
  runtimeBus = {
    emit(eventName, payload) {
      for (const callback of [...(listeners.get(eventName) ?? [])]) callback(payload)
    },
    listenerCount(eventName) {
      return listeners.get(eventName)?.size ?? 0
    },
  }
  return runtimeBus
}

export function getRuntimeBus(): RuntimeBus {
  if (!runtimeBus) throw new Error("先调用 installRuntimeBus()")
  return runtimeBus
}

export function clearRuntime(): void {
  delete window.runtime
  runtimeBus = null
}

// ---------- factories ----------

export function makeAsset(overrides: Partial<Asset> = {}): Asset {
  return {
    id: "asset-1",
    hash: "hash-1",
    mime: "image/png",
    size: 2048,
    width: 800,
    height: 800,
    createdAt: "2026-05-01T00:00:00Z",
    ...overrides,
  }
}

export function makeProduct(overrides: Partial<Product> = {}): Product {
  return {
    id: "product-1",
    name: "测试产品",
    description: "用于测试的产品说明",
    imageAssetId: "asset-1",
    revision: 1,
    tags: [{ id: "tag-1", name: "户外" }],
    facts: [
      { id: "fact-1", kind: "confirmed", text: "可折叠，方便收纳" },
      { id: "fact-2", kind: "forbidden", text: "永久续航" },
    ],
    createdAt: "2026-05-01T00:00:00Z",
    updatedAt: "2026-05-02T00:00:00Z",
    caseCount: 0,
    experienceCount: 0,
    creativeCount: 0,
    image: makeAsset(),
    ...overrides,
  }
}

export function makeSettings(overrides: Partial<AppSettings> = {}): AppSettings {
  return {
    defaultMode: "smart",
    defaultScope: "smart",
    defaultStrength: "smart",
    defaultQuantity: 3,
    autoAnalyze: false,
    autoWiki: false,
    visionUploadEnabled: false,
    ...overrides,
  }
}

export function makeBrief(overrides: Partial<CreativeBrief> = {}): CreativeBrief {
  return {
    durationSec: 15,
    audience: "通勤人群",
    restrictions: ["不露脸"],
    notes: "只用手机拍摄",
    ...overrides,
  }
}

export function makeEvidence(overrides: Partial<EvidenceRef> = {}): EvidenceRef {
  return {
    id: "ev-1",
    evidenceType: "case",
    sourceId: "case-1",
    revision: 2,
    chunkId: "chunk-1",
    excerptHash: "hash-evidence",
    sourceRole: "manual",
    field: "hook",
    purpose: "开场借鉴",
    startRune: 0,
    endRune: 42,
    quote: "先让结果出现，再揭晓产品。",
    sourceTitle: "结果先行的开场案例",
    sourceUrl: "https://example.invalid/case",
    ...overrides,
  }
}

export function makeOutline(overrides: Partial<CreativeOutline> = {}): CreativeOutline {
  return {
    title: "先让结果出现",
    type: "悬念开场",
    hook: "先让杯子稳稳落在桌面，再让手入镜。",
    development: "镜头沿杯身推近，展示单手开盖。",
    ending: "手离开画面，杯子停在桌边。",
    visualNotes: "近景、自然光，一镜到底。",
    productFit: "对应已确认卖点：杯盖可单手开启。",
    tags: ["悬念开场", "近景"],
    evidenceIds: ["ev-1"],
    innovationNotes: "用结果先行替代产品直给。",
    uncertainty: "未验证桌面是否平整。",
    segments: [
      { startSec: 0, endSec: 3, label: "开场", content: "杯子已经停在桌面。" },
      { startSec: 3, endSec: 11, label: "展开", content: "手入镜，演示单手开盖。" },
      { startSec: 11, endSec: 15, label: "收尾", content: "杯盖合上，手离开画面。" },
    ],
    claimRefs: ["fact-1"],
    ...overrides,
  }
}

export function makeCreative(overrides: Partial<CreativeVersionView> = {}): CreativeVersionView {
  return {
    id: "creative-1",
    creativeId: "family-1",
    parentVersionId: "",
    versionNo: 1,
    turnId: "turn-1",
    productId: "product-1",
    sessionId: "session-1",
    outline: makeOutline(),
    userInstruction: "给测试产品写 3 条 15 秒创意",
    model: "test-model",
    status: "succeeded",
    saved: false,
    savedAt: "",
    createdAt: "2026-05-01T10:00:00Z",
    evidence: [makeEvidence()],
    ...overrides,
  }
}

export function makeReference(overrides: Partial<TurnReferenceView> = {}): TurnReferenceView {
  return {
    id: "ref-1",
    turnId: "turn-1",
    sourceKind: "case",
    sourceId: "case-1",
    revision: 2,
    title: "结果先行的开场案例",
    pinned: false,
    supplied: true,
    used: true,
    sourceRole: "auto",
    unusedReason: "",
    quote: "先让结果出现，再揭晓产品。",
    chunkId: "chunk-1",
    startRune: 0,
    endRune: 42,
    ...overrides,
  }
}

export function makeTurn(overrides: Partial<TurnView> = {}): TurnView {
  return {
    id: "turn-1",
    sessionId: "session-1",
    userText: "给测试产品写 3 条 15 秒创意",
    reply: "围绕桌面动作给出一个可拍的创意。",
    state: "succeeded",
    mode: "smart",
    scope: "smart",
    strengthRequested: "recombine",
    strengthUsed: "recombine",
    error: "",
    errorCode: "",
    retryable: false,
    model: "test-model",
    factsSnapshot: [
      { id: "fact-1", kind: "confirmed", text: "可折叠，方便收纳" },
      { id: "fact-2", kind: "forbidden", text: "永久续航" },
    ],
    brief: makeBrief(),
    creatives: [makeCreative()],
    references: [],
    createdAt: "2026-05-01T10:00:00Z",
    updatedAt: "2026-05-01T10:00:05Z",
    ...overrides,
  }
}

export function makeSession(overrides: Partial<SessionSummary> = {}): SessionSummary {
  return {
    id: "session-1",
    title: "桌面折叠创意",
    productId: "product-1",
    productName: "测试产品",
    turnCount: 1,
    lastPreview: "围绕桌面动作给出一个可拍的创意。",
    createdAt: "2026-05-01T09:00:00Z",
    updatedAt: "2026-05-01T10:00:05Z",
    ...overrides,
  }
}

export function makeDetail(overrides: Partial<SessionDetail> = {}): SessionDetail {
  return {
    session: makeSession(),
    turns: [makeTurn()],
    pins: [],
    ...overrides,
  }
}


export function makeCaseDetail(overrides: Partial<CaseDetail> = {}): CaseDetail {
  const rawText = overrides.rawText ?? "先让杯子稳稳落在桌面，再让手入镜。镜头沿杯身推近，展示单手开盖。"
  return {
    id: "case-1",
    title: "桌面折叠挑战",
    productId: "product-1",
    productName: "测试产品",
    productTags: [{ id: "pt-1", name: "户外" }],
    tags: [
      { id: "ct-1", name: "折叠", source: "manual" },
      { id: "ct-2", name: "开箱", source: "analyzed" },
    ],
    rawText,
    rawPreview: rawText.slice(0, 160),
    rawSha256: "case-sha-1",
    sourceUrl: "https://example.com/videos/1",
    note: "来自收藏夹",
    revision: 2,
    revisionCount: 2,
    analysisStatus: "analyzed",
    chunkState: "indexed",
    revisions: [
      { caseId: "case-1", revision: 1, title: "旧版桌面挑战", rawSha256: "old-sha", sourceUrl: "", note: "旧备注", createdAt: "2026-05-01T08:00:00Z" },
      { caseId: "case-1", revision: 2, title: "桌面折叠挑战", rawSha256: "case-sha-1", sourceUrl: "https://example.com/videos/1", note: "来自收藏夹", createdAt: "2026-05-02T08:00:00Z" },
    ],
    createdAt: "2026-05-01T08:00:00Z",
    updatedAt: "2026-05-02T08:00:00Z",
    ...overrides,
  }
}

export function makeCaseListItem(overrides: Partial<CaseListItem> = {}): CaseListItem {
  const detail = makeCaseDetail()
  return {
    id: detail.id,
    title: detail.title,
    productId: detail.productId,
    productName: detail.productName,
    productTags: detail.productTags,
    tags: detail.tags,
    rawPreview: detail.rawPreview,
    rawSha256: detail.rawSha256,
    sourceUrl: detail.sourceUrl,
    note: detail.note,
    revision: detail.revision,
    revisionCount: detail.revisionCount,
    analysisStatus: detail.analysisStatus,
    chunkState: detail.chunkState,
    createdAt: detail.createdAt,
    updatedAt: detail.updatedAt,
    ...overrides,
  }
}

export function makeAnalysisView(overrides: Partial<CaseAnalysisView> = {}): CaseAnalysisView {
  return {
    analysisId: "analysis-1",
    caseId: "case-1",
    revision: 2,
    schemaVersion: "1.0",
    templateVersion: "analysis-v1",
    modelFingerprint: "fp-analysis-1",
    structured: {
      summary: "用结果先行的方式展示折叠的便携性。",
      hook: "先让杯子稳稳落在桌面，再让手入镜。",
      structure: "结果先行 → 动作演示 → 定格收尾",
      shots: ["桌面近景", "手掌开盖", "杯身折叠"],
      marketing: "用可拍动作替代功效陈述",
      productExpression: "突出可折叠与单手开盖",
      creativeTags: ["结果先行", "一镜到底"],
      categories: ["pain_contrast", "story_twist"],
      evidence: [{ field: "hook", quote: "先让结果出现，再揭晓产品。" }],
      limitations: "未验证桌面平整度。",
    },
    createdAt: "2026-05-03T08:00:00Z",
    ...overrides,
  }
}

export function makeWikiDetail(overrides: Partial<WikiDetail> = {}): WikiDetail {
  return {
    id: "wiki-1",
    title: "结果先行的开场",
    category: "hook",
    categoryLabel: "开场钩子",
    state: "ready",
    currentRevision: 2,
    method: "先用可见结果制造疑问，再让产品入镜回应。",
    conditions: "适用于有明确使用结果的实物产品。",
    transfer: "保留悬念结构，替换动作与场景。",
    limitations: "不适用于需要先交代参数的复杂产品。",
    confidenceKind: "multi_case_observation",
    model: "test-model",
    templateVersion: "wiki-v1",
    sources: [
      { ordinal: 0, caseId: "case-1", caseTitle: "桌面折叠挑战", caseRevision: 2, startRune: 0, endRune: 12, excerptHash: "h1", quote: "先让结果出现，再揭晓产品。" },
    ],
    links: [],
    revisions: [
      { wikiId: "wiki-1", revision: 1, title: "旧版经验", method: "旧方法", conditions: "旧条件", transfer: "旧迁移", limitations: "旧局限", confidenceKind: "single_case", model: "m", templateVersion: "wiki-v1", createdAt: "2026-05-01T08:00:00Z" },
      { wikiId: "wiki-1", revision: 2, title: "结果先行的开场", method: "先用可见结果制造疑问，再让产品入镜回应。", conditions: "适用于有明确使用结果的实物产品。", transfer: "保留悬念结构，替换动作与场景。", limitations: "不适用于需要先交代参数的复杂产品。", confidenceKind: "multi_case_observation", model: "test-model", templateVersion: "wiki-v1", createdAt: "2026-05-02T08:00:00Z" },
    ],
    createdAt: "2026-05-01T08:00:00Z",
    updatedAt: "2026-05-02T08:00:00Z",
    ...overrides,
  }
}

export function makeWikiListItem(overrides: Partial<WikiListItem> = {}): WikiListItem {
  const detail = makeWikiDetail()
  return {
    id: detail.id,
    title: detail.title,
    category: detail.category,
    categoryLabel: detail.categoryLabel,
    state: detail.state,
    currentRevision: detail.currentRevision,
    method: detail.method,
    preview: "先用可见结果制造疑问，再让产品入镜回应。",
    sourceCount: detail.sources.length,
    confidenceKind: detail.confidenceKind,
    createdAt: detail.createdAt,
    updatedAt: detail.updatedAt,
    ...overrides,
  }
}

export function makeCreativeProfile(overrides: Partial<CreativeProfile> = {}): CreativeProfile {
  const axes = TEST_ANALYSIS_CATEGORIES.map((category) => ({
    code: category.code,
    label: category.label,
    count: 0,
    share: 0,
    isGap: true,
  }))
  return {
    productId: "product-1",
    productName: "测试产品",
    dictionaryVersion: "v1",
    totalCases: 0,
    analyzedCases: 0,
    pendingCases: 0,
    failedCases: 0,
    unclassifiedCases: 0,
    otherCases: 0,
    coveragePercent: 0,
    scaleMax: 0,
    axes,
    gaps: axes,
    computedAt: "2026-05-05T08:00:00Z",
    ...overrides,
  }
}

export function makeCapabilities(overrides: Partial<CapabilitySet> = {}): CapabilitySet {
  return {
    chat: false,
    streaming: false,
    tools: false,
    vision: false,
    embedding: false,
    rerank: false,
    ...overrides,
  }
}

export function makeModelProfile(overrides: Partial<ModelProfile> = {}): ModelProfile {
  return {
    id: "model-1",
    displayName: "日常创作",
    protocol: "openai",
    baseUrl: "https://api.example.com/v1",
    model: "chat-model",
    credentialMask: "••••••••••••",
    hasCredential: true,
    capabilities: makeCapabilities({ chat: true, streaming: true, tools: true }),
    dimension: 0,
    configFingerprint: "fp-model-1",
    verifiedAt: "2026-05-04T08:00:00Z",
    assignedRoles: [],
    createdAt: "2026-05-04T07:00:00Z",
    updatedAt: "2026-05-04T08:00:00Z",
    ...overrides,
  }
}

export function makeTestReport(overrides: Partial<ModelTestReport> = {}): ModelTestReport {
  return {
    ok: true,
    fingerprint: "fp-model-1",
    protocol: "openai",
    baseUrl: "https://api.example.com/v1",
    model: "chat-model",
    capabilities: makeCapabilities({ chat: true, streaming: true }),
    dimension: 0,
    checks: [
      { key: "chat", label: "对话", status: "passed", detail: "合成内容返回正常。", latencyMs: 120 },
      { key: "streaming", label: "流式", status: "passed", detail: "已收到流式片段。", latencyMs: 80 },
      { key: "tools", label: "工具调用", status: "skipped", detail: "该协议不支持工具探测。", latencyMs: 0 },
      { key: "vision", label: "视觉", status: "skipped", detail: "未启用图片理解授权。", latencyMs: 0 },
    ],
    testedAt: "2026-05-04T08:00:00Z",
    ...overrides,
  }
}

export function makeEmbeddingGeneration(overrides: Partial<EmbeddingGeneration> = {}): EmbeddingGeneration {
  return {
    id: "gen-1",
    profileId: "model-1",
    provider: "openai",
    model: "embed-model",
    dimension: 1024,
    configFingerprint: "fp-embed-1",
    state: "active",
    error: "",
    createdAt: "2026-05-04T08:00:00Z",
    updatedAt: "2026-05-04T08:30:00Z",
    ...overrides,
  }
}

export function makeAssignments(overrides: Partial<ModelAssignments> = {}): ModelAssignments {
  return { chat: "", embedding: "", vision: "", rerank: "", ...overrides }
}

// ---------- DOM + mount helpers ----------

export async function settle(rounds = 2): Promise<void> {
  for (let i = 0; i < rounds; i += 1) {
    await flushPromises()
    await nextTick()
  }
}

export async function mountApp(path = "/"): Promise<{ wrapper: VueWrapper; router: Router }> {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createAppRouter(createMemoryHistory())
  await router.push(path)
  await router.isReady()
  const wrapper = mount(App, { global: { plugins: [pinia, router] }, attachTo: document.body })
  wrappers.push(wrapper)
  await settle(2)
  return { wrapper, router }
}

export function findByAriaLabel(label: string, root: ParentNode = document): HTMLElement {
  const match = Array.from(root.querySelectorAll<HTMLElement>("[aria-label]")).find(
    (el) => el.getAttribute("aria-label") === label,
  )
  if (!match) throw new Error("找不到 aria-label 为「" + label + "」的元素")
  return match
}

export function queryByAriaLabel(label: string, root: ParentNode = document): HTMLElement | null {
  return Array.from(root.querySelectorAll<HTMLElement>("[aria-label]")).find(
    (el) => el.getAttribute("aria-label") === label,
  ) ?? null
}

export async function clickAria(label: string, root: ParentNode = document): Promise<HTMLElement> {
  const el = findByAriaLabel(label, root)
  el.click()
  await settle()
  return el
}

export function setField(
  el: HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement,
  value: string,
): void {
  el.value = value
  el.dispatchEvent(new Event("input", { bubbles: true }))
  el.dispatchEvent(new Event("change", { bubbles: true }))
}

export function byId<T extends HTMLElement>(id: string): T {
  const el = document.getElementById(id)
  if (!el) throw new Error("找不到元素 #" + id)
  return el as T
}

export function bodyText(): string {
  return document.body.textContent || ""
}

export function queryDialog(): HTMLElement | null {
  return document.body.querySelector('[role="dialog"]')
}

afterEach(() => {
  while (wrappers.length) {
    try {
      wrappers.pop()?.unmount()
    } catch {
      // ignore cleanup failures
    }
  }
  clearBridge()
  clearRuntime()
  document.body.innerHTML = ""
})
