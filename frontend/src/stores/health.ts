import { defineStore } from "pinia"
import { api, errorMessage } from "../services/api"
import type { HealthInfo } from "../types"

interface HealthState {
  info: HealthInfo | null
  loading: boolean
  loaded: boolean
  error: string | null
}

export const useHealthStore = defineStore("health", {
  state: (): HealthState => ({ info: null, loading: false, loaded: false, error: null }),
  getters: {
    label(state): string {
      if (state.error) return "本地服务未连接"
      if (!state.info) return state.loading ? "正在检查本地服务" : "尚未检查本地服务"
      if (state.info.status === "ready") return "本地数据已就绪"
      if (state.info.status === "degraded") return "本地数据异常"
      if (state.info.status === "unavailable") return "本地服务不可用"
      return "本地服务状态未知"
    },
    tone(state): string {
      if (state.error) return "bad"
      if (!state.info) return "idle"
      if (state.info.status === "ready") return "ready"
      if (state.info.status === "degraded") return "warn"
      if (state.info.status === "unavailable") return "bad"
      return "idle"
    },
    serviceText(state): string {
      if (state.error) return "无法连接"
      if (!state.info) return state.loading ? "检查中" : "尚未检查"
      if (state.info.status === "ready") return "正常"
      if (state.info.status === "degraded") return "异常"
      if (state.info.status === "unavailable") return "不可用"
      return "未知"
    },
  },
  actions: {
    async load(): Promise<void> {
      if (this.loading) return
      this.loading = true
      this.error = null
      try {
        this.info = await api.getHealth()
        this.loaded = true
      } catch (error) {
        this.error = errorMessage(error, "无法读取本地服务状态。")
        this.info = null
      } finally {
        this.loading = false
      }
    },
  },
})
