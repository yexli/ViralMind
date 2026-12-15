import { defineStore } from "pinia"
import type {
  AppSettings,
  ChatRequest,
  CreativeBrief,
  StudioMode,
  StudioScope,
  StudioStrength,
  TurnView,
} from "../types"
import { briefSummary as summarizeBrief, cloneBrief, emptyBrief } from "../utils/labels"

export interface WorkspaceDraft {
  prompt: string
  brief: CreativeBrief
}

interface WorkspaceState {
  prompt: string
  brief: CreativeBrief
  mode: StudioMode
  scope: StudioScope
  strength: StudioStrength
  count: number
  defaultsApplied: boolean
  drafts: Record<string, WorkspaceDraft>
}

export const useWorkspaceStore = defineStore("workspace", {
  state: (): WorkspaceState => ({
    prompt: "",
    brief: emptyBrief(),
    mode: "smart",
    scope: "smart",
    strength: "smart",
    count: 3,
    defaultsApplied: false,
    drafts: {},
  }),
  getters: {
    briefSummary(state): string {
      return summarizeBrief(state.brief)
    },
  },
  actions: {
    applyBrief(next: CreativeBrief): void {
      this.brief = cloneBrief(next)
    },

    clearBrief(): void {
      this.brief = emptyBrief()
    },

    applyDefaults(settings: AppSettings): void {
      this.mode = settings.defaultMode
      this.scope = settings.defaultScope
      this.strength = settings.defaultStrength
      this.count = settings.defaultQuantity
      this.defaultsApplied = true
    },

    /** Restore the controls from a loaded session's latest turn. */
    applySessionEcho(turns: TurnView[], settings: AppSettings): void {
      const list = Array.isArray(turns) ? turns : []
      const latest = list.length > 0 ? list[list.length - 1] : null
      this.prompt = ""
      if (!latest) {
        this.brief = emptyBrief()
        this.applyDefaults(settings)
        return
      }
      this.mode = (latest.mode as StudioMode) || settings.defaultMode
      this.scope = (latest.scope as StudioScope) || settings.defaultScope
      this.strength = (latest.strengthRequested as StudioStrength) || settings.defaultStrength
      let count = 0
      for (let index = list.length - 1; index >= 0; index -= 1) {
        const creatives = Array.isArray(list[index].creatives) ? list[index].creatives : []
        if (creatives.length > 0) {
          count = creatives.length
          break
        }
      }
      this.count = count >= 1 && count <= 3 ? count : settings.defaultQuantity
      this.brief = cloneBrief(latest.brief)
      this.defaultsApplied = true
    },

    saveDraft(productId: string | null | undefined): void {
      if (!productId) return
      this.drafts[productId] = { prompt: this.prompt, brief: cloneBrief(this.brief) }
    },

    loadDraft(productId: string | null | undefined): void {
      const draft = productId ? this.drafts[productId] : undefined
      this.prompt = draft?.prompt ?? ""
      this.brief = cloneBrief(draft?.brief)
    },

    clearDraft(productId: string | null | undefined): void {
      if (!productId) return
      delete this.drafts[productId]
    },

    buildChatRequest(sessionId: string, productId: string): ChatRequest {
      return {
        sessionId: sessionId || "",
        productId: productId || "",
        message: this.prompt.trim(),
        mode: this.mode,
        scope: this.scope,
        strength: this.strength,
        count: this.count,
        brief: cloneBrief(this.brief),
      }
    },
  },
})
