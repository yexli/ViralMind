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

export interface SessionPinView {
  sourceKind: "case" | "wiki" | string
  sourceId: string
  revision: number
  title: string
}

export interface PinInput {
  sourceKind: "case" | "wiki" | string
  sourceId: string
}

export interface SessionDetail {
  session: SessionSummary
  turns: TurnView[]
  pins?: SessionPinView[]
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
  parentVersionId?: string
  direction?: string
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

// ---------- P4 knowledge: cases, analyses, wiki, models ----------

export type CaseAnalysisStatus = "pending" | "analyzed" | "failed" | "stale" | string

export interface CaseTag {
  id: string
  name: string
  source: "manual" | "analyzed" | string
}

export interface CaseListItem {
  id: string
  title: string
  productId: string
  productName: string
  productTags: Tag[]
  tags: CaseTag[]
  rawPreview: string
  rawSha256: string
  sourceUrl: string
  note: string
  revision: number
  revisionCount: number
  analysisStatus: CaseAnalysisStatus
  chunkState: string
  createdAt: string
  updatedAt: string
}

export interface CaseRevisionSummary {
  caseId: string
  revision: number
  title: string
  rawSha256: string
  sourceUrl: string
  note: string
  createdAt: string
}

export interface CaseDetail {
  id: string
  title: string
  productId: string
  productName: string
  productTags: Tag[]
  tags: CaseTag[]
  rawText: string
  rawPreview: string
  rawSha256: string
  sourceUrl: string
  note: string
  revision: number
  revisionCount: number
  analysisStatus: CaseAnalysisStatus
  chunkState: string
  revisions: CaseRevisionSummary[]
  createdAt: string
  updatedAt: string
}

export interface CaseSaveInput {
  id: string
  productId: string
  title: string
  rawText: string
  sourceUrl: string
  note: string
  tags: string[]
  confirmDuplicate: boolean
}

export interface CaseFilter {
  query: string
  productId: string
  productTags: string[]
  caseTags: string[]
  status: string
  limit: number
  offset: number
}

export interface BatchPreviewRequest {
  productId: string
  text: string
  mode: "delimiter" | "whole" | "line" | string
  delimiter: string
  sourceUrl: string
  note: string
}

export interface BatchItemPreview {
  ordinal: number
  rawText: string
  excerptHead: string
  excerptTail: string
  length: number
  rawSha256: string
  state: "new" | "exact_duplicate" | "same_source" | "invalid" | string
  message: string
  duplicateCaseId?: string
  duplicateOrdinal?: number
}

export interface BatchPreview {
  productId: string
  productName: string
  mode: string
  delimiter: string
  total: number
  newCount: number
  duplicateCount: number
  sameSourceCount: number
  invalidCount: number
  items: BatchItemPreview[]
}

export interface BatchCommitRequest extends BatchPreviewRequest {
  batchId: string
  sourceKind: "paste" | "txt" | "markdown" | string
  allowDuplicates: boolean
}

export interface BatchItemResult {
  ordinal: number
  state: string
  caseId?: string
  error?: string
}

export interface BatchCommitResult {
  batchId: string
  productId: string
  total: number
  created: number
  skipped: number
  failed: number
  invalid: number
  pending: number
  items: BatchItemResult[]
}

export interface AnalysisCategory {
  code: string
  label: string
}

export interface AnalysisEvidence {
  field: string
  quote: string
}

export interface CaseAnalysis {
  summary: string
  hook: string
  structure: string
  shots: string[]
  marketing: string
  productExpression: string
  creativeTags: string[]
  categories: string[]
  evidence: AnalysisEvidence[]
  limitations: string
}

export interface CaseAnalysisView {
  analysisId: string
  caseId: string
  revision: number
  schemaVersion: string
  templateVersion: string
  modelFingerprint: string
  structured: CaseAnalysis
  createdAt: string
}

export interface CaseAnalyzeStartResult {
  jobId: string
  caseId: string
}

export interface ExperienceCategory {
  code: string
  label: string
}

export interface WikiFilter {
  category?: string
  state?: string
  query?: string
  productId?: string
  limit?: number
  offset?: number
}

export interface WikiRevisionSummary {
  wikiId: string
  revision: number
  title: string
  method: string
  conditions: string
  transfer: string
  limitations: string
  confidenceKind: string
  model: string
  templateVersion: string
  createdAt: string
}

export interface WikiSourceItem {
  ordinal: number
  caseId: string
  caseTitle: string
  caseRevision: number
  startRune: number
  endRune: number
  excerptHash: string
  quote: string
}

export interface WikiLinkItem {
  targetId: string
  targetTitle: string
  targetRevision: number
  targetState: string
  relation: "conflicts" | "related" | string
}

export interface WikiListItem {
  id: string
  title: string
  category: string
  categoryLabel: string
  state: string
  currentRevision: number
  method: string
  preview: string
  sourceCount: number
  confidenceKind: string
  createdAt: string
  updatedAt: string
}

export interface WikiDetail {
  id: string
  title: string
  category: string
  categoryLabel: string
  state: string
  currentRevision: number
  method: string
  conditions: string
  transfer: string
  limitations: string
  confidenceKind: string
  model: string
  templateVersion: string
  sources: WikiSourceItem[]
  links: WikiLinkItem[]
  revisions: WikiRevisionSummary[]
  createdAt: string
  updatedAt: string
}

export interface WikiRepairResult {
  repaired: number
  archived: number
}

export interface WikiMergeResult {
  jobId: string
}

export interface CapabilitySet {
  chat: boolean
  streaming: boolean
  tools: boolean
  vision: boolean
  embedding: boolean
  rerank: boolean
}

export interface CapabilityCheck {
  key: string
  label: string
  status: "passed" | "failed" | "skipped" | string
  detail: string
  latencyMs: number
}

export interface ModelTestReport {
  ok: boolean
  fingerprint: string
  protocol: string
  baseUrl: string
  model: string
  capabilities: CapabilitySet
  dimension: number
  checks: CapabilityCheck[]
  errorCode?: string
  errorMessage?: string
  retryAfterMs?: number
  testedAt: string
}

export interface ModelProfile {
  id: string
  displayName: string
  protocol: string
  baseUrl: string
  model: string
  credentialMask: string
  hasCredential: boolean
  capabilities: CapabilitySet
  dimension: number
  configFingerprint: string
  verifiedAt: string
  assignedRoles: string[]
  createdAt: string
  updatedAt: string
}

export interface ModelProfileInput {
  id: string
  displayName: string
  protocol: "openai" | "rerank" | string
  baseUrl: string
  model: string
  apiKey: string
  allowLoopbackHttp: boolean
}

export interface ModelAssignments {
  chat: string
  embedding: string
  vision: string
  rerank: string
}

export interface EmbeddingGeneration {
  id: string
  profileId: string
  provider: string
  model: string
  dimension: number
  configFingerprint: string
  state: string
  error?: string
  createdAt: string
  updatedAt: string
}

export interface EmbeddingSwitchResult {
  generation: EmbeddingGeneration
  jobId?: string
  status: string
  note?: string
}

export interface SearchFilter {
  scope: string
  productId?: string
  productTags?: string[]
  caseTags?: string[]
  status?: string
}

export interface SearchRequest {
  query: string
  filter: SearchFilter
  limit: number
}

export interface SearchHit {
  sourceKind: string
  sourceId: string
  revision: number
  chunkId: string
  chunkOrdinal: number
  title: string
  excerpt: string
  score: number
  matchedBy: string
  matchedChunks: number
  productId?: string
  productName?: string
  productTags?: Tag[]
  caseTags?: CaseTag[]
  sourceUrl?: string
  startRune: number
  endRune: number
  chunkHash?: string
}

export interface SearchResponse {
  query: string
  terms: string[]
  mode: string
  usedShortWords: boolean
  vectorUsed: boolean
  reranked: boolean
  degraded: boolean
  hits: SearchHit[]
  total: number
  note?: string
}

export interface ProfileAxis {
  code: string
  label: string
  count: number
  share: number
  isGap: boolean
}

export interface CreativeProfile {
  productId: string
  productName: string
  dictionaryVersion: string
  totalCases: number
  analyzedCases: number
  pendingCases: number
  failedCases: number
  unclassifiedCases: number
  otherCases: number
  coveragePercent: number
  scaleMax: number
  axes: ProfileAxis[]
  gaps: ProfileAxis[]
  computedAt: string
}

export interface WailsRuntime {
  EventsOnMultiple?: (eventName: string, callback: (...data: any[]) => void, maxCallbacks: number) => () => void
  EventsOn?: (eventName: string, callback: (...data: any[]) => void) => () => void
  EventsOff?: (eventName: string, ...additionalEventNames: string[]) => void
  WindowMinimise?: () => void
  Quit?: () => void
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

// ---------- P4.3 / P5 / P6.2: iteration, comparison, feedback, review, tasks, backup ----------

export interface IterationDirection {
  code: string
  label: string
  instruction: string
}

export interface CompareDimension {
  key: "hook" | "structure" | "visual" | "marketing" | string
  label: string
  level: "high" | "medium" | "low" | "none" | string
  matches: string[]
}

export interface CompareCandidate {
  kind: "case" | "creative" | string
  id: string
  title: string
  group: "same_batch" | "same_lineage" | "history" | "case" | string
  excerpt: string
  dimensions: CompareDimension[]
  overall: "high" | "medium" | "low" | "none" | string
  note: string
}

export interface CompareAIDimension {
  key: string
  label: string
  level: string
  reason: string
}

export interface CompareAIInsight {
  candidateId: string
  candidateKind: string
  candidateTitle: string
  dimensions: CompareAIDimension[]
  summary: string
  suggestions: string[]
}

export interface CompareAIAnalysis {
  status: "completed" | "unavailable" | "failed" | string
  summary?: string
  insights?: CompareAIInsight[]
  model?: string
  templateVersion?: string
  generatedAt?: string
  limitations?: string
  error?: string
}

export interface CompareReport {
  versionId: string
  candidates: CompareCandidate[]
  method: string
  limitations: string
  generatedAt: string
  counts: Record<string, number>
  aiAnalysis?: CompareAIAnalysis
}

export interface CreativeFeedbackInput {
  versionId: string
  publishedAt?: string
  views?: number
  transactions?: number
  note?: string
}

export interface CreativeFeedback {
  id: string
  versionId: string
  publishedAt?: string
  views?: number
  transactions?: number
  note: string
  observedAt: string
  createdAt: string
}

export interface ReviewScopeRequest {
  productId?: string
  productTags?: string[]
  caseTags?: string[]
  title?: string
}

export interface ReviewSample {
  caseId: string
  caseRevision: number
  title: string
  productName: string
}

export interface ReviewPreview {
  total: number
  samples: ReviewSample[]
  scope: ReviewScopeRequest
}

export interface ReviewCountItem {
  key: string
  label: string
  count: number
  share: number
}

export interface ReviewFinding {
  caseId: string
  caseTitle: string
  text: string
}

export interface ReviewFailure {
  caseId: string
  title: string
  state: string
  error: string
}

export interface ReviewModelSynthesis {
  status: "completed" | "unavailable" | "failed" | string
  summary?: string
  keyFindings?: string[]
  recommendations?: string[]
  model?: string
  templateVersion?: string
  generatedAt?: string
  limitations?: string
  error?: string
}

export interface ReviewReport {
  generatedAt: string
  summary: string
  total: number
  processed: number
  failed: number
  stale: number
  coveragePercent: number
  categoryFrequency: ReviewCountItem[]
  unclassifiedCount: number
  creativeTags: ReviewCountItem[]
  topHooks: ReviewFinding[]
  topStructures: ReviewFinding[]
  gaps: ReviewCountItem[]
  failures: ReviewFailure[]
  notes: string[]
  modelSynthesis?: ReviewModelSynthesis
}

export interface ReviewItemView {
  ordinal: number
  caseId: string
  caseRevision: number
  title: string
  state: string
  error?: string
  analysisId?: string
  processedAt?: string
}

export type ReviewState = "running" | "paused" | "completed" | "partial" | "cancelled" | "failed"

export interface ReviewRunSummary {
  id: string
  title: string
  state: ReviewState | string
  total: number
  processed: number
  failed: number
  stale: number
  pending: number
  coveragePercent: number
  complete: boolean
  isStale: boolean
  scope: ReviewScopeRequest
  createdAt: string
  updatedAt: string
  completedAt?: string
  staleAt?: string
  error?: string
}

export interface ReviewRunDetail {
  summary: ReviewRunSummary
  report?: ReviewReport
  items: ReviewItemView[]
}

export interface TaskView {
  id: string
  kind: string
  state: string
  attempts: number
  maxAttempts: number
  nextRun: string
  lastError?: string
  paused: boolean
  pauseReason?: string
  cancelRequested: boolean
  createdAt: string
  updatedAt: string
}

export interface BackupResult {
  path: string
  size: number
  sha256: string
  fileCount: number
  schemaVersion: number
  createdAt: string
}

export interface BackupFile {
  path: string
  size: number
  modifiedAt: string
}

export interface BackupFileRecord {
  path: string
  size: number
  sha256: string
}

export interface BackupManifest {
  format: string
  formatVersion: number
  appVersion?: string
  schemaVersion: number
  createdAt: string
  files: BackupFileRecord[]
}

export interface BackupPending {
  pending: boolean
}
