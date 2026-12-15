<script setup lang="ts">
import { nextTick, ref, watch } from "vue"
import { Plus, X } from "@lucide/vue"
import AppModal from "../AppModal.vue"
import { ApiError, errorMessage } from "../../services/api"
import { useProductsStore } from "../../stores/products"
import { api } from "../../services/api"
import type { CaseDetail } from "../../types"

const props = defineProps<{ caseDetail?: CaseDetail | null; defaultProductId?: string }>()
const emit = defineEmits<{ (e: "close"): void; (e: "saved", detail: CaseDetail): void }>()

const products = useProductsStore()

const editing = Boolean(props.caseDetail?.id)
const productId = ref(props.caseDetail?.productId || props.defaultProductId || "")
const title = ref(props.caseDetail?.title || "")
const rawText = ref(props.caseDetail?.rawText || "")
const sourceUrl = ref(props.caseDetail?.sourceUrl || "")
const note = ref(props.caseDetail?.note || "")
const tags = ref<string[]>((props.caseDetail?.tags ?? []).map((tag) => tag.name))
const tagDraft = ref("")
const tagError = ref("")
const error = ref("")
const duplicatePrompt = ref(false)
const duplicateConfirmed = ref(false)
const busy = ref(false)
const formError = ref<HTMLElement | null>(null)

watch(rawText, () => {
  duplicatePrompt.value = false
  duplicateConfirmed.value = false
})

function addTagsFrom(raw: string): void {
  tagError.value = ""
  for (const piece of raw.split(/[,，]/)) {
    const value = piece.trim().replace(/\s+/g, " ")
    if (!value) continue
    if (Array.from(value).length > 24) {
      tagError.value = "单个创意标签不能超过 24 个字符。"
      continue
    }
    if (tags.value.some((tag) => tag.toLowerCase() === value.toLowerCase())) continue
    if (tags.value.length >= 20) {
      tagError.value = "创意标签最多 20 个。"
      break
    }
    tags.value.push(value)
  }
}

function onTagInput(event: Event): void {
  const input = event.target as HTMLInputElement
  if (/[,，]/.test(input.value)) {
    addTagsFrom(input.value)
    tagDraft.value = ""
    input.value = ""
  } else {
    tagDraft.value = input.value
  }
}

function onTagKeydown(event: KeyboardEvent): void {
  if (event.isComposing) return
  if (event.key === "Enter" || event.key === "," || event.key === "，") {
    event.preventDefault()
    if (tagDraft.value.trim()) addTagsFrom(tagDraft.value)
    tagDraft.value = ""
  } else if (event.key === "Backspace" && tagDraft.value === "" && tags.value.length > 0) {
    tags.value.pop()
  }
}

function commitTag(): void {
  if (tagDraft.value.trim()) addTagsFrom(tagDraft.value)
  tagDraft.value = ""
}

function validate(): boolean {
  if (!productId.value) {
    error.value = "请先选择关联产品。"
    return false
  }
  if (!rawText.value.trim()) {
    error.value = "提示词原文不能为空。"
    return false
  }
  return true
}

async function submit(): Promise<void> {
  if (busy.value) return
  error.value = ""
  if (tagDraft.value.trim()) commitTag()
  if (!validate()) return
  busy.value = true
  try {
    const saved = await api.caseSave({
      id: props.caseDetail?.id || "",
      productId: productId.value,
      title: title.value.trim(),
      rawText: rawText.value,
      sourceUrl: sourceUrl.value.trim(),
      note: note.value.trim(),
      tags: [...tags.value],
      confirmDuplicate: duplicateConfirmed.value,
    })
    emit("saved", saved)
  } catch (cause) {
    const message = errorMessage(cause, "保存案例失败。")
    error.value = message
    const conflict = cause instanceof ApiError && cause.code === "CONFLICT"
    if (conflict || message.includes("完全相同")) duplicatePrompt.value = true
    await nextTick()
    formError.value?.focus({ preventScroll: true })
  } finally {
    busy.value = false
  }
}

function requestClose(): void {
  if (!busy.value) emit("close")
}
</script>

<template>
  <AppModal :title="editing ? '编辑案例' : '录入案例'" :wide="true" :locked="busy" @close="requestClose">
    <form class="case-form" novalidate @submit.prevent="submit">
      <p class="form-lead">原文会按你填写的内容准确保存。已存在的完全相同原文需要明确确认重复后再保存。</p>
      <div v-if="error" ref="formError" class="notice rose" role="alert" tabindex="-1">{{ error }}</div>

      <div class="grid form-two-col">
        <div class="field">
          <label class="field-label" for="case-product">关联产品 <span class="req" aria-hidden="true">*</span></label>
          <select id="case-product" v-model="productId" class="input" aria-label="关联产品">
            <option value="">请选择产品</option>
            <option v-for="product in products.items" :key="product.id" :value="product.id">{{ product.name }}</option>
          </select>
        </div>
        <div class="field">
          <label class="field-label" for="case-title">标题</label>
          <input id="case-title" v-model="title" class="input" type="text" maxlength="200" aria-label="案例标题" placeholder="选填，最多 200 个字符" />
        </div>
      </div>

      <div class="field">
        <label class="field-label" for="case-raw-text">提示词原文 <span class="req" aria-hidden="true">*</span></label>
        <textarea
          id="case-raw-text"
          v-model="rawText"
          class="textarea case-raw-input"
          rows="8"
          aria-label="提示词原文"
          placeholder="粘贴提示词原文"
        ></textarea>
      </div>

      <div class="grid form-two-col">
        <div class="field">
          <label class="field-label" for="case-source-url">来源链接</label>
          <input id="case-source-url" v-model="sourceUrl" class="input" type="url" aria-label="来源链接" placeholder="选填，来源 URL" />
        </div>
        <div class="field">
          <label class="field-label" for="case-note">备注</label>
          <input id="case-note" v-model="note" class="input" type="text" aria-label="案例备注" placeholder="选填" />
        </div>
      </div>

      <div class="field">
        <label class="field-label" for="case-tags">创意标签</label>
        <div class="tag-editor">
          <span v-for="(tag, index) in tags" :key="tag" class="chip neutral tag-chip">
            {{ tag }}
            <button type="button" class="tag-remove" :aria-label="'移除标签 ' + tag" @click="tags.splice(index, 1)">
              <X :size="12" aria-hidden="true" />
            </button>
          </span>
          <input
            id="case-tags"
            class="tag-input"
            :value="tagDraft"
            type="text"
            aria-label="添加案例创意标签"
            placeholder="输入后按回车或逗号添加"
            @input="onTagInput"
            @keydown="onTagKeydown"
            @blur="commitTag"
          />
        </div>
        <p class="field-hint">按回车或逗号添加；已分析的标签为 AI 建议，手动标签与 AI 标签会分开显示来源。</p>
        <p v-if="tagError" class="field-error" role="alert">{{ tagError }}</p>
      </div>

      <div v-if="duplicatePrompt" class="notice amber">
        <div class="stack grow">
          <span>同一产品已存在完全相同的原文。请确认是否仍要保存一条重复案例。</span>
          <label class="check-row" for="case-confirm-duplicate">
            <input id="case-confirm-duplicate" v-model="duplicateConfirmed" type="checkbox" />
            <span>我确认仍要保存这条重复案例（confirmDuplicate）</span>
          </label>
        </div>
      </div>

      <button type="submit" class="sr-only" aria-label="提交案例表单" tabindex="-1">提交</button>
    </form>

    <template #footer>
      <button type="button" class="btn" :disabled="busy" aria-label="取消保存案例" @click="requestClose">取消</button>
      <button
        type="button"
        class="btn primary"
        :disabled="busy || (duplicatePrompt && !duplicateConfirmed)"
        aria-label="保存案例"
        @click="submit"
      >
        {{ busy ? "正在保存…" : "保存案例" }}
      </button>
    </template>
  </AppModal>
</template>
