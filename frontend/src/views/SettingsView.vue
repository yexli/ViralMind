<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from "vue"
import type { Component } from "vue"
import { useRoute, useRouter } from "vue-router"
import { Bot, ListChecks, RefreshCw } from "@lucide/vue"
import PageHead from "../components/PageHead.vue"
import { errorMessage } from "../services/api"
import { useHealthStore } from "../stores/health"
import { useSettingsStore } from "../stores/settings"
import { useUiStore } from "../stores/ui"
import type { AppSettings } from "../types"
import { MODE_OPTIONS, QUANTITY_OPTIONS, SCOPE_OPTIONS, STRENGTH_OPTIONS } from "../utils/labels"

type SettingsTab = "models" | "defaults" | "tasks" | "data"

interface StubMeta {
  icon: Component
  title: string
  description: string
  note: string
}

const tabDefs: { id: SettingsTab; label: string }[] = [
  { id: "models", label: "模型管理" },
  { id: "defaults", label: "创作默认项" },
  { id: "tasks", label: "知识任务" },
  { id: "data", label: "数据安全" },
]

type StubTab = Exclude<SettingsTab, "data" | "defaults">

const stubMeta: Record<StubTab, StubMeta> = {
  models: {
    icon: Bot,
    title: "模型管理",
    description: "模型连接、能力检测与角色分配尚未接入。",
    note: "后续可在这里添加对话、向量、视觉与重排模型，并检测它们的可用能力。",
  },
  tasks: {
    icon: ListChecks,
    title: "知识任务",
    description: "全文索引、向量索引与分析任务的进度、失败原因和重试尚未接入。",
    note: "后续可在这里查看索引与知识任务的运行状态。",
  },
}

const route = useRoute()
const router = useRouter()
const health = useHealthStore()
const settings = useSettingsStore()
const ui = useUiStore()

const defaultsDraft = reactive<AppSettings>({ ...settings.current })
const defaultsError = ref("")

const activeTab = computed<SettingsTab>(() => {
  const value = route.query.tab
  return tabDefs.some((tab) => tab.id === value) ? (value as SettingsTab) : "models"
})

const currentStub = computed<StubMeta | null>(() => {
  const tab = activeTab.value
  if (tab === "data" || tab === "defaults") return null
  return stubMeta[tab]
})

watch(
  () => settings.values,
  (values) => {
    if (values) Object.assign(defaultsDraft, values)
  },
  { deep: true, immediate: true },
)

async function saveDefaults(): Promise<void> {
  defaultsError.value = ""
  try {
    await settings.save({ ...defaultsDraft, defaultQuantity: Number(defaultsDraft.defaultQuantity) })
    ui.notify("创作默认项已保存。", "success")
  } catch (error) {
    defaultsError.value = errorMessage(error, "保存创作默认项失败。")
  }
}

function resetDefaultsDraft(): void {
  defaultsError.value = ""
  Object.assign(defaultsDraft, settings.current)
}

function selectTab(id: SettingsTab): void {
  void router.replace({ path: "/settings", query: { tab: id } })
}

onMounted(() => {
  if (!health.loaded && !health.loading) void health.load()
  if (activeTab.value === "defaults" && !settings.loaded && !settings.loading) void settings.load()
})

watch(activeTab, (tab) => {
  if (tab === "data" && !health.loaded && !health.loading) void health.load()
  if (tab === "defaults" && !settings.loaded && !settings.loading) void settings.load()
})
</script>

<template>
  <div class="page settings-page">
    <PageHead title="系统设置" subtitle="管理模型连接、创作偏好和本机数据。" />

    <div class="tabs" role="tablist" aria-label="系统设置页签">
      <button
        v-for="tab in tabDefs"
        :id="'settings-tab-' + tab.id"
        :key="tab.id"
        type="button"
        role="tab"
        class="tab"
        :class="{ active: activeTab === tab.id }"
        :aria-selected="activeTab === tab.id"
        :aria-controls="'settings-panel-' + tab.id"
        :aria-label="tab.label"
        @click="selectTab(tab.id)"
      >
        {{ tab.label }}
      </button>
    </div>

    <section
      :id="'settings-panel-' + activeTab"
      class="settings-panel"
      role="tabpanel"
      :aria-labelledby="'settings-tab-' + activeTab"
      tabindex="0"
    >
      <div v-if="activeTab === 'data'" class="stack">
        <section class="panel" aria-label="本机数据与服务">
          <div class="between wrap">
            <div>
              <h3>本机数据与服务</h3>
              <p>以下信息来自本地服务的真实状态。</p>
            </div>
            <button
              type="button"
              class="btn"
              :disabled="health.loading"
              aria-label="刷新本地服务状态"
              @click="health.load()"
            >
              <RefreshCw :size="15" :class="{ spin: health.loading }" aria-hidden="true" />
              {{ health.loading ? "刷新中…" : "刷新" }}
            </button>
          </div>
          <div class="hr"></div>

          <div v-if="health.loading && !health.info" class="state-inline" role="status">正在读取本地服务状态…</div>

          <div v-else-if="health.error" class="notice rose" role="alert">
            <span>{{ health.error }}</span>
            <button type="button" class="link" aria-label="重试读取本地服务状态" @click="health.load()">重试</button>
          </div>

          <dl v-else-if="health.info" class="kv-list">
            <div class="line">
              <dt>软件版本</dt>
              <dd>{{ health.info.version || "—" }}</dd>
            </div>
            <div class="line">
              <dt>数据目录</dt>
              <dd class="path-value">{{ health.info.dataDir || "—" }}</dd>
            </div>
            <div class="line">
              <dt>数据库结构版本</dt>
              <dd>{{ health.info.schemaVersion }}</dd>
            </div>
            <div class="line">
              <dt>本地服务状态</dt>
              <dd class="row kv-status">
                <span class="dot" :class="health.tone" aria-hidden="true"></span>{{ health.serviceText }}
              </dd>
            </div>
          </dl>

          <p v-if="health.info?.error" class="notice amber mt" role="alert">{{ health.info.error }}</p>
        </section>

        <section class="panel" aria-label="数据安全">
          <div class="row wrap">
            <h3>数据安全</h3>
            <span class="badge amber">尚未接入</span>
          </div>
          <p>备份、恢复、导出与图片上传授权尚未接入。</p>
        </section>
      </div>

      <div v-else-if="activeTab === 'defaults'" class="stack">
        <div v-if="settings.error && !settings.loaded" class="notice rose" role="alert">
          <span>{{ settings.error }}</span>
          <button type="button" class="link" aria-label="重试读取创作默认项" @click="settings.load(true)">重试</button>
        </div>
        <div v-else-if="!settings.loaded" class="panel state-panel" role="status" aria-live="polite">
          正在读取创作默认项…
        </div>
        <section v-else class="panel defaults-panel" aria-label="创作默认项">
          <div class="between wrap">
            <div>
              <h3>新建创意</h3>
              <p>以下默认值只影响之后的新会话，不改写历史结果。</p>
            </div>
            <span class="badge neutral">已同步设置</span>
          </div>
          <div class="hr"></div>

          <div class="grid defaults-grid">
            <label class="field" for="default-mode">
              <strong>工作模式</strong>
              <select id="default-mode" v-model="defaultsDraft.defaultMode" class="input" aria-label="默认工作模式">
                <option v-for="option in MODE_OPTIONS" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </select>
            </label>
            <label class="field" for="default-scope">
              <strong>默认知识范围</strong>
              <select id="default-scope" v-model="defaultsDraft.defaultScope" class="input" aria-label="默认知识范围">
                <option v-for="option in SCOPE_OPTIONS" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </select>
            </label>
            <label class="field" for="default-strength">
              <strong>创新强度</strong>
              <select id="default-strength" v-model="defaultsDraft.defaultStrength" class="input" aria-label="默认创新强度">
                <option v-for="option in STRENGTH_OPTIONS" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </select>
            </label>
            <label class="field" for="default-quantity">
              <strong>一次生成数量</strong>
              <select id="default-quantity" v-model.number="defaultsDraft.defaultQuantity" class="input" aria-label="默认一次生成数量">
                <option v-for="option in QUANTITY_OPTIONS" :key="option" :value="option">{{ option }} 条</option>
              </select>
            </label>
          </div>

          <div class="defaults-toggles">
            <label class="check-row" for="default-auto-analyze">
              <input id="default-auto-analyze" v-model="defaultsDraft.autoAnalyze" type="checkbox" />
              <span><b>录入后自动分析</b><small>关闭后只落原文与本地关键词索引。</small></span>
            </label>
            <label class="check-row" for="default-auto-wiki">
              <input id="default-auto-wiki" v-model="defaultsDraft.autoWiki" type="checkbox" />
              <span><b>自动归纳创作经验</b><small>仅从有证据的有效案例中提炼。</small></span>
            </label>
            <label class="check-row" for="default-vision">
              <input id="default-vision" v-model="defaultsDraft.visionUploadEnabled" type="checkbox" />
              <span><b>允许图片理解上传</b><small>启用后才可将选中的产品图发送至视觉模型。</small></span>
            </label>
          </div>

          <div v-if="defaultsError" class="notice rose" role="alert">{{ defaultsError }}</div>

          <div class="row wrap defaults-actions">
            <button
              type="button"
              class="btn"
              aria-label="重置创作默认项"
              :disabled="settings.saving"
              @click="resetDefaultsDraft"
            >
              重置
            </button>
            <button
              type="button"
              class="btn primary"
              aria-label="保存创作默认项"
              :disabled="settings.saving"
              @click="saveDefaults"
            >
              {{ settings.saving ? "正在保存…" : "保存默认项" }}
            </button>
          </div>
        </section>
      </div>

      <section v-else-if="currentStub" class="panel stub-panel">
        <div class="row stub-head">
          <span class="mark violet" aria-hidden="true">
            <component :is="currentStub.icon" :size="20" />
          </span>
          <div class="grow">
            <div class="row wrap">
              <h2>{{ currentStub.title }}</h2>
              <span class="badge amber">尚未接入</span>
            </div>
            <p>{{ currentStub.description }}</p>
          </div>
        </div>
        <div class="hr"></div>
        <p class="sub">{{ currentStub.note }}</p>
      </section>
    </section>
  </div>
</template>
