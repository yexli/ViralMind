import { defineStore } from "pinia"
import { api, errorMessage } from "../services/api"
import { subscribeStudioEvents } from "../services/studioEvents"
import type {
  ChatDeltaPayload,
  ChatRequest,
  ChatStartResult,
  ChatStatePayload,
  CreativeVersionView,
  Product,
  PinInput,
  SessionDetail,
  SessionPinView,
  SessionSummary,
  TurnState,
  TurnView,
} from "../types"
import { useProductsStore } from "./products"
import { useSettingsStore } from "./settings"
import { useWorkspaceStore } from "./workspace"

export const STUDIO_POLL_MS = 700

const TERMINAL_STATES: TurnState[] = ["succeeded", "failed", "cancelled", "interrupted"]

export function isTerminalTurnState(state: string): boolean {
  return (TERMINAL_STATES as string[]).includes(state)
}

export function isPendingTurnState(state: string): boolean {
  return state === "queued" || state === "streaming"
}

interface StudioState {
  sessions: SessionSummary[]
  sessionsLoaded: boolean
  sessionsLoading: boolean
  sessionsError: string | null

  currentSessionId: string | null
  session: SessionSummary | null
  turns: TurnView[]
  pins: SessionPinView[]
  pinsBusy: boolean
  sessionLoading: boolean
  sessionError: string | null

  activeTurnId: string | null
  sending: boolean
  cancelling: boolean
  retryingTurnId: string | null
  savingIds: string[]
  receivedLength: number
  stageMessage: string

  sessionProduct: Product | null
  sessionProductLoading: boolean

  _pollTimer: number | null
  _pollGeneration: number
  _loadGeneration: number
  _finishingTurnId: string | null
  _unbindEvents: (() => void) | null
}

function copyDetail(detail: SessionDetail): { session: SessionSummary; turns: TurnView[]; pins: SessionPinView[] } {
  return {
    session: detail.session,
    turns: Array.isArray(detail.turns) ? detail.turns : [],
    pins: Array.isArray(detail.pins) ? detail.pins : [],
  }
}

export const useStudioStore = defineStore("studio", {
  state: (): StudioState => ({
    sessions: [],
    sessionsLoaded: false,
    sessionsLoading: false,
    sessionsError: null,

    currentSessionId: null,
    session: null,
    turns: [],
    pins: [],
    pinsBusy: false,
    sessionLoading: false,
    sessionError: null,

    activeTurnId: null,
    sending: false,
    cancelling: false,
    retryingTurnId: null,
    savingIds: [],
    receivedLength: 0,
    stageMessage: "",

    sessionProduct: null,
    sessionProductLoading: false,

    _pollTimer: null,
    _pollGeneration: 0,
    _loadGeneration: 0,
    _finishingTurnId: null,
    _unbindEvents: null,
  }),

  actions: {
    // ---------- event stream ----------
    bindEvents(): void {
      if (this._unbindEvents) this._unbindEvents()
      this._unbindEvents = subscribeStudioEvents({
        onDelta: (payload: ChatDeltaPayload) => this.handleDelta(payload),
        onState: (payload: ChatStatePayload) => this.handleState(payload),
      })
    },

    unbindEvents(): void {
      const stop = this._unbindEvents
      this._unbindEvents = null
      if (stop) stop()
    },

    dispose(): void {
      this.unbindEvents()
      this.stopPolling()
    },

    handleDelta(payload: ChatDeltaPayload): void {
      if (!this.activeTurnId || payload.turnId !== this.activeTurnId) return
      if (payload.sessionId !== this.currentSessionId) return
      if (typeof payload.length === "number" && Number.isFinite(payload.length)) {
        this.receivedLength = Math.max(0, Math.floor(payload.length))
      } else if (typeof payload.delta === "string") {
        this.receivedLength += payload.delta.length
      }
      const turn = this.turns.find((item) => item.id === payload.turnId)
      if (turn && turn.state === "queued") turn.state = "streaming"
    },

    handleState(payload: ChatStatePayload): void {
      if (!this.activeTurnId || payload.turnId !== this.activeTurnId) return
      if (payload.sessionId !== this.currentSessionId) return
      if (payload.state === "streaming" || payload.state === "queued") {
        if (typeof payload.message === "string") this.stageMessage = payload.message
        const turn = this.turns.find((item) => item.id === payload.turnId)
        if (turn && isPendingTurnState(turn.state)) turn.state = payload.state as TurnState
        return
      }
      if (isTerminalTurnState(payload.state)) {
        void this.finalizeTurn(payload.turnId, payload.sessionId)
      }
    },

    // ---------- polling fallback ----------
    stopPolling(): void {
      this._pollGeneration += 1
      if (this._pollTimer !== null && typeof window !== "undefined") {
        window.clearTimeout(this._pollTimer)
      }
      this._pollTimer = null
    },

    startPolling(turnId: string, sessionId: string): void {
      this.stopPolling()
      const generation = this._pollGeneration
      const tick = async (): Promise<void> => {
        if (generation !== this._pollGeneration || this.activeTurnId !== turnId) return
        try {
          const turn = await api.studioTurn(turnId)
          if (generation !== this._pollGeneration || this.activeTurnId !== turnId) return
          this.mergeTurn(turn)
          if (isTerminalTurnState(turn.state)) {
            await this.finalizeTurn(turnId, sessionId)
            return
          }
        } catch {
          // A single lost poll must not end the wait; keep polling until a terminal state arrives.
        }
        if (generation === this._pollGeneration && this.activeTurnId === turnId) {
          this._pollTimer = window.setTimeout(() => {
            void tick()
          }, STUDIO_POLL_MS)
        }
      }
      this._pollTimer = window.setTimeout(() => {
        void tick()
      }, STUDIO_POLL_MS)
    },

    mergeTurn(turn: TurnView): void {
      const index = this.turns.findIndex((item) => item.id === turn.id)
      if (index >= 0) this.turns.splice(index, 1, turn)
      else this.turns.push(turn)
    },

    async finalizeTurn(turnId: string, sessionId: string): Promise<void> {
      if (this._finishingTurnId === turnId) return
      this._finishingTurnId = turnId
      this.stopPolling()
      try {
        const loaded = await this.reloadDetail(sessionId)
        if (!loaded) {
          try {
            const turn = await api.studioTurn(turnId)
            if (this.currentSessionId === sessionId) this.mergeTurn(turn)
          } catch {
            // Keep the last snapshot; the session error banner offers another retry path.
          }
        }
      } finally {
        if (this.activeTurnId === turnId && this.currentSessionId === sessionId) {
          this.activeTurnId = null
        }
        this._finishingTurnId = null
        this.receivedLength = 0
        this.stageMessage = ""
        void this.loadSessions()
      }
    },

    // ---------- session detail ----------
    async reloadDetail(sessionId: string): Promise<boolean> {
      try {
        const detail: SessionDetail = await api.studioSession(sessionId)
        if (this.currentSessionId !== sessionId) return false
        const next = copyDetail(detail)
        this.session = next.session
        this.turns = next.turns
        this.pins = next.pins
        this.sessionError = null
        return true
      } catch (error) {
        if (this.currentSessionId === sessionId) {
          this.sessionError = errorMessage(error, "无法读取会话。")
        }
        return false
      }
    },

    async loadSessionProduct(productId: string): Promise<void> {
      this.sessionProductLoading = true
      try {
        const product = await api.productGet(productId)
        if (this.session?.productId === productId) {
          this.sessionProduct = product
          useProductsStore().upsert(product)
        }
      } catch {
        // The product list remains a truthful fallback for the reference rail.
      } finally {
        this.sessionProductLoading = false
      }
    },

    async openSession(id: string): Promise<void> {
      const products = useProductsStore()
      const workspace = useWorkspaceStore()
      const settings = useSettingsStore()

      const previousProductId = this.session?.productId ?? products.selectedId
      if (previousProductId) workspace.saveDraft(previousProductId)

      this.stopPolling()
      this.activeTurnId = null
      this._finishingTurnId = null
      this.receivedLength = 0
      this.stageMessage = ""
      this.cancelling = false
      this.retryingTurnId = null
      this.currentSessionId = id
      this.session = null
      this.turns = []
      this.pins = []
      this.sessionProduct = null
      this.sessionProductLoading = false
      this.sessionError = null
      this.sessionLoading = true
      const generation = ++this._loadGeneration

      try {
        const detail: SessionDetail = await api.studioSession(id)
        if (generation !== this._loadGeneration || this.currentSessionId !== id) return
        const next = copyDetail(detail)
        this.session = next.session
        this.turns = next.turns
        this.pins = next.pins
        products.selectProduct(next.session.productId)
        workspace.applySessionEcho(next.turns, settings.current)
        void this.loadSessionProduct(next.session.productId)

        const pending = [...next.turns].reverse().find((turn) => isPendingTurnState(turn.state))
        if (pending) {
          this.activeTurnId = pending.id
          this.startPolling(pending.id, id)
        }
        void this.loadSessions()
      } catch (error) {
        if (generation === this._loadGeneration) {
          this.sessionError = errorMessage(error, "无法读取会话。")
        }
      } finally {
        if (generation === this._loadGeneration) this.sessionLoading = false
      }
    },

    async loadSessions(): Promise<void> {
      if (this.sessionsLoading) return
      this.sessionsLoading = true
      this.sessionsError = null
      try {
        const list = await api.studioSessions()
        this.sessions = Array.isArray(list) ? list : []
        this.sessionsLoaded = true
      } catch (error) {
        this.sessionsError = errorMessage(error, "无法读取创作历史。")
      } finally {
        this.sessionsLoading = false
      }
    },

    async ensureSessions(): Promise<void> {
      if (this.sessionsLoaded || this.sessionsLoading) return
      await this.loadSessions()
    },

    leaveSession(): void {
      this.stopPolling()
      this._loadGeneration += 1
      this.currentSessionId = null
      this.session = null
      this.turns = []
      this.pins = []
      this.sessionLoading = false
      this.sessionError = null
      this.activeTurnId = null
      this._finishingTurnId = null
      this.receivedLength = 0
      this.stageMessage = ""
      this.cancelling = false
      this.retryingTurnId = null
      this.sessionProduct = null
      this.sessionProductLoading = false
    },

    /** Start a fresh creative context for the current product. */
    startNewCreative(): void {
      const workspace = useWorkspaceStore()
      const settings = useSettingsStore()
      const products = useProductsStore()
      this.leaveSession()
      workspace.clearDraft(products.selectedId)
      workspace.loadDraft(null)
      workspace.applyDefaults(settings.current)
      this.sessionError = null
    },

    // ---------- chat actions ----------
    async startChat(req: ChatRequest): Promise<ChatStartResult> {
      if (this.sending) throw new Error("正在发送，请稍候。")
      this.sending = true
      try {
        const result = await api.studioChatStart(req)
        this.stopPolling()
        this._finishingTurnId = null
        this.receivedLength = 0
        this.stageMessage = ""
        this.cancelling = false
        const sessionChanged = this.currentSessionId !== result.sessionId
        this.currentSessionId = result.sessionId
        this.activeTurnId = null
        this.sessionError = null
        if (sessionChanged) {
          this.session = null
          this.turns = []
          this.pins = []
          this.sessionProduct = null
        }
        await this.reloadDetail(result.sessionId)
        const turn = this.turns.find((item) => item.id === result.turnId)
        if (!turn || !isTerminalTurnState(turn.state)) {
          this.activeTurnId = result.turnId
          this.startPolling(result.turnId, result.sessionId)
        }
        void this.loadSessions()
        return result
      } finally {
        this.sending = false
      }
    },

    async cancelActive(): Promise<void> {
      const turnId = this.activeTurnId
      if (!turnId || this.cancelling) return
      this.cancelling = true
      try {
        await api.studioChatCancel(turnId)
      } finally {
        this.cancelling = false
      }
    },

    async retryTurn(turnId: string): Promise<ChatStartResult> {
      if (this.retryingTurnId) throw new Error("正在重试，请稍候。")
      this.retryingTurnId = turnId
      try {
        const result = await api.studioChatRetry(turnId)
        this.stopPolling()
        this._finishingTurnId = null
        this.receivedLength = 0
        this.stageMessage = ""
        this.cancelling = false
        this.activeTurnId = null
        this.currentSessionId = result.sessionId
        this.sessionError = null
        await this.reloadDetail(result.sessionId)
        const turn = this.turns.find((item) => item.id === result.turnId)
        if (!turn || !isTerminalTurnState(turn.state)) {
          this.activeTurnId = result.turnId
          this.startPolling(result.turnId, result.sessionId)
        }
        void this.loadSessions()
        return result
      } finally {
        this.retryingTurnId = null
      }
    },

    async setPins(pins: PinInput[]): Promise<SessionPinView[]> {
      const sessionId = this.currentSessionId
      if (!sessionId) throw new Error("尚未打开会话，不能指定参考。")
      if (this.pinsBusy) throw new Error("正在保存指定参考，请稍候。")
      this.pinsBusy = true
      try {
        const next = await api.studioSetPins(
          sessionId,
          pins.map((pin) => ({ sourceKind: pin.sourceKind, sourceId: pin.sourceId })),
        )
        if (this.currentSessionId === sessionId) this.pins = next
        return next
      } finally {
        this.pinsBusy = false
      }
    },

    async iterateCreative(versionId: string, direction: string, instruction: string): Promise<ChatStartResult> {
      if (this.sending || this.activeTurnId) throw new Error("当前会话正在生成，请先等待完成。")
      this.sending = true
      try {
        const result = await api.studioCreativeIterate(versionId, direction, instruction)
        this.stopPolling()
        this._finishingTurnId = null
        this.receivedLength = 0
        this.stageMessage = ""
        this.cancelling = false
        this.activeTurnId = null
        this.currentSessionId = result.sessionId
        this.sessionError = null
        await this.reloadDetail(result.sessionId)
        const turn = this.turns.find((item) => item.id === result.turnId)
        if (!turn || !isTerminalTurnState(turn.state)) {
          this.activeTurnId = result.turnId
          this.startPolling(result.turnId, result.sessionId)
        }
        void this.loadSessions()
        return result
      } finally {
        this.sending = false
      }
    },

    replaceVersion(updated: CreativeVersionView): void {
      for (const turn of this.turns) {
        const index = turn.creatives.findIndex((creative) => creative.id === updated.id)
        if (index >= 0) turn.creatives.splice(index, 1, updated)
      }
    },

    async setSaved(versionId: string, saved: boolean): Promise<CreativeVersionView> {
      if (this.savingIds.includes(versionId)) {
        throw new Error("正在保存收藏状态，请稍候。")
      }
      this.savingIds.push(versionId)
      try {
        const updated = await api.studioCreativeSetSaved(versionId, saved)
        this.replaceVersion(updated)
        return updated
      } finally {
        this.savingIds = this.savingIds.filter((id) => id !== versionId)
      }
    },
  },
})
