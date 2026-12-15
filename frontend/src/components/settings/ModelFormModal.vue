<script setup lang="ts">
import { computed, ref } from "vue"
import AppModal from "../AppModal.vue"
import ModelReportView from "./ModelTestReport.vue"
import { api, errorMessage } from "../../services/api"
import { useUiStore } from "../../stores/ui"
import type { ModelProfile, ModelProfileInput, ModelTestReport } from "../../types"

const props = defineProps<{ profile?: ModelProfile | null }>()
const emit = defineEmits<{ (e: "close"): void; (e: "saved"): void; (e: "completed"): void }>()

const ui = useUiStore()
const baseline = ref<ModelProfile | null>(props.profile ?? null)
const savedId = ref("")

const displayName = ref(props.profile?.displayName || "")
const protocol = ref(props.profile?.protocol || "openai")
const baseUrl = ref(props.profile?.baseUrl || "")
const model = ref(props.profile?.model || "")
const apiKey = ref("")
const allowLoopbackHttp = ref(false)

const report = ref<ModelTestReport | null>(null)
const error = ref("")
const busy = ref(false)
const completed = ref(false)

const currentId = computed(() => savedId.value || props.profile?.id || "")
const editing = computed(() => Boolean(currentId.value))
const connectionChanged = computed(() => {
  const original = baseline.value
  if (!original) return false
  return (
    protocol.value.trim() !== original.protocol ||
    baseUrl.value.trim() !== original.baseUrl ||
    model.value.trim() !== original.model
  )
})
const needsNewKey = computed(() => !editing.value || connectionChanged.value)
const submitLabel = computed(() => (busy.value ? "正在检测并保存…" : "保存并检测"))

function validateLocally(): boolean {
  if (!displayName.value.trim()) {
    error.value = "请填写显示名称。"
    return false
  }
  if (!model.value.trim()) {
    error.value = "请填写模型 ID。"
    return false
  }
  if (connectionChanged.value && !apiKey.value.trim()) {
    error.value = "服务地址、协议或模型已变更，请重新输入 API Key；旧密钥不会发送到新地址。"
    return false
  }
  if (!editing.value && !apiKey.value.trim()) {
    error.value = "请填写 API 密钥。"
    return false
  }
  return true
}

function buildInput(): ModelProfileInput {
  return {
    id: currentId.value,
    displayName: displayName.value.trim(),
    protocol: protocol.value,
    baseUrl: baseUrl.value.trim(),
    model: model.value.trim(),
    apiKey: apiKey.value.trim(),
    allowLoopbackHttp: allowLoopbackHttp.value,
  }
}

async function submit(): Promise<void> {
  if (busy.value || completed.value) return
  error.value = ""
  report.value = null
  if (!validateLocally()) return
  const input = buildInput()
  busy.value = true
  try {
    const testReport = await api.modelTest(input)
    report.value = testReport
    if (!testReport.ok) {
      return
    }

    const saved = await api.modelSave(input)
    savedId.value = saved.id
    baseline.value = saved
    emit("saved")

    const verified = await api.modelVerify(saved.id)
    report.value = verified
    if (!verified.ok) {
      error.value = "连接已保存，但能力检测未通过；尚未获得可分配能力。"
      return
    }
    apiKey.value = ""
    completed.value = true
    ui.notify("模型连接已保存并通过能力检测。", "success")
  } catch (cause) {
    error.value = errorMessage(cause, "模型连接检测或保存失败。")
  } finally {
    busy.value = false
  }
}

function requestClose(): void {
  if (!busy.value) emit("close")
}
</script>

<template>
  <AppModal :title="editing ? '编辑模型连接' : '添加模型连接'" :wide="true" :locked="busy" @close="requestClose">
    <form class="model-form stack" novalidate @submit.prevent="submit">
      <div class="notice amber">
        <span>检测会向该服务发送合成测试内容与请求，可能产生少量费用。检测未通过时不会保存、也不会覆盖已有可用配置。</span>
      </div>

      <div v-if="error" class="notice rose" role="alert">{{ error }}</div>

      <div class="grid form-two-col">
        <div class="field">
          <label class="field-label" for="model-display-name">显示名称 <span class="req" aria-hidden="true">*</span></label>
          <input id="model-display-name" v-model="displayName" class="input" type="text" maxlength="80" aria-label="模型显示名称" autocomplete="off" />
        </div>
        <div class="field">
          <label class="field-label" for="model-protocol">接口协议</label>
          <select id="model-protocol" v-model="protocol" class="input" aria-label="模型接口协议">
            <option value="openai">OpenAI 兼容</option>
            <option value="rerank">Rerank</option>
          </select>
        </div>
      </div>

      <div class="field">
        <label class="field-label" for="model-base-url">服务根地址 <span class="req" aria-hidden="true">*</span></label>
        <input id="model-base-url" v-model="baseUrl" class="input" type="url" aria-label="服务根地址" placeholder="https://api.example.com/v1" autocomplete="off" />
        <p class="field-hint">远程地址必须为 HTTPS；HTTP 仅可用于明确启用的本机回环地址。</p>
      </div>

      <div class="field">
        <label class="field-label" for="model-model">模型 ID <span class="req" aria-hidden="true">*</span></label>
        <input id="model-model" v-model="model" class="input" type="text" maxlength="200" aria-label="模型 ID" placeholder="精确的模型 ID" autocomplete="off" />
      </div>

      <div class="field">
        <label class="field-label" for="model-api-key">API 密钥</label>
        <input
          id="model-api-key"
          v-model="apiKey"
          class="input"
          type="password"
          autocomplete="new-password"
          aria-label="API 密钥"
          :placeholder="editing && !connectionChanged ? '留空则沿用已保存密钥' : '输入 API 密钥（保存后不再回显）'"
        />
        <p class="field-hint">
          密钥写入后不会回显，列表中只显示掩码。
          <template v-if="editing">当前掩码：{{ baseline?.credentialMask || "—" }}（{{ baseline?.hasCredential ? "已保存密钥" : "无可用密钥" }}）。</template>
        </p>
        <p v-if="connectionChanged" class="field-error" role="alert">
          连接参数已变化：必须重新输入 API 密钥；旧密钥不会发送到新地址。
        </p>
      </div>

      <label class="check-row" for="model-allow-loopback">
        <input id="model-allow-loopback" v-model="allowLoopbackHttp" type="checkbox" />
        <span>允许本机回环地址使用 HTTP（仅限明确启用的本机服务）</span>
      </label>

      <div v-if="report" class="stack">
        <div class="between wrap">
          <h4>检测报告</h4>
          <small v-if="!report.ok && !savedId">检测未通过，尚未保存，已有配置保持不变。</small>
        </div>
        <ModelReportView :report="report" />
      </div>

      <button type="submit" class="sr-only" aria-label="提交模型连接表单" tabindex="-1">提交</button>
    </form>

    <template #footer>
      <template v-if="completed">
        <span class="grow sub">已完成能力检测并保存，可关闭此窗口。</span>
        <button type="button" class="btn primary" aria-label="完成模型连接设置" @click="emit('completed')">完成</button>
      </template>
      <template v-else>
        <button type="button" class="btn" :disabled="busy" aria-label="取消模型连接编辑" @click="requestClose">取消</button>
        <button type="button" class="btn primary" :disabled="busy" aria-label="保存并检测模型连接" @click="submit">
          {{ submitLabel }}
        </button>
      </template>
    </template>
  </AppModal>
</template>