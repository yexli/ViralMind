<script setup lang="ts">
import { computed } from "vue"
import type { AnalysisCategory, CaseAnalysisView } from "../../types"
import { formatDateTime } from "../../utils/format"

const props = defineProps<{ analysis: CaseAnalysisView; categories: AnalysisCategory[] }>()

const structured = computed(() => props.analysis.structured)
const shots = computed(() => (Array.isArray(structured.value.shots) ? structured.value.shots : []))
const evidence = computed(() => (Array.isArray(structured.value.evidence) ? structured.value.evidence : []))
const creativeTags = computed(() =>
  Array.isArray(structured.value.creativeTags) ? structured.value.creativeTags : [],
)
const categoryCodes = computed(() =>
  Array.isArray(structured.value.categories) ? structured.value.categories : [],
)
const categoryLabels = computed(() => {
  const map = new Map(props.categories.map((item) => [item.code, item.label]))
  return categoryCodes.value.map((code) => map.get(code) || code)
})
</script>

<template>
  <div class="analysis-panel stack">
    <div class="between wrap analysis-meta">
      <div class="row wrap">
        <span class="badge green">有效分析</span>
        <span class="badge neutral">修订 v{{ analysis.revision }}</span>
        <span class="badge neutral">schema {{ analysis.schemaVersion }} · 模板 {{ analysis.templateVersion }}</span>
      </div>
      <small>模型指纹 {{ analysis.modelFingerprint || "—" }} · {{ formatDateTime(analysis.createdAt) }}</small>
    </div>

    <section class="analysis-section">
      <h4>概述</h4>
      <p>{{ structured.summary || "未填写" }}</p>
    </section>

    <div class="grid analysis-grid">
      <section class="mini analysis-block"><h4>开场</h4><p>{{ structured.hook || "未填写" }}</p></section>
      <section class="mini analysis-block"><h4>结构</h4><p>{{ structured.structure || "未填写" }}</p></section>
      <section class="mini analysis-block"><h4>营销</h4><p>{{ structured.marketing || "未填写" }}</p></section>
      <section class="mini analysis-block"><h4>产品表达</h4><p>{{ structured.productExpression || "未填写" }}</p></section>
    </div>

    <section class="analysis-section">
      <h4>镜头</h4>
      <ol v-if="shots.length" class="analysis-shots">
        <li v-for="(shot, index) in shots" :key="index">{{ shot }}</li>
      </ol>
      <p v-else class="inline-empty">未记录镜头。</p>
    </section>

    <div class="grid analysis-grid">
      <section class="analysis-section">
        <h4>创意标签</h4>
        <div v-if="creativeTags.length" class="row wrap">
          <span v-for="tag in creativeTags" :key="tag" class="chip">{{ tag }}</span>
        </div>
        <p v-else class="inline-empty">未标注创意标签。</p>
      </section>
      <section class="analysis-section">
        <h4>六类画像标签</h4>
        <div v-if="categoryLabels.length" class="row wrap">
          <span v-for="label in categoryLabels" :key="label" class="chip neutral">{{ label }}</span>
        </div>
        <p v-else class="inline-empty">未归类。</p>
      </section>
    </div>

    <section class="analysis-section">
      <h4>逐条证据原文</h4>
      <div v-if="evidence.length" class="analysis-evidence">
        <div v-for="(item, index) in evidence" :key="index" class="quote analysis-quote">
          <span class="badge neutral">{{ item.field || "—" }}</span>
          <span>{{ item.quote || "无摘录" }}</span>
        </div>
      </div>
      <p v-else class="inline-empty">未记录证据原文。</p>
    </section>

    <section class="analysis-section">
      <h4>限制</h4>
      <p>{{ structured.limitations || "未填写" }}</p>
    </section>
  </div>
</template>
