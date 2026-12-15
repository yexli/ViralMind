import { defineStore } from "pinia"
import { api, errorMessage } from "../services/api"
import type { Product, ProductDeleteImpact, ProductInput } from "../types"

interface ProductsState {
  items: Product[]
  loaded: boolean
  loading: boolean
  error: string | null
  selectedId: string | null
}

export const useProductsStore = defineStore("products", {
  state: (): ProductsState => ({
    items: [],
    loaded: false,
    loading: false,
    error: null,
    selectedId: null,
  }),
  getters: {
    selectedProduct(state): Product | null {
      return state.items.find((product) => product.id === state.selectedId) ?? null
    },
    allTags(state): string[] {
      const names = new Set<string>()
      for (const product of state.items) for (const tag of product.tags) names.add(tag.name)
      return Array.from(names).sort((a, b) => a.localeCompare(b, "zh-Hans-CN"))
    },
  },
  actions: {
    async load(): Promise<void> {
      if (this.loading) return
      this.loading = true
      this.error = null
      try {
        const list = await api.productList()
        this.items = Array.isArray(list) ? list : []
        this.loaded = true
        if (this.selectedId && !this.items.some((product) => product.id === this.selectedId)) {
          this.selectedId = null
        }
      } catch (error) {
        this.error = errorMessage(error, "产品列表读取失败。")
      } finally {
        this.loading = false
      }
    },

    async ensureLoaded(): Promise<void> {
      if (this.loaded || this.loading) return
      await this.load()
    },

    selectProduct(id: string | null): void {
      this.selectedId = id
    },

    upsert(product: Product): void {
      const index = this.items.findIndex((item) => item.id === product.id)
      if (index >= 0) this.items.splice(index, 1, product)
      else this.items.unshift(product)
    },

    async save(input: ProductInput): Promise<Product> {
      const saved = await api.productSave(input)
      this.upsert(saved)
      return saved
    },

    async deleteImpact(id: string): Promise<ProductDeleteImpact> {
      return api.productDeleteImpact(id)
    },

    async remove(id: string): Promise<void> {
      await api.productDelete(id, true)
      this.items = this.items.filter((product) => product.id !== id)
      if (this.selectedId === id) this.selectedId = null
    },
  },
})
