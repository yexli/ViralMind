import { defineStore } from "pinia"
import { api, errorMessage } from "../services/api"

interface AssetsState {
  urls: Record<string, string>
  errors: Record<string, string>
  pending: Record<string, boolean>
}

export const useAssetsStore = defineStore("assets", {
  state: (): AssetsState => ({ urls: {}, errors: {}, pending: {} }),
  actions: {
    async ensure(assetId: string | null | undefined): Promise<void> {
      if (!assetId || this.urls[assetId] || this.pending[assetId]) return
      this.pending[assetId] = true
      try {
        this.urls[assetId] = await api.assetDataURL(assetId)
        delete this.errors[assetId]
      } catch (error) {
        this.errors[assetId] = errorMessage(error, "图片读取失败。")
      } finally {
        this.pending[assetId] = false
      }
    },
    seed(assetId: string, dataUrl: string): void {
      if (!assetId || !dataUrl) return
      this.urls[assetId] = dataUrl
      delete this.errors[assetId]
    },
  },
})
