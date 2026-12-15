<script setup lang="ts">
import { computed } from "vue"
import { useRoute, useRouter } from "vue-router"
import { BookOpen, FileText } from "@lucide/vue"
import PageHead from "../components/PageHead.vue"
import EmptyState from "../components/EmptyState.vue"

type KnowledgeTab = "cases" | "wiki"

const tabDefs: { id: KnowledgeTab; label: string }[] = [
  { id: "cases", label: "原始案例" },
  { id: "wiki", label: "创作经验" },
]

const route = useRoute()
const router = useRouter()

const activeTab = computed<KnowledgeTab>(() => (route.query.tab === "wiki" ? "wiki" : "cases"))

const info = computed(() => {
  if (activeTab.value === "wiki") {
    return {
      icon: BookOpen,
      title: "还没有创作经验数据",
      description: "创作经验的归纳、核查与版本管理尚未接入。后续版本会在这里展示可迁移的经验。",
    }
  }
  return {
    icon: FileText,
    title: "还没有原始案例数据",
    description: "原始案例的录入、导入、搜索与筛选尚未接入。后续版本会在这里展示已保存的案例原文。",
  }
})

function selectTab(id: KnowledgeTab): void {
  void router.replace({ path: "/knowledge", query: { tab: id } })
}
</script>

<template>
  <div class="page knowledge-page">
    <PageHead title="创意知识库" subtitle="保留案例原文，按来源整理可以迁移的创作经验。">
      <template #actions>
        <span class="badge amber">功能尚未接入</span>
      </template>
    </PageHead>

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
      class="panel knowledge-stub"
      role="tabpanel"
      :aria-labelledby="'knowledge-tab-' + activeTab"
      tabindex="0"
    >
      <EmptyState :icon="info.icon" :title="info.title" :description="info.description">
        <span class="badge neutral">尚未接入</span>
      </EmptyState>
    </section>
  </div>
</template>
