package domain

type CreativeBrief struct {
	DurationSec  int      `json:"durationSec"`
	Audience     string   `json:"audience"`
	Restrictions []string `json:"restrictions"`
	Notes        string   `json:"notes"`
}

type CreativeSegment struct {
	StartSec int    `json:"startSec"`
	EndSec   int    `json:"endSec"`
	Label    string `json:"label"`
	Content  string `json:"content"`
}

type CreativeOutline struct {
	Title           string            `json:"title"`
	Type            string            `json:"type"`
	Hook            string            `json:"hook"`
	Development     string            `json:"development"`
	Ending          string            `json:"ending"`
	VisualNotes     string            `json:"visualNotes"`
	ProductFit      string            `json:"productFit"`
	Tags            []string          `json:"tags"`
	EvidenceIDs     []string          `json:"evidenceIds"`
	InnovationNotes string            `json:"innovationNotes"`
	Uncertainty     string            `json:"uncertainty"`
	Segments        []CreativeSegment `json:"segments"`
	ClaimRefs       []string          `json:"claimRefs"`
}

type EvidenceRef struct {
	ID           string `json:"id"`
	EvidenceType string `json:"evidenceType"` // case | wiki
	SourceID     string `json:"sourceId"`
	Revision     int    `json:"revision"`
	ChunkID      string `json:"chunkId"`
	ExcerptHash  string `json:"excerptHash"`
	SourceRole   string `json:"sourceRole"` // manual | auto
	Field        string `json:"field"`
	Purpose      string `json:"purpose"`
	StartRune    int    `json:"startRune"`
	EndRune      int    `json:"endRune"`
	Quote        string `json:"quote"`
	SourceTitle  string `json:"sourceTitle,omitempty"`
	SourceURL    string `json:"sourceUrl,omitempty"`
}

type CreativeVersionView struct {
	ID              string          `json:"id"`
	CreativeID      string          `json:"creativeId"`
	ParentVersionID string          `json:"parentVersionId"`
	VersionNo       int             `json:"versionNo"`
	TurnID          string          `json:"turnId"`
	ProductID       string          `json:"productId"`
	SessionID       string          `json:"sessionId"`
	Outline         CreativeOutline `json:"outline"`
	UserInstruction string          `json:"userInstruction"`
	Model           string          `json:"model"`
	Status          string          `json:"status"`
	Saved           bool            `json:"saved"`
	SavedAt         string          `json:"savedAt,omitempty"`
	CreatedAt       string          `json:"createdAt"`
	Evidence        []EvidenceRef   `json:"evidence"`
}

type TurnReferenceView struct {
	ID           string `json:"id"`
	TurnID       string `json:"turnId"`
	SourceKind   string `json:"sourceKind"` // case | wiki
	SourceID     string `json:"sourceId"`
	Revision     int    `json:"revision"`
	Title        string `json:"title"`
	Pinned       bool   `json:"pinned"`
	Supplied     bool   `json:"supplied"`
	Used         bool   `json:"used"`
	SourceRole   string `json:"sourceRole"` // manual | auto
	UnusedReason string `json:"unusedReason,omitempty"`
	Quote        string `json:"quote,omitempty"`
	ChunkID      string `json:"chunkId,omitempty"`
	StartRune    int    `json:"startRune"`
	EndRune      int    `json:"endRune"`
}

type TurnView struct {
	ID                string                `json:"id"`
	SessionID         string                `json:"sessionId"`
	UserText          string                `json:"userText"`
	Reply             string                `json:"reply"`
	State             string                `json:"state"`
	Mode              string                `json:"mode"`
	Scope             string                `json:"scope"`
	StrengthRequested string                `json:"strengthRequested"`
	StrengthUsed      string                `json:"strengthUsed"`
	Error             string                `json:"error,omitempty"`
	ErrorCode         string                `json:"errorCode,omitempty"`
	Retryable         bool                  `json:"retryable"`
	Model             string                `json:"model,omitempty"`
	FactsSnapshot     []ProductFact         `json:"factsSnapshot"`
	Brief             CreativeBrief         `json:"brief"`
	Creatives         []CreativeVersionView `json:"creatives"`
	References        []TurnReferenceView   `json:"references"`
	CreatedAt         string                `json:"createdAt"`
	UpdatedAt         string                `json:"updatedAt"`
}

type SessionSummary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	ProductID   string `json:"productId"`
	ProductName string `json:"productName"`
	TurnCount   int    `json:"turnCount"`
	LastPreview string `json:"lastPreview"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type SessionDetail struct {
	Session SessionSummary   `json:"session"`
	Turns   []TurnView       `json:"turns"`
	Pins    []SessionPinView `json:"pins"`
}

type PinInput struct {
	SourceKind string `json:"sourceKind"` // case | wiki
	SourceID   string `json:"sourceId"`
}

type SessionPinView struct {
	SourceKind string `json:"sourceKind"`
	SourceID   string `json:"sourceId"`
	Revision   int    `json:"revision"`
	Title      string `json:"title"`
}

type ChatRequest struct {
	SessionID       string        `json:"sessionId"`
	ProductID       string        `json:"productId"`
	Message         string        `json:"message"`
	Mode            string        `json:"mode"`
	Scope           string        `json:"scope"`
	Strength        string        `json:"strength"`
	Count           int           `json:"count"`
	Brief           CreativeBrief `json:"brief"`
	ParentVersionID string        `json:"parentVersionId,omitempty"`
	Direction       string        `json:"direction,omitempty"`
}

type IterationDirection struct {
	Code        string `json:"code"`
	Label       string `json:"label"`
	Instruction string `json:"instruction"`
}

var CreativeIterationDirections = []IterationDirection{
	{Code: "sharpen_hook", Label: "强化开场钩子", Instruction: "只强化开场钩子的停留力，保持其余结构、时长和事实引用不变。"},
	{Code: "tighten_pace", Label: "加快节奏", Instruction: "只精简铺垫、加快节奏，保留原有核心创意、时长上限和事实引用。"},
	{Code: "boost_product", Label: "增强产品关联", Instruction: "只增强产品与使用场景的关联，保持原有故事线与事实依据。"},
	{Code: "new_perspective", Label: "换一个视角", Instruction: "只改变叙事视角，保留原有目标、时长、产品事实和必要限制。"},
	{Code: "increase_difference", Label: "提高差异化", Instruction: "只替换最相似的结构或表现手法以拉开差异，保留其余要求与已确认事实。"},
	{Code: "tighten_ending", Label: "精炼收尾", Instruction: "只调整收尾的记忆点与产品落点，保留开场、中段、时长和事实依据。"},
	{Code: "custom", Label: "自定义调整", Instruction: ""},
}

func ValidIterationDirection(code string) bool {
	for _, d := range CreativeIterationDirections {
		if d.Code == code {
			return true
		}
	}
	return false
}
func IterationDirectionLabel(code string) string {
	for _, d := range CreativeIterationDirections {
		if d.Code == code {
			return d.Label
		}
	}
	return "自定义调整"
}
func IterationDirectionInstruction(code string) string {
	for _, d := range CreativeIterationDirections {
		if d.Code == code {
			return d.Instruction
		}
	}
	return ""
}

type ChatStartResult struct {
	TurnID    string `json:"turnId"`
	SessionID string `json:"sessionId"`
}

type CompareDimension struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Level   string   `json:"level"` // high | medium | low | none
	Matches []string `json:"matches"`
}

type CompareCandidate struct {
	Kind       string             `json:"kind"` // case | creative
	ID         string             `json:"id"`
	Title      string             `json:"title"`
	Group      string             `json:"group"` // same_batch | same_lineage | history | case
	Excerpt    string             `json:"excerpt"`
	Dimensions []CompareDimension `json:"dimensions"`
	Overall    string             `json:"overall"`
	Note       string             `json:"note"`
}

type CompareReport struct {
	VersionID   string             `json:"versionId"`
	Candidates  []CompareCandidate `json:"candidates"`
	Method      string             `json:"method"`
	Limitations string             `json:"limitations"`
	GeneratedAt string             `json:"generatedAt"`
	Counts      map[string]int     `json:"counts"`
	AIAnalysis  *CompareAIAnalysis `json:"aiAnalysis,omitempty"`
}

// CompareAIDimension is a model-assessed structural similarity verdict for one
// of the four dimensions. It is qualitative and never a duplicate percentage.
type CompareAIDimension struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Level  string `json:"level"` // high | medium | low | none
	Reason string `json:"reason"`
}

type CompareAIInsight struct {
	CandidateID    string               `json:"candidateId"`
	CandidateKind  string               `json:"candidateKind"`
	CandidateTitle string               `json:"candidateTitle"`
	Dimensions     []CompareAIDimension `json:"dimensions"`
	Summary        string               `json:"summary"`
	Suggestions    []string             `json:"suggestions"`
}

// CompareAIAnalysis is optional, explicitly model-generated structural advice.
// Status is completed | unavailable | failed. Local candidates remain valid even
// when this is absent or failed.
type CompareAIAnalysis struct {
	Status          string             `json:"status"`
	Summary         string             `json:"summary,omitempty"`
	Insights        []CompareAIInsight `json:"insights,omitempty"`
	Model           string             `json:"model,omitempty"`
	TemplateVersion string             `json:"templateVersion,omitempty"`
	GeneratedAt     string             `json:"generatedAt,omitempty"`
	Limitations     string             `json:"limitations,omitempty"`
	Error           string             `json:"error,omitempty"`
}

type CreativeFeedbackInput struct {
	VersionID    string  `json:"versionId"`
	PublishedAt  *string `json:"publishedAt,omitempty"`
	Views        *int    `json:"views,omitempty"`
	Transactions *int    `json:"transactions,omitempty"`
	Note         string  `json:"note,omitempty"`
}

type CreativeFeedback struct {
	ID           string  `json:"id"`
	VersionID    string  `json:"versionId"`
	PublishedAt  *string `json:"publishedAt,omitempty"`
	Views        *int    `json:"views,omitempty"`
	Transactions *int    `json:"transactions,omitempty"`
	Note         string  `json:"note"`
	ObservedAt   string  `json:"observedAt"`
	CreatedAt    string  `json:"createdAt"`
}

type CreativeListFilter struct {
	ProductID string `json:"productId"`
	SessionID string `json:"sessionId"`
	SavedOnly bool   `json:"savedOnly"`
	Query     string `json:"query"`
}
