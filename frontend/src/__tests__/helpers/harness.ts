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
  CreativeBrief,
  CreativeOutline,
  CreativeVersionView,
  EvidenceRef,
  Product,
  SessionDetail,
  SessionSummary,
  TurnReferenceView,
  TurnView,
  WailsAppBridge,
} from "../../types"

type Handler = (...args: any[]) => unknown
export type Bridge = Record<string, Handler>

const wrappers: VueWrapper[] = []
const DEFAULT_DATA_URL = "data:image/png;base64,iVBORw0KGgo="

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
    ...overrides,
  }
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
