import type { CreativeBrief, StudioMode, StudioScope, StudioStrength } from "../types"

export interface ChoiceOption<T extends string> {
  value: T
  label: string
}

export const MODE_OPTIONS: ChoiceOption<StudioMode>[] = [
  { value: "smart", label: "智能创意" },
  { value: "quick", label: "快速创意" },
]

export const SCOPE_OPTIONS: ChoiceOption<StudioScope>[] = [
  { value: "smart", label: "智能检索" },
  { value: "current", label: "当前产品" },
  { value: "similar", label: "相似产品" },
  { value: "all", label: "全库" },
]

export const STRENGTH_OPTIONS: ChoiceOption<StudioStrength>[] = [
  { value: "smart", label: "智能判断" },
  { value: "reuse", label: "经验复用" },
  { value: "recombine", label: "创意重组" },
  { value: "breakthrough", label: "突破创新" },
]

export const QUANTITY_OPTIONS = [1, 2, 3] as const

export function modeLabel(value: string | null | undefined): string {
  return MODE_OPTIONS.find((option) => option.value === value)?.label || value || "—"
}

export function scopeLabel(value: string | null | undefined): string {
  return SCOPE_OPTIONS.find((option) => option.value === value)?.label || value || "—"
}

export function strengthLabel(value: string | null | undefined): string {
  return STRENGTH_OPTIONS.find((option) => option.value === value)?.label || value || "—"
}

export function turnStateLabel(state: string): string {
  switch (state) {
    case "queued":
      return "排队中"
    case "streaming":
      return "正在构思"
    case "succeeded":
      return "已完成"
    case "failed":
      return "生成失败"
    case "cancelled":
      return "已取消"
    case "interrupted":
      return "已中断"
    default:
      return state
  }
}

export function sourceKindLabel(kind: string): string {
  if (kind === "wiki") return "创作经验"
  if (kind === "case") return "原始案例"
  return kind || "来源"
}

export function sourceRoleLabel(role: string): string {
  return role === "manual" ? "手动指定" : "自动检索"
}

export function emptyBrief(): CreativeBrief {
  return { durationSec: 0, audience: "", restrictions: [], notes: "" }
}

export function cloneBrief(brief: CreativeBrief | null | undefined): CreativeBrief {
  if (!brief) return emptyBrief()
  const duration = Number(brief.durationSec)
  return {
    durationSec: Number.isFinite(duration) && duration > 0 ? Math.floor(duration) : 0,
    audience: typeof brief.audience === "string" ? brief.audience : "",
    restrictions: Array.isArray(brief.restrictions) ? [...brief.restrictions] : [],
    notes: typeof brief.notes === "string" ? brief.notes : "",
  }
}

export function briefHasContent(brief: CreativeBrief): boolean {
  return (
    brief.durationSec > 0 ||
    brief.audience.trim().length > 0 ||
    brief.restrictions.length > 0 ||
    brief.notes.trim().length > 0
  )
}

export function briefSummary(brief: CreativeBrief): string {
  const parts: string[] = []
  if (brief.durationSec > 0) parts.push(brief.durationSec + " 秒")
  if (brief.audience.trim()) parts.push(brief.audience.trim())
  for (const restriction of brief.restrictions) parts.push(restriction)
  if (parts.length === 0) return brief.notes.trim() ? "已填写补充要求" : ""
  if (parts.length > 2) return parts.slice(0, 2).join(" · ") + " 等"
  return parts.join(" · ")
}

export function formatSec(value: number): string {
  if (!Number.isFinite(value) || value < 0) return "0"
  return String(Math.round(value))
}
