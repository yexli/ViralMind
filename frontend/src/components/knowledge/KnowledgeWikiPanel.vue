<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue"
import { ChevronRight, CircleExclamationPoint, BookOpen, RefreshCw, Search } from "@lucide/vue"
import EmptyState from "../EmptyState.vue"
import WikiDetailModal from "./WikiDetailModal.vue"
import { api, errorMessage } from "../../services/api"
import { useProductsStore } from "../../stores/products"
import type { ExperienceCategory, WikiListItem } from "../../types"
import { confidenceLabel, emptyWikiFilter, wikiStateLabel, wikiStateTone } from "../../utils/knowledge"
import { formatDateTime } from "../../utils/format"

const props = defineProps<{ query: string; categories: ExperienceCategory[]; initialWikiId?: string }>()
const emit = defineEmits<{ (e: "consume-initial"): void }>()

const products = useProductsStore()
const items = ref<WikiListItem[]>([])
const loading = ref(false)
const loaded = ref(false)
const error = ref("")
const filters = reactive({ category: "", state: "", productId: "" })
const selectedWikiId = ref<string | null>(props.initialWikiId || null)
const actionBusy = ref<"repair" | "merge" | null>(null)
const actionNotice = ref("")
const actionError = ref("")

let requestSeq = 0

const hasFilters = computed(
  () => Boolean(filters.category || filters.state || filters.productId || props.query.trim()),
)

async function load(): Promise<void> {
  const seq = ++requestSeq
  loading.value = true
  error.value = ""
  try {
    const filter = emptyWikiFilter(props.query.trim())
    filter.category = filters.category
    filter.state = filters.state
    filter.productId = filters.productId
    const result = await api.wikiList(filter)
    if (seq !== requestSeq) return
    items.value = result
    loaded.value = true
  } catch (cause) {
    if (seq === requestSeq) error.value = errorMessage(cause, "创作经验列表读取失败。")
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

watch(
  () => [props.query, filters.category, filters.state, filters.productId],
  () => {
    void load()
  },
  { immediate: true },
)

onMounted(() => {
  if (!products.loaded && !products.loading) void products.load()
  if (props.initialWikiId) emit("consume-initial")
})

function clearFilters(): void {
  filters.category = ""
  filters.state = ""
  filters.productId = ""
}

async function repairStale(): Promise<void> {
  if (actionBusy.value) return
  actionBusy.value = "repair"
  actionError.value = ""
  actionNotice.value = ""
  try {
    const result = await api.wikiRepairStale()
    actionNotice.value = "已修复 " + result.repaired + " 条，归档 " + result.archived + " 条失效经验。"
    await load()
  } catch (cause) {
    actionError.value = errorMessage(cause, "修复失效经验失败。")
  } finally {
    actionBusy.value = null
  }
}

async function mergeNow(): Promise<void> {
  if (actionBusy.value) return
  actionBusy.value = "merge"
  actionError.value = ""
  actionNotice.value = ""
  try {
    const result = await api.wikiMergeNow(true)
    actionNotice.value = "已开始归纳任务 " + result.jobId + "（异步执行）。完成后请刷新列表查看；当前列表不会立即变化。"
  } catch (cause) {
    actionError.value = errorMessage(cause, "开始归纳任务失败。")
  } finally {
    actionBusy.value = null
  }
}

function retry(): void {
  void load()
}
</script>

<template>
  <div class="knowledge-panel wiki-panel">
    <div class="between wrap panel-toolbar">
      <div class="row wrap toolbar-summary">
        <b>创作经验</b>
        <small>共 {{ items.length }} 条{{ props.query ? "（已按搜索筛选）" : "" }}</small>
      </div>
      <div class="row wrap">
        <button
          type="button"
          class="btn"
          aria-label="修复失效创作经验"
          :disabled="actionBusy !== null"
          @click="repairStale"
        >
          <RefreshCw :size="15" aria-hidden="true" />{{ actionBusy === "repair" ? "正在修复…" : "修复失效" }}
        </button>
        <button
          type="button"
          class="btn primary"
          aria-label="开始归纳创作经验"
          :disabled="actionBusy !== null"
          @click="mergeNow"
        >
          <BookOpen :size="15" aria-hidden="true" />{{ actionBusy === "merge" ? "正在提交…" : "开始归纳" }}
        </button>
      </div>
    </div>

    <div v-if="actionNotice" class="notice amber" role="status">{{ actionNotice }}</div>
    <div v-if="actionError" class="notice rose" role="alert">{{ actionError }}</div>

    <div class="row wrap filter-bar">
      <label class="filter-field">
        <span>经验类目</span>
        <select v-model="filters.category" aria-label="按经验类目筛选">
          <option value="">全部类目</option>
          <option v-for="category in categories" :key="category.code" :value="category.code">{{ category.label }}</option>
        </select>
      </label>
      <label class="filter-field">
        <span>状态</span>
        <select v-model="filters.state" aria-label="按经验状态筛选">
          <option value="">全部状态</option>
          <option value="ready">有效</option>
          <option value="stale">待修复</option>
          <option value="archived">已归档</option>
        </select>
      </label>
      <label class="filter-field">
        <span>关联产品</span>
        <select v-model="filters.productId" aria-label="按关联产品筛选经验">
          <option value="">全部产品</option>
          <option v-for="product in products.items" :key="product.id" :value="product.id">{{ product.name }}</option>
        </select>
      </label>
      <button v-if="hasFilters" type="button" class="link filter-clear" aria-label="清除经验筛选" @click="clearFilters">
        清除筛选
      </button>
    </div>

    <div v-if="loading && !loaded" class="panel state-panel" role="status" aria-live="polite">正在读取创作经验…</div>

    <div v-else-if="error && items.length === 0" class="panel state-panel">
      <EmptyState :icon="CircleExclamationPoint" title="创作经验列表读取失败" :description="error">
        <button type="button" class="btn primary" aria-label="重试读取创作经验列表" @click="retry">重试</button>
      </EmptyState>
    </div>

    <template v-else>
      <div v-if="error" class="notice rose" role="alert">
        <span class="grow">{{ error }}</span>
        <button type="button" class="link" aria-label="重试读取创作经验列表" @click="retry">重试</button>
      </div>

      <div v-if="items.length === 0" class="panel">
        <EmptyState
          :icon="hasFilters ? Search : BookOpen"
          :title="hasFilters ? '没有找到匹配的创作经验' : '还没有创作经验'"
          :description="
            hasFilters
              ? '调整搜索词、类目或状态筛选后再试。'
              : '完成案例分析与归纳后，可迁移的创作经验会出现在这里。'
          "
        >
          <button v-if="hasFilters" type="button" class="btn" aria-label="清除全部经验筛选" @click="clearFilters">清除筛选</button>
          <button v-else type="button" class="btn" aria-label="开始归纳创作经验" :disabled="actionBusy !== null" @click="mergeNow">
            开始归纳
          </button>
        </EmptyState>
      </div>

      <div v-else class="wiki-card-list">
        <button
          v-for="item in items"
          :key="item.id"
          type="button"
          class="wiki-card"
          :class="'wiki-state-' + item.state"
          :aria-label="'查看创作经验：' + (item.title || '未命名经验')"
          @click="selectedWikiId = item.id"
        >
          <span class="grow wiki-card-main">
            <span class="row wrap wiki-card-title-row">
              <b class="wiki-title">{{ item.title || "未命名经验" }}</b>
              <span class="badge" :class="wikiStateTone(item.state)">{{ wikiStateLabel(item.state) }}</span>
              <span class="chip neutral">{{ item.categoryLabel || item.category }}</span>
              <span class="badge neutral">{{ confidenceLabel(item.confidenceKind) }}</span>
              <span class="badge neutral">v{{ item.currentRevision }}</span>
            </span>
            <span class="wiki-method">{{ item.method || "（未填写方法）" }}</span>
            <span v-if="item.preview" class="wiki-preview">{{ item.preview }}</span>
            <span class="row wrap wiki-meta">
              <small>{{ item.sourceCount }} 条来源</small>
              <small>更新于 {{ formatDateTime(item.updatedAt) }}</small>
            </span>
          </span>
          <ChevronRight :size="17" class="row-chevron" aria-hidden="true" />
        </button>
      </div>

      <p v-if="items.length >= 100" class="sub result-hint">
        当前最多显示 100 条创作经验；请用搜索或筛选缩小范围。
      </p>
    </template>

    <WikiDetailModal
      v-if="selectedWikiId"
      :wiki-id="selectedWikiId"
      @close="selectedWikiId = null"
      @changed="load"
    />
  </div>
</template>
