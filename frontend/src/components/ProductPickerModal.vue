<script setup lang="ts">
import { onMounted } from "vue"
import { useRouter } from "vue-router"
import { Check, Plus } from "@lucide/vue"
import AppModal from "./AppModal.vue"
import ProductImage from "./ProductImage.vue"
import { useProductsStore } from "../stores/products"
import { useStudioStore } from "../stores/studio"
import type { Product } from "../types"

const emit = defineEmits<{
  (e: "close"): void
  (e: "select", product: Product): void
  (e: "clear"): void
}>()
const router = useRouter()
const products = useProductsStore()
const studio = useStudioStore()

onMounted(() => {
  if (!products.loaded && !products.loading) void products.load()
})

function choose(product: Product): void {
  emit("select", product)
}

function clearSelection(): void {
  emit("clear")
}

function goCreate(): void {
  emit("close")
  void router.push({ path: "/products", query: { new: "1" } })
}

function tagPreview(product: Product): string {
  return product.tags.length ? product.tags.map((tag) => tag.name).join(" / ") : "还没有标签"
}
</script>

<template>
  <AppModal title="选择产品" @close="emit('close')">
    <div class="stack">
      <p class="sub">一个创意会话绑定一个产品。切换后会保留草稿并开启新的会话上下文。</p>

      <div v-if="products.error" class="notice amber" role="alert">
        {{ products.error }}
        <button type="button" class="link" aria-label="重试加载产品" @click="products.load()">重试</button>
      </div>

      <div v-if="products.loading && !products.loaded" class="state-inline" role="status">
        正在读取产品…
      </div>

      <div v-else-if="products.items.length === 0" class="empty-state empty-state-compact">
        <h3>还没有产品</h3>
        <p>先建立产品档案，再为这个会话选择产品。</p>
      </div>

      <div v-else class="picker-list">
        <button
          v-for="item in products.items"
          :key="item.id"
          type="button"
          class="pick-row"
          :class="{ chosen: products.selectedId === item.id }"
          :aria-label="'选择产品 ' + item.name"
          :aria-pressed="products.selectedId === item.id"
          @click="choose(item)"
        >
          <ProductImage :asset-id="item.imageAssetId || item.image?.id" :name="item.name" variant="picker" />
          <span class="grow pick-row-text">
            <b class="ellipsis">{{ item.name }}</b>
            <small class="ellipsis">{{ item.caseCount }} 条案例 · {{ tagPreview(item) }}</small>
          </span>
          <Check v-if="products.selectedId === item.id" :size="18" class="pick-check" aria-hidden="true" />
        </button>
      </div>
    </div>

    <template #footer>
      <button
        v-if="products.selectedId && !studio.currentSessionId"
        type="button"
        class="link picker-clear"
        aria-label="清除当前产品选择"
        @click="clearSelection"
      >
        清除当前选择
      </button>
      <span class="grow"></span>
      <button type="button" class="btn" aria-label="取消选择产品" @click="emit('close')">取消</button>
      <button type="button" class="btn primary" aria-label="新增产品" @click="goCreate">
        <Plus :size="16" aria-hidden="true" />新增产品
      </button>
    </template>
  </AppModal>
</template>
