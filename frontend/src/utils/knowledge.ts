import type { CapabilitySet, CaseFilter, WikiFilter } from "../types"

export const REVIEW_POLL_MS = 1200
export const TASK_AUTO_REFRESH_MS = 5000

export const MODEL_ROLE_ORDER = ["chat", "embedding", "vision", "rerank"] as const
export type ModelRole = (typeof MODEL_ROLE_ORDER)[number]

export const MODEL_ROLE_LABELS: Record<ModelRole, string> = {
  chat: "对话与创作",
  embedding: "向量检索",
  vision: "图片理解",
  rerank: "结果重排",
}

export const MODEL_ROLE_CAPABILITY: Record<ModelRole, keyof CapabilitySet> = {
  chat: "chat",
  embedding: "embedding",
  vision: "vision",
  rerank: "rerank",
}

export const CAPABILITY_LABELS: { key: keyof CapabilitySet; label: string }[] = [
  { key: "chat", label: "对话" },
  { key: "streaming", label: "流式" },
  { key: "tools", label: "工具" },
  { key: "vision", label: "视觉" },
  { key: "embedding", label: "向量" },
  { key: "rerank", label: "重排" },
]

export function emptyCaseFilter(query = ""): CaseFilter {
  return { query, productId: "", productTags: [], caseTags: [], status: "", limit: 100, offset: 0 }
}

export function emptyWikiFilter(query = ""): WikiFilter {
  return { category: "", state: "", query, productId: "", limit: 100, offset: 0 }
}

export function caseStatusLabel(status: string): string {
  switch (status) {
    case "pending":
      return "待分析"
    case "analyzed":
      return "已分析"
    case "failed":
      return "分析失败"
    case "stale":
      return "待更新"
    default:
      return status || "未知"
  }
}

export function caseStatusTone(status: string): string {
  switch (status) {
    case "analyzed":
      return "green"
    case "failed":
      return "rose"
    case "stale":
      return "amber"
    default:
      return "neutral"
  }
}

export function wikiStateLabel(state: string): string {
  switch (state) {
    case "ready":
      return "有效"
    case "stale":
      return "待修复"
    case "archived":
      return "已归档"
    default:
      return state || "未知"
  }
}

export function wikiStateTone(state: string): string {
  switch (state) {
    case "ready":
      return "green"
    case "stale":
      return "amber"
    case "archived":
      return "rose"
    default:
      return "neutral"
  }
}

export function confidenceLabel(kind: string): string {
  if (kind === "single_case") return "单案例观察"
  if (kind === "multi_case_observation") return "多案例观察"
  return kind || "未知"
}

export function checkStatusLabel(status: string): string {
  if (status === "passed") return "通过"
  if (status === "failed") return "失败"
  if (status === "skipped") return "跳过"
  return status || "未知"
}

export function checkStatusTone(status: string): string {
  if (status === "passed") return "green"
  if (status === "failed") return "rose"
  return "neutral"
}

export function generationStateLabel(state: string): string {
  switch (state) {
    case "building":
      return "构建中"
    case "validating":
      return "校验中"
    case "active":
      return "已启用"
    case "retired":
      return "已退役"
    case "failed":
      return "失败"
    default:
      return state || "未知"
  }
}

export function generationStateTone(state: string): string {
  if (state === "active") return "green"
  if (state === "failed") return "rose"
  if (state === "building" || state === "validating") return "amber"
  return "neutral"
}

export function roleLabels(roles: string[] | null | undefined): string[] {
  if (!Array.isArray(roles)) return []
  return roles.map((role) => MODEL_ROLE_LABELS[role as ModelRole] || role)
}