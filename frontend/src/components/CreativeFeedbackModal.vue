<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import AppModal from "./AppModal.vue"
import { api, errorMessage } from "../services/api"
import type { CreativeFeedback, CreativeFeedbackInput, CreativeVersionView } from "../types"
import { formatDateTime } from "../utils/format"

const props = defineProps<{ creative: CreativeVersionView }>()
const emit = defineEmits<{ (e: "close"): void }>()

const feedbacks = ref<CreativeFeedback[]>([])
const loading = ref(true)
const listError = ref("")
const adding = ref(false)
const submitError = ref("")
const deletingId = ref<string | null>(null)
const deleteError = ref("")

const publishedAt = ref("")
const viewsText = ref("")
const transactionsText = ref("")
const note = ref("")

const sortedFeedbacks = computed(() =>
  [...feedbacks.value].sort((a, b) => String(b.observedAt).localeCompare(String(a.observedAt))),
)

async function loadList(): Promise<void> {
  loading.value = true
  listError.value = ""
  try {
    feedbacks.value = await api.studioCreativeFeedbackList(props.creative.id)
  } catch (cause) {
    listError.value = errorMessage(cause, "无法读取效果反馈。")
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void loadList()
})

function parseOptionalCount(raw: string, label: string): { ok: boolean; value?: number } {
  if (raw.trim() === "") return { ok: true }
  const value = Number(raw.trim())
  if (!Number.isFinite(value) || !Number.isInteger(value) || value < 0) {
    submitError.value = label + "必须是非负整数；留空表示未填写，0 是有效值。"
    return { ok: false }
  }
  return { ok: true, value }
}

async function addFeedback(): Promise<void> {
  if (adding.value) return
  submitError.value = ""
  const payload: CreativeFeedbackInput = { versionId: props.creative.id }
  if (publishedAt.value.trim()) payload.publishedAt = publishedAt.value.trim()
  const views = parseOptionalCount(viewsText.value, "播放量")
  if (!views.ok) return
  if (views.value !== undefined) payload.views = views.value
  const transactions = parseOptionalCount(transactionsText.value, "成交数")
  if (!transactions.ok) return
  if (transactions.value !== undefined) payload.transactions = transactions.value
  if (note.value.trim()) payload.note = note.value.trim()

  adding.value = true
  try {
    const created = await api.studioCreativeFeedbackAdd(payload)
    feedbacks.value = [...feedbacks.value, created]
    publishedAt.value = ""
    viewsText.value = ""
    transactionsText.value = ""
    note.value = ""
  } catch (cause) {
    submitError.value = errorMessage(cause, "添加效果反馈失败。")
  } finally {
    adding.value = false
  }
}

async function deleteFeedback(item: CreativeFeedback): Promise<void> {
  if (deletingId.value) return
  deletingId.value = item.id
  deleteError.value = ""
  try {
    await api.studioCreativeFeedbackDelete(item.id)
    feedbacks.value = feedbacks.value.filter((row) => row.id !== item.id)
  } catch (cause) {
    deleteError.value = errorMessage(cause, "删除效果反馈失败。")
  } finally {
    deletingId.value = null
  }
}

function displayValue(value: number | null | undefined): string {
  return value === null || value === undefined ? "未填" : String(value)
}
</script>

<template>
  <AppModal title="效果反馈" :wide="true" @close="emit('close')">
    <div class="stack feedback-modal">
      <div class="iterate-current">
        <small>创意版本</small>
        <b>{{ creative.outline.title || "未命名创意" }} · V{{ creative.versionNo }}</b>
        <small>每次效果观察单独记录并显示 observedAt；留空的数字不写入，0 会按明确的 0 保存。</small>
      </div>

      <section class="feedback-form panel" aria-label="填写一次效果反馈观察">
        <div class="between wrap">
          <h4>添加一次观察</h4>
          <small class="sub">发布时间、播放量、成交数均可选。</small>
        </div>
        <div v-if="submitError" class="notice rose" role="alert">{{ submitError }}</div>
        <div class="grid form-two-col">
          <div class="field">
            <label class="field-label" for="feedback-published-at">发布时间（可空）</label>
            <input id="feedback-published-at" v-model="publishedAt" class="input" type="date" aria-label="效果反馈发布时间" />
          </div>
          <div class="field">
            <label class="field-label" for="feedback-views">播放量（可空）</label>
            <input id="feedback-views" v-model="viewsText" class="input" type="text" inputmode="numeric" aria-label="效果反馈播放量" placeholder="留空表示未填写" />
          </div>
          <div class="field">
            <label class="field-label" for="feedback-transactions">成交数（可空）</label>
            <input id="feedback-transactions" v-model="transactionsText" class="input" type="text" inputmode="numeric" aria-label="效果反馈成交数" placeholder="留空表示未填写" />
          </div>
          <div class="field">
            <label class="field-label" for="feedback-note">备注</label>
            <input id="feedback-note" v-model="note" class="input" type="text" maxlength="2000" aria-label="效果反馈备注" placeholder="选填" />
          </div>
        </div>
        <p class="field-hint">留空 = 未填写（不传该字段）；填 0 = 明确记录 0。二者在下方列表里有不同显示。</p>
        <div class="row wrap feedback-form-actions">
          <button type="button" class="btn primary" aria-label="添加效果反馈观察" :disabled="adding" @click="addFeedback">
            {{ adding ? "正在保存…" : "添加观察" }}
          </button>
        </div>
      </section>

      <section class="feedback-history">
        <div class="between wrap">
          <h4>观察记录（{{ feedbacks.length }}）</h4>
          <button type="button" class="link" aria-label="刷新效果反馈列表" :disabled="loading" @click="loadList">刷新</button>
        </div>
        <div v-if="loading" class="state-inline" role="status">正在读取效果反馈…</div>
        <div v-else-if="listError" class="notice rose" role="alert">
          <span class="grow">{{ listError }}</span>
          <button type="button" class="link" aria-label="重试读取效果反馈" @click="loadList">重试</button>
        </div>
        <p v-else-if="feedbacks.length === 0" class="state-inline">还没有效果反馈观察。</p>
        <div v-else class="feedback-list">
          <article v-for="item in sortedFeedbacks" :key="item.id" class="feedback-item" :data-feedback-id="item.id">
            <div class="between wrap">
              <b>观察于 {{ formatDateTime(item.observedAt) }}</b>
              <button
                type="button"
                class="link"
                :disabled="deletingId === item.id"
                :aria-label="'删除效果反馈：' + item.id"
                @click="deleteFeedback(item)"
              >
                {{ deletingId === item.id ? "正在删除…" : "删除" }}
              </button>
            </div>
            <dl class="feedback-kv">
              <div><dt>发布时间</dt><dd>{{ item.publishedAt || "未填" }}</dd></div>
              <div><dt>播放量</dt><dd>{{ displayValue(item.views) }}</dd></div>
              <div><dt>成交数</dt><dd>{{ displayValue(item.transactions) }}</dd></div>
              <div><dt>备注</dt><dd>{{ item.note || "—" }}</dd></div>
            </dl>
            <small class="sub">记录于 {{ formatDateTime(item.createdAt) }} · 原始 observedAt：{{ item.observedAt }}</small>
          </article>
        </div>
        <p v-if="deleteError" class="notice rose" role="alert">{{ deleteError }}</p>
      </section>
    </div>

    <template #footer>
      <button type="button" class="btn" aria-label="关闭效果反馈" @click="emit('close')">关闭</button>
    </template>
  </AppModal>
</template>
