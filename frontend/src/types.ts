export type FactKind = "confirmed" | "forbidden"

export interface APIErrorPayload {
  code: string
  message: string
  retryable: boolean
}

export interface APIResult<T> {
  ok: boolean
  data?: T
  error?: APIErrorPayload
}

export interface Asset {
  id: string
  hash: string
  mime: string
  size: number
  width: number
  height: number
  createdAt: string
}

export interface Tag {
  id: string
  name: string
}

export interface ProductFact {
  id: string
  kind: FactKind
  text: string
}

export interface Product {
  id: string
  name: string
  description: string
  imageAssetId: string
  revision: number
  tags: Tag[]
  facts: ProductFact[]
  createdAt: string
  updatedAt: string
  caseCount: number
  experienceCount: number
  creativeCount: number
  image?: Asset
}

export interface ProductFactInput {
  id?: string
  kind: FactKind
  text: string
}

export interface ProductInput {
  id?: string
  name: string
  description: string
  imageAssetId: string
  tags: string[]
  facts: ProductFactInput[]
}

export interface ProductDeleteImpact {
  productId: string
  name: string
  caseCount: number
  canDelete: boolean
  reason: string
}

export interface HealthInfo {
  status: string
  version: string
  schemaVersion: number
  dataDir: string
  error?: string
}

export interface WailsAppBridge {
  GetHealth: () => Promise<unknown> | unknown
  ProductList: () => Promise<unknown> | unknown
  ProductGet: (id: string) => Promise<unknown> | unknown
  ProductSave: (input: ProductInput) => Promise<unknown> | unknown
  ProductDeleteImpact: (id: string) => Promise<unknown> | unknown
  ProductDelete: (id: string, confirmed: boolean) => Promise<unknown> | unknown
  AssetImportImage: (dataURL: string) => Promise<unknown> | unknown
  AssetDataURL: (assetId: string) => Promise<unknown> | unknown
  [method: string]: (...args: any[]) => Promise<unknown> | unknown
}

// ---------- Studio / creative session DTOs (P3.1) ----------

export type StudioMode = "smart" | "quick"
export type StudioScope = "smart" | "current" | "similar" | "all"
export type StudioStrength = "smart" | "reuse" | "recombine" | "breakthrough"
export type TurnState = "queued" | "streaming" | "succeeded" | "failed" | "cancelled" | "interrupted"

export interface CreativeBrief {
  durationSec: number
  audience: string
  restrictions: string[]
  notes: string
}

export interface CreativeSegment {
  startSec: number
  endSec: number
  label: string
  content: string
}

export interface CreativeOutline {
  title: string
  type: string
  hook: string
  development: string
  ending: string
  visualNotes: string
  productFit: string
  tags: string[]
  evidenceIds: string[]
  innovationNotes: string
  uncertainty: string
  segments: CreativeSegment[]
  claimRefs: string[]
}

export interface EvidenceRef {
  id: string
  evidenceType: "case" | "wiki" | string
  sourceId: string
  revision: number
  chunkId: string
  excerptHash: string
  sourceRole: "manual" | "auto" | string
  field: string
  purpose: string
  startRune: number
  endRune: number
  quote: string
  sourceTitle?: string
  sourceUrl?: string
}

export interface CreativeVersionView {
  id: string
  creativeId: string
  parentVersionId: string
  versionNo: number
  turnId: string
  productId: string
  sessionId: string
  outline: CreativeOutline
  userInstruction: string
  model: string
  status: string
  saved: boolean
  savedAt?: string
  createdAt: string
  evidence: EvidenceRef[]
}

export interface TurnReferenceView {
  id: string
  turnId: string
  sourceKind: "case" | "wiki" | string
  sourceId: string
  revision: number
  title: string
  pinned: boolean
  supplied: boolean
  used: boolean
  sourceRole: "manual" | "auto" | string
  unusedReason?: string
  quote?: string
  chunkId?: string
  startRune: number
  endRune: number
}

export interface TurnView {
  id: string
  sessionId: string
  userText: string
  reply: string
  state: TurnState
  mode: StudioMode | string
  scope: StudioScope | string
  strengthRequested: StudioStrength | string
  strengthUsed: StudioStrength | string
  error?: string
  errorCode?: string
  retryable: boolean
  model?: string
  factsSnapshot: ProductFact[]
  brief: CreativeBrief
  creatives: CreativeVersionView[]
  references: TurnReferenceView[]
  createdAt: string
  updatedAt: string
}

export interface SessionSummary {
  id: string
  title: string
  productId: string
  productName: string
  turnCount: number
  lastPreview: string
  createdAt: string
  updatedAt: string
}

export interface SessionDetail {
  session: SessionSummary
  turns: TurnView[]
}

export interface ChatRequest {
  sessionId: string
  productId: string
  message: string
  mode: StudioMode | string
  scope: StudioScope | string
  strength: StudioStrength | string
  count: number
  brief: CreativeBrief
}

export interface ChatStartResult {
  turnId: string
  sessionId: string
}

export interface CreativeListFilter {
  productId?: string
  sessionId?: string
  savedOnly?: boolean
  query?: string
}

export interface AppSettings {
  defaultMode: StudioMode
  defaultScope: StudioScope
  defaultStrength: StudioStrength
  defaultQuantity: number
  autoAnalyze: boolean
  autoWiki: boolean
  visionUploadEnabled: boolean
}

export interface ComposerError {
  message: string
  code?: string
  retryable?: boolean
}

export interface ChatDeltaPayload {
  turnId: string
  sessionId: string
  delta?: string
  length?: number
}

export interface ChatStatePayload {
  turnId: string
  sessionId: string
  state: string
  message?: string
}

export interface WailsRuntime {
  EventsOnMultiple?: (eventName: string, callback: (...data: any[]) => void, maxCallbacks: number) => () => void
  EventsOn?: (eventName: string, callback: (...data: any[]) => void) => () => void
  EventsOff?: (eventName: string, ...additionalEventNames: string[]) => void
}

declare global {
  interface Window {
    runtime?: WailsRuntime
    go?: {
      main?: {
        App?: WailsAppBridge
      }
    }
  }
}

export {}
