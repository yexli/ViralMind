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
	Session SessionSummary `json:"session"`
	Turns   []TurnView     `json:"turns"`
}

type ChatRequest struct {
	SessionID string        `json:"sessionId"`
	ProductID string        `json:"productId"`
	Message   string        `json:"message"`
	Mode      string        `json:"mode"`
	Scope     string        `json:"scope"`
	Strength  string        `json:"strength"`
	Count     int           `json:"count"`
	Brief     CreativeBrief `json:"brief"`
}

type ChatStartResult struct {
	TurnID    string `json:"turnId"`
	SessionID string `json:"sessionId"`
}

type CreativeListFilter struct {
	ProductID string `json:"productId"`
	SessionID string `json:"sessionId"`
	SavedOnly bool   `json:"savedOnly"`
	Query     string `json:"query"`
}
