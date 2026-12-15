<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from "vue"
import { ImagePlus, Plus, X } from "@lucide/vue"
import AppModal from "./AppModal.vue"
import { api, errorMessage } from "../services/api"
import { useAssetsStore } from "../stores/assets"
import { useProductsStore } from "../stores/products"
import type { Asset, FactKind, Product, ProductFactInput, ProductInput } from "../types"
import { formatBytes, formatDimensions, formatMime } from "../utils/format"

const props = defineProps<{ product?: Product | null }>()
const emit = defineEmits<{ (e: "close"): void; (e: "saved", product: Product): void }>()

const products = useProductsStore()
const assets = useAssetsStore()

interface FactRow {
  key: number
  id: string
  text: string
}

let rowSeq = 0
function createRow(id = "", text = ""): FactRow {
  rowSeq += 1
  return { key: rowSeq, id, text }
}

function rowsFor(kind: FactKind): FactRow[] {
  const rows = (props.product?.facts ?? [])
    .filter((fact) => fact.kind === kind)
    .map((fact) => createRow(fact.id, fact.text))
  return rows.length > 0 ? rows : [createRow()]
}

const isEdit = computed(() => Boolean(props.product?.id))
const name = ref(props.product?.name ?? "")
const description = ref(props.product?.description ?? "")
const imageAssetId = ref(props.product?.imageAssetId || props.product?.image?.id || "")
const imageInfo = ref<Asset | null>(props.product?.image ?? null)
const preview = ref("")
const tags = ref<string[]>(props.product ? props.product.tags.map((tag) => tag.name) : [])
const tagDraft = ref("")
const tagError = ref("")
const confirmedRows = ref<FactRow[]>(rowsFor("confirmed"))
const forbiddenRows = ref<FactRow[]>(rowsFor("forbidden"))
const whiteConfirmed = ref(false)

const errors = reactive({
  name: "",
  description: "",
  image: "",
  tags: "",
  white: "",
})

const busy = ref(false)
const importing = ref(false)
const formError = ref("")
const imageImportError = ref("")
const formErrorEl = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)

const MAX_IMAGE_BYTES = 10 * 1024 * 1024

watch(
  imageAssetId,
  (value) => {
    if (value) void assets.ensure(value)
  },
  { immediate: true },
)

watch(
  () => (imageAssetId.value ? assets.urls[imageAssetId.value] || "" : ""),
  (url) => {
    if (url) preview.value = url
  },
  { immediate: true },
)

const assetError = computed(() => (imageAssetId.value ? assets.errors[imageAssetId.value] || "" : ""))
const displayImageError = computed(() => imageImportError.value || assetError.value)
const imageMeta = computed(() => {
  if (!imageInfo.value) return ""
  return [
    formatMime(imageInfo.value.mime),
    formatDimensions(imageInfo.value.width, imageInfo.value.height),
    formatBytes(imageInfo.value.size),
  ].join(" · ")
})

function clearError(key: keyof typeof errors): void {
  errors[key] = ""
  if (key === "tags") tagError.value = ""
}

function pickFile(): void {
  fileInput.value?.click()
}

function readFileAsDataURL(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      if (typeof reader.result === "string") resolve(reader.result)
      else reject(new Error("图片读取失败。"))
    }
    reader.onerror = () => reject(new Error("无法读取图片文件。"))
    reader.readAsDataURL(file)
  })
}

async function onFileChange(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ""
  if (!file) return
  imageImportError.value = ""
  if (file.size > MAX_IMAGE_BYTES) {
    imageImportError.value = "图片不能超过 10 MB。"
    return
  }
  importing.value = true
  try {
    const dataURL = await readFileAsDataURL(file)
    const asset = await api.assetImportImage(dataURL)
    assets.seed(asset.id, dataURL)
    imageAssetId.value = asset.id
    imageInfo.value = asset
    preview.value = dataURL
    whiteConfirmed.value = false
    errors.image = ""
  } catch (error) {
    imageImportError.value = errorMessage(error, "图片导入失败。")
  } finally {
    importing.value = false
  }
}

function removeImage(): void {
  imageAssetId.value = ""
  imageInfo.value = null
  preview.value = ""
  imageImportError.value = ""
  whiteConfirmed.value = false
}

function addTagsFrom(raw: string): void {
  tagError.value = ""
  for (const piece of raw.split(/[,，]/)) {
    const value = piece.trim().replace(/\s+/g, " ")
    if (!value) continue
    if (Array.from(value).length > 24) {
      tagError.value = "单个标签不能超过 24 个字符。"
      continue
    }
    if (tags.value.some((tag) => tag.toLowerCase() === value.toLowerCase())) continue
    if (tags.value.length >= 20) {
      tagError.value = "产品标签最多 20 个。"
      break
    }
    tags.value.push(value)
    errors.tags = ""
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

function removeTag(index: number): void {
  tags.value.splice(index, 1)
}

function addRow(kind: FactKind): void {
  if (kind === "confirmed") confirmedRows.value.push(createRow())
  else forbiddenRows.value.push(createRow())
}

function removeRow(kind: FactKind, index: number): void {
  if (kind === "confirmed") confirmedRows.value.splice(index, 1)
  else forbiddenRows.value.splice(index, 1)
}

function focusFirstInvalid(): void {
  void nextTick(() => {
    const id = errors.name
      ? "product-name"
      : errors.image
        ? "product-image-trigger"
        : errors.tags
          ? "product-tags"
          : errors.white
            ? "product-white-confirm"
            : ""
    if (id) document.getElementById(id)?.focus()
  })
}

function validate(): boolean {
  errors.name = ""
  errors.description = ""
  errors.image = ""
  errors.tags = ""
  errors.white = ""
  let ok = true
  if (!name.value.trim()) {
    errors.name = "请填写产品名称。"
    ok = false
  } else if (Array.from(name.value.trim()).length > 80) {
    errors.name = "产品名称不能超过 80 个字符。"
    ok = false
  }
  if (!imageAssetId.value) {
    errors.image = "请先选择产品白底图。"
    ok = false
  }
  if (tags.value.length === 0) {
    errors.tags = "请至少添加一个产品标签。"
    ok = false
  }
  if (imageAssetId.value && !whiteConfirmed.value) {
    errors.white = "请先确认产品图片为白底图。"
    ok = false
  }
  if (Array.from(description.value.trim()).length > 2000) {
    errors.description = "产品说明不能超过 2000 个字符。"
    ok = false
  }
  if (!ok) focusFirstInvalid()
  return ok
}

async function submit(): Promise<void> {
  if (busy.value || importing.value) return
  formError.value = ""
  if (tagDraft.value.trim()) commitTag()
  if (!validate()) return

  const facts: ProductFactInput[] = []
  for (const row of confirmedRows.value) {
    const text = row.text.trim()
    if (!text) continue
    const fact: ProductFactInput = { kind: "confirmed", text }
    if (row.id) fact.id = row.id
    facts.push(fact)
  }
  for (const row of forbiddenRows.value) {
    const text = row.text.trim()
    if (!text) continue
    const fact: ProductFactInput = { kind: "forbidden", text }
    if (row.id) fact.id = row.id
    facts.push(fact)
  }

  const payload: ProductInput = {
    name: name.value.trim(),
    description: description.value.trim(),
    imageAssetId: imageAssetId.value,
    tags: [...tags.value],
    facts,
  }
  if (props.product?.id) payload.id = props.product.id

  busy.value = true
  try {
    const saved = await products.save(payload)
    emit("saved", saved)
  } catch (error) {
    formError.value = errorMessage(error, "保存产品失败。")
    await nextTick()
    formErrorEl.value?.focus({ preventScroll: true })
    formErrorEl.value?.scrollIntoView?.({ block: "nearest" })
  } finally {
    busy.value = false
  }
}

function requestClose(): void {
  if (busy.value) return
  emit("close")
}
</script>

<template>
  <AppModal :title="isEdit ? '编辑产品' : '新增产品'" :wide="true" :locked="busy" @close="requestClose">
    <form id="product-form" class="product-form" novalidate @submit.prevent="submit">
      <p class="form-lead">白底图、名称和至少一个标签为必填项。已确认卖点仅填写可核实的信息。</p>

      <div v-if="formError" ref="formErrorEl" class="notice rose form-alert" role="alert" tabindex="-1">
        {{ formError }}
      </div>

      <div class="field image-field">
        <strong class="field-label">产品白底图 <span class="req" aria-hidden="true">*</span></strong>

        <div v-if="preview" class="image-preview-row">
          <img class="form-preview" :src="preview" alt="产品白底图预览" />
          <div class="grow image-preview-side">
            <span v-if="imageMeta" class="badge neutral">{{ imageMeta }}</span>
            <small>图片仅供外观参考。</small>
            <div class="row wrap">
              <button
                type="button"
                class="btn"
                aria-label="更换产品白底图"
                :disabled="importing"
                @click="pickFile"
              >
                <ImagePlus :size="16" aria-hidden="true" />更换图片
              </button>
              <button
                type="button"
                class="btn"
                aria-label="移除产品白底图"
                :disabled="importing || busy"
                @click="removeImage"
              >
                <X :size="16" aria-hidden="true" />移除
              </button>
            </div>
          </div>
        </div>

        <div v-else-if="imageAssetId && !displayImageError" class="upload image-loading" role="status">
          正在加载产品图片…
        </div>

        <button
          v-else
          id="product-image-trigger"
          type="button"
          class="upload upload-btn"
          aria-label="选择产品白底图"
          :disabled="importing"
          @click="pickFile"
        >
          <ImagePlus :size="26" aria-hidden="true" />
          <span class="upload-title">{{ importing ? "正在导入图片…" : "选择产品白底图" }} <span class="req" aria-hidden="true">*</span></span>
          <small>JPG、PNG 或 WebP，至少 200 × 200 像素，不超过 10 MB</small>
        </button>

        <input
          ref="fileInput"
          class="sr-only"
          type="file"
          accept="image/png,image/jpeg,image/webp"
          aria-label="选择产品白底图文件"
          tabindex="-1"
          @change="onFileChange"
        />

        <p v-if="importing" class="field-hint" role="status">正在校验并导入图片…</p>
        <p v-if="displayImageError" class="field-error" role="alert">{{ displayImageError }}</p>
        <p v-if="errors.image" class="field-error" role="alert">{{ errors.image }}</p>

        <label class="check-row" for="product-white-confirm">
          <input id="product-white-confirm" v-model="whiteConfirmed" type="checkbox" @change="clearError('white')" />
          <span>我确认这张图片为白底商品图</span>
        </label>
        <p v-if="errors.white" class="field-error" role="alert">{{ errors.white }}</p>
      </div>

      <div class="grid form-two-col">
        <div class="field">
          <label class="field-label" for="product-name">产品名称 <span class="req" aria-hidden="true">*</span></label>
          <input
            id="product-name"
            v-model="name"
            class="input"
            type="text"
            maxlength="80"
            autocomplete="off"
            autofocus
            placeholder="输入产品名称"
            aria-label="产品名称"
            :aria-invalid="Boolean(errors.name)"
            @input="clearError('name')"
          />
          <p v-if="errors.name" class="field-error" role="alert">{{ errors.name }}</p>
        </div>

        <div class="field">
          <label class="field-label" for="product-tags">产品标签 <span class="req" aria-hidden="true">*</span></label>
          <div class="tag-editor" :class="{ invalid: Boolean(errors.tags) }">
            <span v-for="(tag, index) in tags" :key="tag" class="chip neutral tag-chip">
              {{ tag }}
              <button
                type="button"
                class="tag-remove"
                :aria-label="'移除标签 ' + tag"
                @click="removeTag(index)"
              >
                <X :size="12" aria-hidden="true" />
              </button>
            </span>
            <input
              id="product-tags"
              class="tag-input"
              :value="tagDraft"
              type="text"
              autocomplete="off"
              placeholder="输入后按回车或逗号添加"
              aria-label="添加产品标签"
              :aria-invalid="Boolean(errors.tags)"
              @input="onTagInput"
              @keydown="onTagKeydown"
              @blur="commitTag"
            />
          </div>
          <p class="field-hint">可添加多个标签，按回车或逗号确认。</p>
          <p v-if="tagError" class="field-error" role="alert">{{ tagError }}</p>
          <p v-if="errors.tags" class="field-error" role="alert">{{ errors.tags }}</p>
        </div>
      </div>

      <div class="field">
        <label class="field-label" for="product-description">产品说明</label>
        <textarea
          id="product-description"
          v-model="description"
          class="textarea"
          rows="3"
          maxlength="2000"
          placeholder="描述使用场景（选填）"
          aria-label="产品说明"
          :aria-invalid="Boolean(errors.description)"
          @input="clearError('description')"
        ></textarea>
        <p v-if="errors.description" class="field-error" role="alert">{{ errors.description }}</p>
      </div>

      <div class="grid facts-grid">
        <section class="field" aria-label="已确认卖点">
          <strong class="field-label">已确认卖点</strong>
          <div class="fact-rows">
            <div v-for="(row, index) in confirmedRows" :key="row.key" class="fact-row">
              <input
                v-model="row.text"
                class="input"
                type="text"
                maxlength="300"
                placeholder="仅填写可核实的信息（选填）"
                :aria-label="'已确认卖点 ' + (index + 1)"
              />
              <button
                type="button"
                class="tool danger-tool"
                :aria-label="'删除已确认卖点 ' + (index + 1)"
                @click="removeRow('confirmed', index)"
              >
                <X :size="16" aria-hidden="true" />
              </button>
            </div>
          </div>
          <button type="button" class="link add-row" aria-label="添加已确认卖点" @click="addRow('confirmed')">
            <Plus :size="14" aria-hidden="true" />添加已确认卖点
          </button>
        </section>

        <section class="field" aria-label="禁用说法">
          <strong class="field-label">禁用说法</strong>
          <div class="fact-rows">
            <div v-for="(row, index) in forbiddenRows" :key="row.key" class="fact-row">
              <input
                v-model="row.text"
                class="input"
                type="text"
                maxlength="300"
                placeholder="避免出现的功效、参数或宣传语（选填）"
                :aria-label="'禁用说法 ' + (index + 1)"
              />
              <button
                type="button"
                class="tool danger-tool"
                :aria-label="'删除禁用说法 ' + (index + 1)"
                @click="removeRow('forbidden', index)"
              >
                <X :size="16" aria-hidden="true" />
              </button>
            </div>
          </div>
          <button type="button" class="link add-row" aria-label="添加禁用说法" @click="addRow('forbidden')">
            <Plus :size="14" aria-hidden="true" />添加禁用说法
          </button>
        </section>
      </div>

      <button type="submit" class="sr-only" aria-label="提交产品表单" tabindex="-1">提交</button>
    </form>

    <template #footer>
      <button type="button" class="btn" :disabled="busy" aria-label="取消保存产品" @click="requestClose">取消</button>
      <button
        type="button"
        class="btn primary"
        :disabled="busy || importing"
        aria-label="保存产品"
        @click="submit"
      >
        {{ busy ? "正在保存…" : "保存产品" }}
      </button>
    </template>
  </AppModal>
</template>
