package domain

type CaseTag struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source string `json:"source"` // manual | analyzed
}

type CaseListItem struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	ProductID      string    `json:"productId"`
	ProductName    string    `json:"productName"`
	ProductTags    []Tag     `json:"productTags"`
	Tags           []CaseTag `json:"tags"`
	RawPreview     string    `json:"rawPreview"`
	RawSHA256      string    `json:"rawSha256"`
	SourceURL      string    `json:"sourceUrl"`
	Note           string    `json:"note"`
	Revision       int       `json:"revision"`
	RevisionCount  int       `json:"revisionCount"`
	AnalysisStatus string    `json:"analysisStatus"` // pending | analyzed | failed | stale
	ChunkState     string    `json:"chunkState"`
	CreatedAt      string    `json:"createdAt"`
	UpdatedAt      string    `json:"updatedAt"`
}

type CaseRevisionSummary struct {
	CaseID    string `json:"caseId"`
	Revision  int    `json:"revision"`
	Title     string `json:"title"`
	RawSHA256 string `json:"rawSha256"`
	SourceURL string `json:"sourceUrl"`
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
}

type CaseDetail struct {
	ID             string                `json:"id"`
	Title          string                `json:"title"`
	ProductID      string                `json:"productId"`
	ProductName    string                `json:"productName"`
	ProductTags    []Tag                 `json:"productTags"`
	Tags           []CaseTag             `json:"tags"`
	RawText        string                `json:"rawText"`
	RawPreview     string                `json:"rawPreview"`
	RawSHA256      string                `json:"rawSha256"`
	SourceURL      string                `json:"sourceUrl"`
	Note           string                `json:"note"`
	Revision       int                   `json:"revision"`
	RevisionCount  int                   `json:"revisionCount"`
	AnalysisStatus string                `json:"analysisStatus"`
	ChunkState     string                `json:"chunkState"`
	Revisions      []CaseRevisionSummary `json:"revisions"`
	CreatedAt      string                `json:"createdAt"`
	UpdatedAt      string                `json:"updatedAt"`
}

type CaseSaveInput struct {
	ID               string   `json:"id"`
	ProductID        string   `json:"productId"`
	Title            string   `json:"title"`
	RawText          string   `json:"rawText"`
	SourceURL        string   `json:"sourceUrl"`
	Note             string   `json:"note"`
	Tags             []string `json:"tags"`
	ConfirmDuplicate bool     `json:"confirmDuplicate"`
}

type CaseFilter struct {
	Query       string   `json:"query"`
	ProductID   string   `json:"productId"`
	ProductTags []string `json:"productTags"` // within group OR
	CaseTags    []string `json:"caseTags"`    // within group OR; across groups AND
	Status      string   `json:"status"`
	Limit       int      `json:"limit"`
	Offset      int      `json:"offset"`
}

type BatchPreviewRequest struct {
	ProductID string `json:"productId"`
	Text      string `json:"text"`
	Mode      string `json:"mode"` // delimiter | whole | line
	Delimiter string `json:"delimiter"`
	SourceURL string `json:"sourceUrl"`
	Note      string `json:"note"`
}

type BatchItemPreview struct {
	Ordinal          int    `json:"ordinal"`
	RawText          string `json:"rawText"`
	ExcerptHead      string `json:"excerptHead"`
	ExcerptTail      string `json:"excerptTail"`
	Length           int    `json:"length"`
	RawSHA256        string `json:"rawSha256"`
	State            string `json:"state"` // new | exact_duplicate | same_source | invalid
	Message          string `json:"message"`
	DuplicateCaseID  string `json:"duplicateCaseId,omitempty"`
	DuplicateOrdinal int    `json:"duplicateOrdinal,omitempty"`
}

type BatchPreview struct {
	ProductID       string             `json:"productId"`
	ProductName     string             `json:"productName"`
	Mode            string             `json:"mode"`
	Delimiter       string             `json:"delimiter"`
	Total           int                `json:"total"`
	NewCount        int                `json:"newCount"`
	DuplicateCount  int                `json:"duplicateCount"`
	SameSourceCount int                `json:"sameSourceCount"`
	InvalidCount    int                `json:"invalidCount"`
	Items           []BatchItemPreview `json:"items"`
}

type BatchCommitRequest struct {
	BatchID         string `json:"batchId"`
	ProductID       string `json:"productId"`
	Text            string `json:"text"`
	Mode            string `json:"mode"`
	Delimiter       string `json:"delimiter"`
	SourceURL       string `json:"sourceUrl"`
	Note            string `json:"note"`
	SourceKind      string `json:"sourceKind"` // paste | txt | markdown
	AllowDuplicates bool   `json:"allowDuplicates"`
}

type BatchItemResult struct {
	Ordinal        int    `json:"ordinal"`
	State          string `json:"state"` // created | skipped | failed | invalid | pending
	CaseID         string `json:"caseId,omitempty"`
	Error          string `json:"error,omitempty"`
	OrdinalFailure int    `json:"-"`
}

type BatchCommitResult struct {
	BatchID   string            `json:"batchId"`
	ProductID string            `json:"productId"`
	Total     int               `json:"total"`
	Created   int               `json:"created"`
	Skipped   int               `json:"skipped"`
	Failed    int               `json:"failed"`
	Invalid   int               `json:"invalid"`
	Pending   int               `json:"pending"`
	Items     []BatchItemResult `json:"items"`
}

type BatchStatus struct {
	BatchID   string            `json:"batchId"`
	ProductID string            `json:"productId"`
	Total     int               `json:"total"`
	Created   int               `json:"created"`
	Skipped   int               `json:"skipped"`
	Failed    int               `json:"failed"`
	Invalid   int               `json:"invalid"`
	Pending   int               `json:"pending"`
	Items     []BatchItemResult `json:"items"`
}
