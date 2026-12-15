<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue"
import { useRoute, useRouter } from "vue-router"
import { ClipboardList, Search, X } from "@lucide/vue"
import PageHead from "../components/PageHead.vue"
import ReviewCenterModal from "../components/ReviewCenterModal.vue"
import KnowledgeCasesPanel from "../components/knowledge/KnowledgeCasesPanel.vue"
import KnowledgeWikiPanel from "../components/knowledge/KnowledgeWikiPanel.vue"
import { api, errorMessage } from "../services/api"
import { useProductsStore } from "../stores/products"
import type { AnalysisCategory, ExperienceCategory } from "../types"

type KnowledgeTab = "cases" | "wiki"

const tabDefs: { id: KnowledgeTab; label: string }[] = [
  { id: "cases", label: "原始案例" },
  { id: "wiki", label: "创作经验" },
]

const route = useRoute()
const router = useRouter()
const products = useProductsStore()

const activeTab = computed<KnowledgeTab>(() => (route.query.tab === "wiki" ? "wiki" : "cases"))
const appliedQuery = computed(() => (typeof route.query.q === "string" ? route.query.q.trim() : ""))
const searchDraft = ref(appliedQuery.value)
const reviewOpen = ref(false)
const initialCaseId = ref(typeof route.query.case === "string" ? route.query.case : "")
const initialWikiId = ref(typeof route.query.wiki === "string" ? route.query.wiki : "")

const analysisCategories = ref<AnalysisCategory[]>([])
const wikiCategories = ref<ExperienceCategory[]>([])
const categoriesError = ref("")

watch(appliedQuery, (value) => {
  if (value !== searchDraft.value.trim()) searchDraft.value = value
})

function queryFor(tab: KnowledgeTab, q: string): Record<string, string> {
  const next: Record<string, string> = {}
  if (tab === "wiki") next.tab = "wiki"
  if (q) next.q = q
  return next
}

function selectTab(id: KnowledgeTab): void {
  void router.replace({ path: "/knowledge", query: queryFor(id, appliedQuery.value) })
}

function submitSearch(): void {
  void router.replace({ path: "/knowledge", query: queryFor(activeTab.value, searchDraft.value.trim()) })
}

function clearSearch(): void {
  searchDraft.value = ""
  submitSearch()
}

async function loadCategories(): Promise<void> {
  categoriesError.value = ""
  try {
    const [analysis, wiki] = await Promise.all([api.analysisCategories(), api.wikiCategories()])
    analysisCategories.value = analysis
    wikiCategories.value = wiki
  } catch (cause) {
    categoriesError.value = errorMessage(cause, "分类字典读取失败。")
  }
}

onMounted(() => {
  void loadCategories()
  if (!products.loaded && !products.loading) void products.load()
})
</script>

<template>
  <div class="page knowledge-page">
    <PageHead title="创意知识库" subtitle="保留案例原文，按来源整理可以迁移的创作经验。">
      <template #actions>
        <button type="button" class="btn" aria-label="深度复盘" @click="reviewOpen = true">
          <ClipboardList :size="16" aria-hidden="true" />深度复盘
        </button>
      </template>
    </PageHead>

    <form class="knowledge-search" role="search" @submit.prevent="submitSearch">
      <div class="knowledge-search-input">
        <Search :size="17" aria-hidden="true" />
        <input
          v-model="searchDraft"
          type="search"
          placeholder="搜索原始案例与创作经验…"
          aria-label="搜索知识库"
          autocomplete="off"
        />
        <button v-if="searchDraft" type="button" class="tool search-clear" aria-label="清空知识库搜索" @click="clearSearch">
          <X :size="15" aria-hidden="true" />
        </button>
      </div>
      <button type="submit" class="btn primary" aria-label="提交知识库搜索">搜索</button>
    </form>
    <p v-if="appliedQuery" class="sub knowledge-search-hint">
      正在同时筛选原始案例与创作经验：「{{ appliedQuery }}」。
    </p>

    <div v-if="categoriesError" class="notice amber" role="alert">
      <span class="grow">{{ categoriesError }}</span>
      <button type="button" class="link" aria-label="重试读取分类字典" @click="loadCategories">重试</button>
    </div>

    <div class="tabs" role="tablist" aria-label="创意知识库页签">
      <button
        v-for="tab in tabDefs"
        :id="'knowledge-tab-' + tab.id"
        :key="tab.id"
        type="button"
        role="tab"
        class="tab"
        :class="{ active: activeTab === tab.id }"
        :aria-selected="activeTab === tab.id"
        :aria-controls="'knowledge-panel-' + tab.id"
        :aria-label="tab.label"
        @click="selectTab(tab.id)"
      >
        {{ tab.label }}
      </button>
    </div>

    <section
      :id="'knowledge-panel-' + activeTab"
      role="tabpanel"
      :aria-labelledby="'knowledge-tab-' + activeTab"
      tabindex="0"
    >
      <KnowledgeCasesPanel
        v-if="activeTab === 'cases'"
        :query="appliedQuery"
        :analysis-categories="analysisCategories"
        :initial-case-id="initialCaseId || undefined"
        @consume-initial="initialCaseId = ''"
      />
      <KnowledgeWikiPanel
        v-else
        :query="appliedQuery"
        :categories="wikiCategories"
        :initial-wiki-id="initialWikiId || undefined"
        @consume-initial="initialWikiId = ''"
      />
    </section>

    <ReviewCenterModal v-if="reviewOpen" @close="reviewOpen = false" />
  </div>
</template>
