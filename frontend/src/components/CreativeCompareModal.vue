<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import AppModal from "./AppModal.vue"
import { api, errorMessage } from "../services/api"
import type { CompareAIInsight, CompareCandidate, CompareReport, CreativeVersionView } from "../types"
import { formatDateTime } from "../utils/format"

const props = defineProps<{ creative: CreativeVersionView }>()
const emit = defineEmits<{ (e: "close"): void }>()

const report = ref<CompareReport | null>(null)
const loading = ref(true)
const error = ref("")

const groupOrder = ["same_batch", "same_lineage", "history", "case"]
const groupLabels: Record<string, string> = {
  same_batch: "同批生成",
  same_lineage: "同一创意血统",
  history: "历史创意",
  case: "原始案例",
}
const kindLabels: Record<string, string> = { creative: "创意版本", case: "原始案例" }
const levelLabels: Record<string, string> = { high: "高", medium: "中", low: "低", none: "无" }

function groupLabel(group: string): string {
  return groupLabels[group] || group || "其他"
}

function kindLabel(kind: string): string {
  return kindLabels[kind] || kind
}

function levelLabel(level: string): string {
  return levelLabels[level] || level || "无"
}

const groups = computed<{ key: string; label: string; items: CompareCandidate[] }[]>(() => {
  const candidates = report.value?.candidates ?? []
  const map = new Map<string, CompareCandidate[]>()
  for (const candidate of candidates) {
    const key = candidate.group || "other"
    if (!map.has(key)) map.set(key, [])
    map.get(key)!.push(candidate)
  }
  const ordered = [...groupOrder.filter((key) => map.has(key)), ...Array.from(map.keys()).filter((key) => !groupOrder.includes(key))]
  return ordered.map((key) => ({ key, label: groupLabel(key), items: map.get(key) ?? [] }))
})

const countEntries = computed(() => {
  const counts = report.value?.counts ?? {}
  return Object.entries(counts).map(([key, count]) => ({ key, label: groupLabel(key), count }))
})

const aiAnalysis = computed(() => report.value?.aiAnalysis ?? null)
const aiCompleted = computed(() => aiAnalysis.value?.status === "completed")

function aiInsightFor(candidate: CompareCandidate): CompareAIInsight | null {
  return aiAnalysis.value?.insights?.find((item) => item.candidateId === candidate.id) ?? null
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ""
  try {
    report.value = await api.studioCreativeCompare(props.creative.id)
  } catch (cause) {
    error.value = errorMessage(cause, "无法生成结构比较。")
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <AppModal title="查重 · 本地结构特征比较" :wide="true" @close="emit('close')">
    <div class="stack compare-modal">
      <div class="compare-disclaimer">
        <b>{{ aiCompleted ? "本地结构特征 + AI 结构复核，不输出百分比。" : aiAnalysis ? "本地结构特征（本次未取得 AI 结构复核），不输出百分比。" : "本地结构特征，不调用外部模型，不输出百分比。" }}</b>
        <p v-if="report"><span class="sub">方法：</span>{{ report.method }}</p>
        <p v-if="report"><span class="sub">局限：</span>{{ report.limitations }}</p>
        <p v-if="report" class="sub">以下是四维结构命中等级与匹配片段，不是分数换算，也不称作重复率。</p>
      </div>
      <div v-if="aiAnalysis" class="compare-ai-summary" aria-label="AI 结构复核">
        <b>{{ aiCompleted ? "AI 结构复核" : aiAnalysis.status === "unavailable" ? "AI 结构复核未运行" : "AI 结构复核未通过" }}</b>
        <p v-if="aiCompleted">{{ aiAnalysis.summary }}</p>
        <p v-else>{{ aiAnalysis.error || aiAnalysis.limitations }}</p>
        <p v-if="aiCompleted" class="sub">模型：{{ aiAnalysis.model }} · {{ aiAnalysis.templateVersion }}。{{ aiAnalysis.limitations }}</p>
      </div>

      <div v-if="loading" class="state-inline" role="status">正在比较本地结构特征…</div>
      <div v-else-if="error" class="notice rose" role="alert">
        <span class="grow">{{ error }}</span>
        <button type="button" class="link" aria-label="重试结构比较" @click="load">重试</button>
      </div>
      <template v-else-if="report">
        <div class="row wrap compare-counts">
          <span class="sub">候选 {{ report.candidates.length }} 条</span>
          <span v-for="entry in countEntries" :key="entry.key" class="chip neutral">{{ entry.label }} {{ entry.count }}</span>
          <small v-if="report.generatedAt">生成于 {{ formatDateTime(report.generatedAt) }}</small>
        </div>

        <div v-if="!report.candidates.length" class="state-inline compare-empty">
          当前没有可比较的候选项（同批、同一创意血统、历史创意或原始案例）。
        </div>

        <section v-for="group in groups" :key="group.key" class="compare-group">
          <div class="between wrap">
            <h4>{{ group.label }}</h4>
            <small>{{ group.items.length }} 条</small>
          </div>
          <article v-for="candidate in group.items" :key="candidate.kind + ':' + candidate.id" class="compare-candidate">
            <div class="between wrap compare-candidate-head">
              <div class="row wrap">
                <span class="badge neutral">{{ kindLabel(candidate.kind) }}</span>
                <b>{{ candidate.title || "未命名候选" }}</b>
              </div>
              <span class="badge compare-overall" :class="'level-' + candidate.overall">
                整体：{{ levelLabel(candidate.overall) }}
              </span>
            </div>
            <p v-if="candidate.excerpt" class="compare-excerpt">{{ candidate.excerpt }}</p>
            <div class="compare-dims">
              <div v-for="dim in candidate.dimensions" :key="dim.key" class="compare-dim">
                <div class="between wrap">
                  <b>{{ dim.label }}</b>
                  <span class="badge" :class="'level-' + dim.level">{{ levelLabel(dim.level) }}</span>
                </div>
                <ul v-if="dim.matches && dim.matches.length" class="compare-matches">
                  <li v-for="(match, index) in dim.matches" :key="index">{{ match }}</li>
                </ul>
                <small v-else class="sub">未命中匹配片段</small>
              </div>
            </div>
            <small v-if="candidate.note" class="compare-note">{{ candidate.note }}</small>
            <div v-if="aiInsightFor(candidate)" class="compare-ai-insight">
              <b>AI 结构复核 · 四维差异</b>
              <p>{{ aiInsightFor(candidate)?.summary }}</p>
              <div class="compare-dims">
                <div v-for="dim in aiInsightFor(candidate)?.dimensions ?? []" :key="dim.key" class="compare-dim">
                  <div class="between wrap"><b>{{ dim.label }}</b><span class="badge" :class="'level-' + dim.level">{{ levelLabel(dim.level) }}</span></div>
                  <p class="compare-ai-reason">{{ dim.reason }}</p>
                </div>
              </div>
              <ul v-if="aiInsightFor(candidate)?.suggestions?.length" class="compare-matches">
                <li v-for="(suggestion, index) in aiInsightFor(candidate)?.suggestions ?? []" :key="index">{{ suggestion }}</li>
              </ul>
            </div>
          </article>
        </section>
      </template>
    </div>

    <template #footer>
      <button type="button" class="btn" aria-label="关闭结构比较" @click="emit('close')">关闭</button>
      <button type="button" class="btn primary" aria-label="重新进行结构比较" :disabled="loading" @click="load">
        {{ loading ? "比较中…" : "重新比较" }}
      </button>
    </template>
  </AppModal>
</template>
