<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import AppModal from "./AppModal.vue"
import { api, errorMessage } from "../services/api"
import { useStudioStore } from "../stores/studio"
import type { CreativeVersionView, IterationDirection } from "../types"

const props = defineProps<{ creative: CreativeVersionView; actionsDisabled?: boolean }>()
const emit = defineEmits<{ (e: "close"): void }>()

const studio = useStudioStore()
const directions = ref<IterationDirection[]>([])
const loading = ref(true)
const loadError = ref("")
const direction = ref("")
const instruction = ref("")
const submitting = ref(false)
const submitError = ref("")

const title = computed(() => props.creative.outline.title || "未命名创意")
const selectedDirection = computed(() => directions.value.find((item) => item.code === direction.value) || null)

function pickDirection(item: IterationDirection): void {
  direction.value = item.code
  instruction.value = item.instruction || ""
  submitError.value = ""
}

async function loadDirections(): Promise<void> {
  loading.value = true
  loadError.value = ""
  try {
    const list = await api.studioIterationDirections()
    directions.value = Array.isArray(list) ? list : []
    if (directions.value.length > 0 && !directions.value.some((item) => item.code === direction.value)) {
      pickDirection(directions.value[0])
    }
  } catch (cause) {
    loadError.value = errorMessage(cause, "无法读取迭代方向。")
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void loadDirections()
})

async function submit(): Promise<void> {
  if (submitting.value || props.actionsDisabled) return
  submitError.value = ""
  if (!direction.value) {
    submitError.value = "请选择一个调整方向。"
    return
  }
  if (!instruction.value.trim()) {
    submitError.value =
      direction.value === "custom" ? "选择「自定义调整」时必须填写调整要求。" : "请填写调整要求。"
    return
  }
  submitting.value = true
  try {
    await studio.iterateCreative(props.creative.id, direction.value, instruction.value.trim())
    emit("close")
  } catch (cause) {
    submitError.value = errorMessage(cause, "提交继续优化失败。")
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <AppModal title="继续优化" :wide="true" :locked="submitting" @close="emit('close')">
    <div class="stack iterate-modal">
      <div class="iterate-current">
        <small>当前创意</small>
        <b>{{ title }} · V{{ creative.versionNo }}</b>
        <small>将沿用当前会话，异步生成一个新版本；新版本的父版本是这条创意。</small>
      </div>

      <div v-if="submitError" class="notice rose" role="alert">{{ submitError }}</div>
      <div v-if="loadError" class="notice rose" role="alert">
        <span class="grow">{{ loadError }}</span>
        <button type="button" class="link" aria-label="重试读取迭代方向" @click="loadDirections">重试</button>
      </div>

      <div v-if="loading" class="state-inline" role="status">正在读取迭代方向…</div>
      <fieldset v-else-if="directions.length" class="iterate-directions">
        <legend>选择调整方向</legend>
        <label
          v-for="item in directions"
          :key="item.code"
          class="iterate-direction"
          :class="{ active: direction === item.code }"
        >
          <input
            type="radio"
            name="iteration-direction"
            :value="item.code"
            :checked="direction === item.code"
            :aria-label="'迭代方向：' + item.label"
            @change="pickDirection(item)"
          />
          <span class="grow">
            <b>{{ item.label }}</b>
            <small>{{ item.code === "custom" ? "自行填写调整要求" : item.instruction }}</small>
          </span>
        </label>
      </fieldset>

      <div v-if="directions.length" class="field">
        <label class="field-label" for="iteration-instruction">调整要求（可编辑）</label>
        <textarea
          id="iteration-instruction"
          v-model="instruction"
          class="textarea"
          rows="5"
          aria-label="调整要求"
          :placeholder="direction === 'custom' ? '请填写自定义调整要求（必填）' : '将按所选方向预填，可在提交前修改'"
        ></textarea>
        <p v-if="direction === 'custom'" class="field-hint">自定义调整必须填写非空的调整要求。</p>
        <p v-else-if="selectedDirection" class="field-hint">预填自「{{ selectedDirection.label }}」，可自由修改。</p>
      </div>
    </div>

    <template #footer>
      <button type="button" class="btn" :disabled="submitting" aria-label="取消继续优化" @click="emit('close')">取消</button>
      <button
        type="button"
        class="btn primary"
        :disabled="submitting || loading || !directions.length || actionsDisabled"
        aria-label="确认继续优化"
        @click="submit"
      >
        {{ submitting ? "正在提交…" : "确认继续优化" }}
      </button>
    </template>
  </AppModal>
</template>
