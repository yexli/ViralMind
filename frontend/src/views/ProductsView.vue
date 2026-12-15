<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue"
import { useRoute, useRouter } from "vue-router"
import { CircleExclamationPoint, Package, Plus, Search } from "@lucide/vue"
import PageHead from "../components/PageHead.vue"
import ProductCard from "../components/ProductCard.vue"
import ProductFormModal from "../components/ProductFormModal.vue"
import EmptyState from "../components/EmptyState.vue"
import { useProductsStore } from "../stores/products"
import { useUiStore } from "../stores/ui"
import type { Product } from "../types"

const products = useProductsStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const query = ref("")
const activeTag = ref("")
const formOpen = ref(false)
const editingProduct = ref<Product | null>(null)

const totalCases = computed(() => products.items.reduce((sum, product) => sum + product.caseCount, 0))
const subtitle = computed(() => {
  if (products.loaded) {
    return products.items.length + " 个产品 · " + totalCases.value + " 条原始案例"
  }
  if (products.loading) return "正在读取产品…"
  if (products.error) return "产品数量暂时不可用"
  return "正在准备产品库…"
})

const filtered = computed(() => {
  const keyword = query.value.trim().toLowerCase()
  return products.items.filter((product) => {
    if (activeTag.value && !product.tags.some((tag) => tag.name === activeTag.value)) return false
    if (!keyword) return true
    const haystack = [product.name, product.description, ...product.tags.map((tag) => tag.name)]
    return haystack.some((value) => value.toLowerCase().includes(keyword))
  })
})

const filtering = computed(() => query.value.trim() !== "" || activeTag.value !== "")

watch(
  () => products.items,
  () => {
    if (activeTag.value && !products.allTags.includes(activeTag.value)) activeTag.value = ""
  },
)

function maybeOpenCreateFromQuery(): void {
  if (route.query.new !== "1") return
  openCreate()
  const nextQuery = { ...route.query }
  delete nextQuery.new
  void router.replace({ path: "/products", query: nextQuery })
}

onMounted(() => {
  void products.load()
  maybeOpenCreateFromQuery()
})

watch(
  () => route.query.new,
  () => maybeOpenCreateFromQuery(),
)

function openCreate(): void {
  editingProduct.value = null
  formOpen.value = true
}

function closeForm(): void {
  formOpen.value = false
  editingProduct.value = null
}

function onSaved(saved: Product): void {
  const wasEdit = Boolean(editingProduct.value)
  formOpen.value = false
  editingProduct.value = null
  ui.notify(wasEdit ? "产品已更新。" : "产品已创建。", "success")
  if (!wasEdit) void router.push({ name: "product-detail", params: { id: saved.id } })
}

function toggleTag(name: string): void {
  activeTag.value = activeTag.value === name ? "" : name
}

function clearFilters(): void {
  query.value = ""
  activeTag.value = ""
}

function retry(): void {
  void products.load()
}
</script>

<template>
  <div class="page products-page">
    <PageHead title="产品库" :subtitle="subtitle">
      <template #actions>
        <button type="button" class="btn primary" aria-label="新增产品" @click="openCreate">
          <Plus :size="17" aria-hidden="true" />新增产品
        </button>
      </template>
    </PageHead>

    <div v-if="!products.loaded && products.loading" class="panel state-panel" role="status" aria-live="polite">
      <div class="skeleton-line skeleton-title"></div>
      <div class="skeleton-line skeleton-short"></div>
      <p>正在读取产品…</p>
    </div>

    <div v-else-if="products.error && !products.loaded" class="panel state-panel">
      <EmptyState :icon="CircleExclamationPoint" title="产品列表读取失败" :description="products.error">
        <button type="button" class="btn primary" aria-label="重试加载产品" @click="retry">重试</button>
      </EmptyState>
    </div>

    <section
      v-else-if="products.loaded && products.items.length === 0"
      class="panel library-empty"
      aria-labelledby="library-empty-title"
    >
      <div class="library-empty-art" aria-hidden="true">
        <span class="empty-blob blob-one"></span>
        <span class="empty-blob blob-two"></span>
        <span class="empty-product-mark"><Package :size="40" /></span>
      </div>
      <h2 id="library-empty-title">还没有产品</h2>
      <p>先建立产品档案，添加白底图、名称与标签，再积累案例和创意。</p>
      <button type="button" class="btn primary" aria-label="新增第一个产品" @click="openCreate">
        <Plus :size="17" aria-hidden="true" />新增产品
      </button>
      <div class="tri empty-steps">
        <div class="mini"><b>01</b><small>添加白底图并确认白底</small></div>
        <div class="mini"><b>02</b><small>填写名称、标签与卖点</small></div>
        <div class="mini"><b>03</b><small>开始为产品构思创意</small></div>
      </div>
    </section>

    <template v-else>
      <div v-if="products.error" class="notice amber" role="alert">
        <span>刷新产品列表失败：{{ products.error }}</span>
        <button type="button" class="link" aria-label="重试刷新产品列表" @click="retry">重试</button>
      </div>

      <div class="between toolbar">
        <div class="row wrap filter-row" role="group" aria-label="按标签筛选">
          <button
            type="button"
            class="chip filter-chip"
            :class="{ active: activeTag === '' }"
            :aria-pressed="activeTag === ''"
            aria-label="按全部产品筛选"
            @click="activeTag = ''"
          >
            全部产品
          </button>
          <button
            v-for="tagName in products.allTags"
            :key="tagName"
            type="button"
            class="chip neutral filter-chip"
            :class="{ active: activeTag === tagName }"
            :aria-pressed="activeTag === tagName"
            :aria-label="'按标签 ' + tagName + ' 筛选'"
            @click="toggleTag(tagName)"
          >
            {{ tagName }}
          </button>
        </div>

        <div class="search-field">
          <Search :size="16" aria-hidden="true" />
          <input
            v-model="query"
            type="search"
            placeholder="搜索产品名称或标签"
            aria-label="搜索产品"
            autocomplete="off"
          />
        </div>
      </div>

      <div class="between result-line">
        <small aria-live="polite">显示 {{ filtered.length }} / {{ products.items.length }} 个产品</small>
        <button v-if="filtering" type="button" class="link" aria-label="清除筛选条件" @click="clearFilters">
          清除筛选
        </button>
      </div>

      <div v-if="filtered.length > 0" class="catalog">
        <ProductCard v-for="product in filtered" :key="product.id" :product="product" />
      </div>
      <div v-else class="panel filter-empty">
        <EmptyState :icon="Search" title="没有找到匹配的产品" description="调整搜索词或清除标签筛选后再试。">
          <button type="button" class="btn" aria-label="清除筛选条件" @click="clearFilters">清除筛选</button>
        </EmptyState>
      </div>
    </template>

    <ProductFormModal v-if="formOpen" :product="editingProduct" @close="closeForm" @saved="onSaved" />
  </div>
</template>
