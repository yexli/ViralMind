<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import AppModal from "./AppModal.vue"
import EmptyState from "./EmptyState.vue"
import { api, errorMessage } from "../services/api"
import { useStudioStore } from "../stores/studio"
import type { CaseListItem, PinInput, SessionPinView, WikiListItem } from "../types"
import { emptyCaseFilter, wikiStateLabel, wikiStateTone } from "../utils/knowledge"

const props = defineProps<{ productId: string; currentPins: SessionPinView[] }>()
const emit = defineEmits<{ (e: "close"): void; (e: "saved"): void }>()

const studio = useStudioStore()
const activeKind = ref<"case" | "wiki">("case")
const cases = ref<CaseListItem[]>([])
const wiki = ref<WikiListItem[]>([])
const loading = ref(true)
const error = ref("")
const saving = ref(false)
const selectedKeys = ref<string[]>(props.currentPins.map((pin) => pinKey(pin.sourceKind, pin.sourceId)))

function pinKey(kind: string, id: string): string {
  return kind + ":" + id
}

function parseKey(key: string): PinInput {
  const index = key.indexOf(":")
  return { sourceKind: key.slice(0, index), sourceId: key.slice(index + 1) }
}

function isSelected(kind: string, id: string): boolean {
  return selectedKeys.value.includes(pinKey(kind, id))
}

function toggle(kind: string, id: string): void {
  const key = pinKey(kind, id)
  if (selectedKeys.value.includes(key)) selectedKeys.value = selectedKeys.value.filter((item) => item !== key)
  else selectedKeys.value = [...selectedKeys.value, key]
}

const selectionCount = computed(() => selectedKeys.value.length)
const overLimit = computed(() => selectionCount.value > 6)

async function load(): Promise<void> {
  loading.value = true
  error.value = ""
  try {
    const filter = emptyCaseFilter("")
    filter.productId = props.productId
    const [caseList, wikiList] = await Promise.all([
      api.caseList(filter),
      api.wikiList({ productId: props.productId, state: "ready", limit: 100, offset: 0 }),
    ])
    cases.value = caseList
    wiki.value = wikiList
  } catch (cause) {
    error.value = errorMessage(cause, "无法读取可指定的参考。")
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
})

async function save(): Promise<void> {
  if (saving.value || studio.pinsBusy) return
  saving.value = true
  error.value = ""
  try {
    await studio.setPins(selectedKeys.value.map(parseKey))
    emit("saved")
  } catch (cause) {
    error.value = errorMessage(cause, "保存指定参考失败。")
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AppModal title="指定参考" :wide="true" :locked="saving" @close="emit('close')">
    <div class="stack pin-picker">
      <div class="notice">
        指定参考会以 manual（手动指定）角色带入本会话之后的每一轮；本轮是否实际采用，要看「本轮参考」里的「已采用」。
        仅可选择当前产品的案例与状态为 ready 的创作经验，最多 6 条。
      </div>

      <div v-if="error" class="notice rose" role="alert">{{ error }}</div>

      <div class="tabs" role="tablist" aria-label="指定参考类型">
        <button
          type="button"
          role="tab"
          class="tab"
          :class="{ active: activeKind === 'case' }"
          :aria-selected="activeKind === 'case'"
          aria-label="指定案例参考"
          @click="activeKind = 'case'"
        >
          原始案例 {{ cases.length }}
        </button>
        <button
          type="button"
          role="tab"
          class="tab"
          :class="{ active: activeKind === 'wiki' }"
          :aria-selected="activeKind === 'wiki'"
          aria-label="指定创作经验参考"
          @click="activeKind = 'wiki'"
        >
          可用创作经验 {{ wiki.length }}
        </button>
      </div>

      <div v-if="loading" class="state-inline" role="status">正在读取可指定的参考…</div>

      <template v-else>
        <template v-if="activeKind === 'case'">
          <div v-if="cases.length === 0" class="state-inline">
            这个产品还没有可指定的原始案例。
          </div>
          <label v-for="item in cases" :key="item.id" class="pin-option">
            <input
              type="checkbox"
              :checked="isSelected('case', item.id)"
              :aria-label="'选择案例：' + (item.title || '未命名案例')"
              @change="toggle('case', item.id)"
            />
            <span class="grow pin-option-copy">
              <b>{{ item.title || "未命名案例" }}</b>
              <small>修订 v{{ item.revision }} · {{ item.rawPreview || "（无原文摘要）" }}</small>
            </span>
            <span class="badge neutral">案例</span>
          </label>
        </template>

        <template v-else>
          <div v-if="wiki.length === 0" class="state-inline">
            这个产品还没有状态为「有效（ready）」的创作经验。
          </div>
          <label v-for="item in wiki" :key="item.id" class="pin-option">
            <input
              type="checkbox"
              :checked="isSelected('wiki', item.id)"
              :aria-label="'选择创作经验：' + (item.title || '未命名经验')"
              @change="toggle('wiki', item.id)"
            />
            <span class="grow pin-option-copy">
              <b>{{ item.title || "未命名经验" }}</b>
              <small>修订 v{{ item.currentRevision }} · {{ item.categoryLabel }} · {{ item.method }}</small>
            </span>
            <span class="badge" :class="wikiStateTone(item.state)">{{ wikiStateLabel(item.state) }}</span>
          </label>
        </template>
      </template>

      <p v-if="overLimit" class="notice amber" role="alert">指定参考最多 6 条，请先取消一些选择。</p>
      <p class="sub">已选择 {{ selectionCount }} / 6 条。保存时会整体替换本会话的指定参考列表。</p>
    </div>

    <template #footer>
      <button type="button" class="btn" :disabled="saving" aria-label="取消指定参考" @click="emit('close')">取消</button>
      <button
        type="button"
        class="btn primary"
        :disabled="saving || loading || overLimit || studio.pinsBusy"
        aria-label="保存指定参考"
        @click="save"
      >
        {{ saving ? "正在保存…" : "保存指定参考" }}
      </button>
    </template>
  </AppModal>
</template>
