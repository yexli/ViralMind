<script setup lang="ts">
import { computed, onMounted, ref } from "vue"
import { Bot, Plus, RefreshCw } from "@lucide/vue"
import AppModal from "../AppModal.vue"
import EmptyState from "../EmptyState.vue"
import ModelFormModal from "./ModelFormModal.vue"
import ModelReportView from "./ModelTestReport.vue"
import { api, errorMessage } from "../../services/api"
import { useUiStore } from "../../stores/ui"
import type {
  EmbeddingGeneration,
  EmbeddingSwitchResult,
  ModelAssignments,
  ModelProfile,
  ModelTestReport,
} from "../../types"
import {
  CAPABILITY_LABELS,
  MODEL_ROLE_CAPABILITY,
  MODEL_ROLE_LABELS,
  MODEL_ROLE_ORDER,
  generationStateLabel,
  generationStateTone,
  roleLabels,
} from "../../utils/knowledge"
import { formatDateTime } from "../../utils/format"

type ModelRole = (typeof MODEL_ROLE_ORDER)[number]

const ui = useUiStore()

const models = ref<ModelProfile[]>([])
const assignments = ref<ModelAssignments | null>(null)
const generations = ref<EmbeddingGeneration[]>([])
const loading = ref(true)
const loaded = ref(false)
const loadError = ref("")
const assignmentsError = ref("")
const generationsError = ref("")
const generationsLoading = ref(false)

const formOpen = ref(false)
const editingProfile = ref<ModelProfile | null>(null)
const deleteTarget = ref<ModelProfile | null>(null)
const deleteError = ref("")
const deleting = ref(false)
const verifyReports = ref<Record<string, ModelTestReport>>({})
const verifyingId = ref<string | null>(null)
const assigningKey = ref<string | null>(null)
const actionError = ref("")
const actionNotice = ref("")
const embeddingNotice = ref<EmbeddingSwitchResult | null>(null)

let loadSeq = 0

const roleSummary = computed(() => {
  return MODEL_ROLE_ORDER.map((role) => {
    const profileId = assignments.value ? assignments.value[role] || "" : ""
    const profile = models.value.find((item) => item.id === profileId)
    return {
      role,
      label: MODEL_ROLE_LABELS[role],
      profileId,
      name: profileId ? profile?.displayName || "未知模型" : "未分配",
    }
  })
})

async function loadAssignments(): Promise<void> {
  try {
    assignments.value = await api.modelAssignments()
    assignmentsError.value = ""
  } catch (cause) {
    assignmentsError.value = errorMessage(cause, "无法读取模型角色分配。")
  }
}

async function loadGenerations(): Promise<void> {
  generationsLoading.value = true
  try {
    generations.value = await api.embeddingGenerations()
    generationsError.value = ""
  } catch (cause) {
    generationsError.value = errorMessage(cause, "无法读取向量索引代际。")
  } finally {
    generationsLoading.value = false
  }
}

async function loadAll(): Promise<void> {
  const seq = ++loadSeq
  if (!loaded.value) loading.value = true
  try {
    const list = await api.modelList()
    if (seq !== loadSeq) return
    models.value = list
    loaded.value = true
    loadError.value = ""
  } catch (cause) {
    if (seq === loadSeq) loadError.value = errorMessage(cause, "无法读取模型连接。")
    return
  } finally {
    if (seq === loadSeq) loading.value = false
  }
  await Promise.all([loadAssignments(), loadGenerations()])
}

onMounted(() => {
  void loadAll()
})

function eligibleRoles(profile: ModelProfile): ModelRole[] {
  if (!profile.verifiedAt) return []
  return MODEL_ROLE_ORDER.filter((role) => Boolean(profile.capabilities?.[MODEL_ROLE_CAPABILITY[role]]))
}

function assignedRoleText(profile: ModelProfile): string {
  const labels = roleLabels(profile.assignedRoles)
  return labels.length ? labels.join("、") : "未分配角色"
}

function isAssigned(profile: ModelProfile, role: string): boolean {
  return Array.isArray(profile.assignedRoles) && profile.assignedRoles.includes(role)
}

function openCreate(): void {
  editingProfile.value = null
  formOpen.value = true
}

function openEdit(profile: ModelProfile): void {
  editingProfile.value = profile
  formOpen.value = true
}

function closeForm(): void {
  formOpen.value = false
  editingProfile.value = null
}

function onFormSaved(): void {
  void loadAll()
}

function onFormCompleted(): void {
  closeForm()
  void loadAll()
}

async function verifyProfile(profile: ModelProfile): Promise<void> {
  if (verifyingId.value) return
  verifyingId.value = profile.id
  actionError.value = ""
  try {
    const report = await api.modelVerify(profile.id)
    verifyReports.value = { ...verifyReports.value, [profile.id]: report }
    await loadAll()
  } catch (cause) {
    actionError.value = errorMessage(cause, "重新检测模型连接失败。")
  } finally {
    verifyingId.value = null
  }
}

async function assignRole(profile: ModelProfile, role: ModelRole): Promise<void> {
  if (assigningKey.value) return
  assigningKey.value = profile.id + ":" + role
  actionError.value = ""
  actionNotice.value = ""
  embeddingNotice.value = null
  try {
    const result = await api.modelAssign(role, profile.id)
    if (role === "embedding") {
      embeddingNotice.value = result
      actionNotice.value =
        result?.note ||
        (result?.status === "building"
          ? "新的向量索引正在构建，验证完成前旧索引与关键词检索保持可用。"
          : "已切换向量检索角色。")
      if (result?.status === "building") {
        actionNotice.value =
          "向量索引正在重建（代际 " + result.generation?.id + "，任务 " + (result.jobId || "—") + "）。" +
          "验证完成前旧索引与关键词检索保持可用。"
      }
    } else {
      actionNotice.value = "已分配角色：" + MODEL_ROLE_LABELS[role] + " → " + profile.displayName + "。"
    }
    await loadAll()
  } catch (cause) {
    actionError.value = errorMessage(cause, "分配模型角色失败。")
  } finally {
    assigningKey.value = null
  }
}

async function unassignRole(role: ModelRole): Promise<void> {
  if (assigningKey.value) return
  assigningKey.value = "unassign:" + role
  actionError.value = ""
  actionNotice.value = ""
  try {
    const result = await api.modelAssign(role, "")
    if (role === "embedding") {
      embeddingNotice.value = result
      actionNotice.value = result?.note || "已解除向量检索角色。"
    } else {
      actionNotice.value = "已解除角色分配：" + MODEL_ROLE_LABELS[role] + "。"
    }
    await loadAll()
  } catch (cause) {
    actionError.value = errorMessage(cause, "解除模型角色失败。")
  } finally {
    assigningKey.value = null
  }
}

function askDelete(profile: ModelProfile): void {
  deleteTarget.value = profile
  deleteError.value = ""
}

function closeDelete(): void {
  if (deleting.value) return
  deleteTarget.value = null
  deleteError.value = ""
}

async function confirmDelete(): Promise<void> {
  if (!deleteTarget.value || deleting.value) return
  deleting.value = true
  deleteError.value = ""
  const name = deleteTarget.value.displayName
  try {
    await api.modelDelete(deleteTarget.value.id)
    deleting.value = false
    deleteTarget.value = null
    ui.notify("已删除模型连接「" + name + "」。", "success")
    await loadAll()
  } catch (cause) {
    deleting.value = false
    deleteError.value = errorMessage(cause, "删除模型连接失败。")
  }
}

function retry(): void {
  void loadAll()
}

function refreshGenerations(): void {
  void loadGenerations()
}
</script>

<template>
  <div class="models-panel stack">
    <div class="between wrap">
      <div>
        <h2>模型管理</h2>
        <p>为对话、向量、视觉与重排分配已通过能力检测的模型连接。</p>
      </div>
      <button type="button" class="btn primary" aria-label="添加模型" @click="openCreate">
        <Plus :size="16" aria-hidden="true" />添加模型
      </button>
    </div>

    <div class="notice amber">
      检测会向所选服务发送合成测试内容与请求，可能产生少量费用。检测未通过时不会保存或覆盖已有配置。
    </div>

    <div v-if="actionError" class="notice rose" role="alert">{{ actionError }}</div>
    <div v-if="actionNotice" class="notice amber" role="status">{{ actionNotice }}</div>

    <div v-if="loading && !loaded" class="panel state-panel" role="status" aria-live="polite">正在读取模型连接…</div>

    <div v-else-if="loadError && !loaded" class="panel state-panel">
      <EmptyState :icon="Bot" title="模型连接读取失败" :description="loadError">
        <button type="button" class="btn primary" aria-label="重试读取模型连接" @click="retry">重试</button>
      </EmptyState>
    </div>

    <template v-else>
      <div v-if="loadError" class="notice rose" role="alert">
        <span class="grow">{{ loadError }}</span>
        <button type="button" class="link" aria-label="重试读取模型连接" @click="retry">重试</button>
      </div>

      <div v-if="models.length === 0" class="panel model-empty">
        <EmptyState
          :icon="Bot"
          title="还没有模型连接"
          description="添加模型连接并完成能力检测后，才能把模型分配给对话、向量、视觉或重排角色。"
        >
          <button type="button" class="btn primary" aria-label="添加首个模型连接" @click="openCreate">
            <Plus :size="16" aria-hidden="true" />添加模型
          </button>
        </EmptyState>
      </div>

      <div v-else class="model-list">
        <article v-for="profile in models" :key="profile.id" class="panel model-card">
          <div class="between wrap model-card-head">
            <div class="row wrap">
              <h3>{{ profile.displayName }}</h3>
              <span class="badge neutral">{{ profile.protocol }}</span>
              <span class="badge" :class="profile.verifiedAt ? 'green' : 'amber'">
                {{ profile.verifiedAt ? "已验证" : "未验证" }}
              </span>
            </div>
            <div class="row wrap">
              <button type="button" class="btn" :aria-label="'编辑模型连接：' + profile.displayName" @click="openEdit(profile)">编辑</button>
              <button
                type="button"
                class="btn"
                :aria-label="'重新检测模型连接：' + profile.displayName"
                :disabled="verifyingId === profile.id"
                @click="verifyProfile(profile)"
              >
                {{ verifyingId === profile.id ? "正在检测…" : "重新检测" }}
              </button>
              <button type="button" class="btn danger" :aria-label="'删除模型连接：' + profile.displayName" @click="askDelete(profile)">
                删除
              </button>
            </div>
          </div>

          <dl class="model-meta">
            <div class="line"><dt>服务根地址</dt><dd class="mono">{{ profile.baseUrl }}</dd></div>
            <div class="line"><dt>模型</dt><dd class="mono">{{ profile.model }}</dd></div>
            <div class="line"><dt>凭据</dt><dd class="mono">{{ profile.hasCredential ? profile.credentialMask || "••••••••" : "未保存密钥" }}</dd></div>
            <div class="line"><dt>检测时间</dt><dd>{{ profile.verifiedAt ? formatDateTime(profile.verifiedAt) : "未验证" }}</dd></div>
            <div class="line"><dt>已承担角色</dt><dd>{{ assignedRoleText(profile) }}</dd></div>
          </dl>

          <div class="row wrap capability-list">
            <span
              v-for="cap in CAPABILITY_LABELS"
              :key="cap.key"
              class="chip"
              :class="profile.capabilities?.[cap.key] ? 'green' : 'neutral'"
            >
              {{ cap.label }}
            </span>
            <span v-if="profile.dimension > 0" class="chip neutral">向量维度 {{ profile.dimension }}</span>
          </div>

          <div class="model-assign row wrap">
            <template v-if="!profile.verifiedAt">
              <span class="sub">尚未通过能力检测，不能分配角色。请先执行重新检测。</span>
            </template>
            <template v-else-if="eligibleRoles(profile).length > 0">
              <span class="sub">可分配角色：</span>
              <button
                v-for="role in eligibleRoles(profile)"
                :key="role"
                type="button"
                class="btn small-btn"
                :aria-label="'为 ' + profile.displayName + ' 分配角色：' + MODEL_ROLE_LABELS[role]"
                :disabled="assigningKey !== null || isAssigned(profile, role)"
                @click="assignRole(profile, role)"
              >
                {{ MODEL_ROLE_LABELS[role] }}{{ isAssigned(profile, role) ? "（已分配）" : "" }}
              </button>
            </template>
            <template v-else>
              <span class="sub">已通过的能力还不足以承担任何可分配角色。</span>
            </template>
          </div>

          <div v-if="verifyReports[profile.id]" class="model-report-box">
            <div class="between wrap">
              <h4>最近检测报告</h4>
            </div>
            <ModelReportView :report="verifyReports[profile.id]" />
          </div>
        </article>
      </div>

      <section class="panel role-summary-panel" aria-label="模型角色分配">
        <div class="between wrap">
          <div>
            <h3>模型角色分配</h3>
            <p>同一个模型可兼任多个角色；未分配时相关能力不可用。</p>
          </div>
          <button type="button" class="link" aria-label="刷新模型角色分配" @click="loadAssignments">刷新</button>
        </div>

        <div v-if="assignmentsError" class="notice rose" role="alert">
          <span class="grow">{{ assignmentsError }}</span>
          <button type="button" class="link" aria-label="重试读取模型角色分配" @click="loadAssignments">重试</button>
        </div>

        <div v-else-if="!assignments" class="state-inline" role="status">正在读取角色分配…</div>

        <div v-else class="role-summary-list">
          <div v-for="row in roleSummary" :key="row.role" class="line role-summary-row">
            <span class="role-name">{{ row.label }}</span>
            <span class="grow role-value">{{ row.name }}</span>
            <button
              v-if="row.profileId"
              type="button"
              class="link"
              :aria-label="'解除角色分配：' + row.label"
              :disabled="assigningKey !== null"
              @click="unassignRole(row.role)"
            >
              解除
            </button>
          </div>
        </div>
      </section>

      <section class="panel generation-panel" aria-label="向量索引代际">
        <div class="between wrap">
          <div>
            <h3>向量索引代际</h3>
            <p>切换向量模型时，新旧索引代际不会混用；新代际验证完成前旧索引保持可用。</p>
          </div>
          <button type="button" class="btn" aria-label="刷新向量索引代际" :disabled="generationsLoading" @click="refreshGenerations">
            <RefreshCw :size="14" aria-hidden="true" />{{ generationsLoading ? "读取中…" : "刷新" }}
          </button>
        </div>

        <div v-if="embeddingNotice" class="notice amber" role="status">
          <div class="stack">
            <span>
              代际 {{ embeddingNotice.generation?.id || "—" }} · 状态
              {{ generationStateLabel(embeddingNotice.generation?.state || embeddingNotice.status) }}
              <template v-if="embeddingNotice.jobId"> · 任务 {{ embeddingNotice.jobId }}</template>
            </span>
            <small v-if="embeddingNotice.note">{{ embeddingNotice.note }}</small>
          </div>
        </div>

        <div v-if="generationsError" class="notice rose" role="alert">
          <span class="grow">{{ generationsError }}</span>
          <button type="button" class="link" aria-label="重试读取向量索引代际" @click="refreshGenerations">重试</button>
        </div>

        <p v-if="!generations.length" class="inline-empty">还没有向量索引代际。</p>
        <div v-else class="generation-list">
          <div v-for="generation in generations" :key="generation.id" class="generation-row">
            <span class="badge" :class="generationStateTone(generation.state)">{{ generationStateLabel(generation.state) }}</span>
            <div class="grow">
              <b>{{ generation.model || "未知模型" }}</b>
              <small>代际 {{ generation.id }} · 维度 {{ generation.dimension }} · {{ generation.provider }}</small>
              <small v-if="generation.error" class="generation-error" role="alert">{{ generation.error }}</small>
            </div>
            <small>{{ formatDateTime(generation.updatedAt) }}</small>
          </div>
        </div>
      </section>
    </template>

    <ModelFormModal
      v-if="formOpen"
      :profile="editingProfile"
      @close="closeForm"
      @saved="onFormSaved"
      @completed="onFormCompleted"
    />

    <AppModal v-if="deleteTarget" title="移除模型连接" :locked="deleting" @close="closeDelete">
      <div class="stack">
        <p>确认移除模型连接「{{ deleteTarget.displayName }}」？密钥也会从本机凭据中删除。</p>
        <p class="sub">若该模型仍承担某个角色，后端会拒绝删除并要求先改绑或解除分配。</p>
        <div v-if="deleteError" class="notice rose" role="alert">{{ deleteError }}</div>
      </div>
      <template #footer>
        <button type="button" class="btn" :disabled="deleting" aria-label="取消删除模型连接" @click="closeDelete">取消</button>
        <button type="button" class="btn danger-solid" :disabled="deleting" aria-label="确认删除模型连接" @click="confirmDelete">
          {{ deleting ? "正在删除…" : "确认删除" }}
        </button>
      </template>
    </AppModal>
  </div>
</template>