package domain

type ExperienceCategory struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

var ExperienceCategories = []ExperienceCategory{
	{Code: "hook", Label: "开场钩子"},
	{Code: "structure", Label: "视频结构"},
	{Code: "visual", Label: "视觉表现"},
	{Code: "product_expression", Label: "产品表达"},
	{Code: "marketing", Label: "营销方式"},
	{Code: "transfer", Label: "创意迁移"},
}

func ValidExperienceCategory(code string) bool {
	for _, c := range ExperienceCategories {
		if c.Code == code {
			return true
		}
	}
	return false
}
func ExperienceCategoryLabel(code string) string {
	for _, c := range ExperienceCategories {
		if c.Code == code {
			return c.Label
		}
	}
	return code
}

type WikiFilter struct {
	Category  string `json:"category"`
	State     string `json:"state"`
	Query     string `json:"query"`
	ProductID string `json:"productId"`
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
}

type ProfileAxis struct {
	Code  string  `json:"code"`
	Label string  `json:"label"`
	Count int     `json:"count"`
	Share float64 `json:"share"`
	IsGap bool    `json:"isGap"`
}

type CreativeProfile struct {
	ProductID         string        `json:"productId"`
	ProductName       string        `json:"productName"`
	DictionaryVersion string        `json:"dictionaryVersion"`
	TotalCases        int           `json:"totalCases"`
	AnalyzedCases     int           `json:"analyzedCases"`
	PendingCases      int           `json:"pendingCases"`
	FailedCases       int           `json:"failedCases"`
	UnclassifiedCases int           `json:"unclassifiedCases"`
	OtherCases        int           `json:"otherCases"`
	CoveragePercent   float64       `json:"coveragePercent"`
	ScaleMax          int           `json:"scaleMax"`
	Axes              []ProfileAxis `json:"axes"`
	Gaps              []ProfileAxis `json:"gaps"`
	ComputedAt        string        `json:"computedAt"`
}

type WikiRevisionSummary struct {
	WikiID          string `json:"wikiId"`
	Revision        int    `json:"revision"`
	Title           string `json:"title"`
	Method          string `json:"method"`
	Conditions      string `json:"conditions"`
	Transfer        string `json:"transfer"`
	Limitations     string `json:"limitations"`
	ConfidenceKind  string `json:"confidenceKind"`
	Model           string `json:"model"`
	TemplateVersion string `json:"templateVersion"`
	CreatedAt       string `json:"createdAt"`
}

type WikiSourceItem struct {
	Ordinal      int    `json:"ordinal"`
	CaseID       string `json:"caseId"`
	CaseTitle    string `json:"caseTitle"`
	CaseRevision int    `json:"caseRevision"`
	StartRune    int    `json:"startRune"`
	EndRune      int    `json:"endRune"`
	ExcerptHash  string `json:"excerptHash"`
	Quote        string `json:"quote"`
}

type WikiLinkItem struct {
	TargetID       string `json:"targetId"`
	TargetTitle    string `json:"targetTitle"`
	TargetRevision int    `json:"targetRevision"`
	TargetState    string `json:"targetState"`
	Relation       string `json:"relation"` // conflicts | related
}

type WikiListItem struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Category        string `json:"category"`
	CategoryLabel   string `json:"categoryLabel"`
	State           string `json:"state"`
	CurrentRevision int    `json:"currentRevision"`
	Method          string `json:"method"`
	Preview         string `json:"preview"`
	SourceCount     int    `json:"sourceCount"`
	ConfidenceKind  string `json:"confidenceKind"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

type WikiDetail struct {
	ID              string                `json:"id"`
	Title           string                `json:"title"`
	Category        string                `json:"category"`
	CategoryLabel   string                `json:"categoryLabel"`
	State           string                `json:"state"`
	CurrentRevision int                   `json:"currentRevision"`
	Method          string                `json:"method"`
	Conditions      string                `json:"conditions"`
	Transfer        string                `json:"transfer"`
	Limitations     string                `json:"limitations"`
	ConfidenceKind  string                `json:"confidenceKind"`
	Model           string                `json:"model"`
	TemplateVersion string                `json:"templateVersion"`
	Sources         []WikiSourceItem      `json:"sources"`
	Links           []WikiLinkItem        `json:"links"`
	Revisions       []WikiRevisionSummary `json:"revisions"`
	CreatedAt       string                `json:"createdAt"`
	UpdatedAt       string                `json:"updatedAt"`
}
