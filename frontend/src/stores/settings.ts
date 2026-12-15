import { defineStore } from "pinia"
import { api, errorMessage } from "../services/api"
import type { AppSettings } from "../types"

export const FALLBACK_SETTINGS: AppSettings = {
  defaultMode: "smart",
  defaultScope: "smart",
  defaultStrength: "smart",
  defaultQuantity: 3,
  autoAnalyze: false,
  autoWiki: false,
  visionUploadEnabled: false,
}

interface SettingsState {
  values: AppSettings | null
  loaded: boolean
  loading: boolean
  error: string | null
  saving: boolean
}

export const useSettingsStore = defineStore("settings", {
  state: (): SettingsState => ({
    values: null,
    loaded: false,
    loading: false,
    error: null,
    saving: false,
  }),
  getters: {
    current(state): AppSettings {
      return state.values ?? FALLBACK_SETTINGS
    },
  },
  actions: {
    async load(force = false): Promise<void> {
      if (this.loading) return
      if (this.loaded && !force) return
      this.loading = true
      this.error = null
      try {
        this.values = await api.settingsGet()
        this.loaded = true
      } catch (error) {
        this.error = errorMessage(error, "无法读取创作默认项。")
      } finally {
        this.loading = false
      }
    },

    async save(next: AppSettings): Promise<AppSettings> {
      this.saving = true
      try {
        const saved = await api.settingsSave(next)
        this.values = saved
        this.loaded = true
        this.error = null
        return saved
      } finally {
        this.saving = false
      }
    },
  },
})
