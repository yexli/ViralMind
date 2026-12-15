package domain

const (
	CaseAnalysisTemplateVersion = "case-analysis-v1"
	CaseAnalysisSchemaVersion   = "1.0"
	AnalysisDictionaryVersion   = "v1"
)

type AnalysisCategory struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

// Six fixed creative portrait categories. Experience categories are separate.
var AnalysisCategories = []AnalysisCategory{
	{Code: "pain_contrast", Label: "痛点与反差"},
	{Code: "immersive_quality", Label: "沉浸与质感"},
	{Code: "real_life", Label: "真实生活"},
	{Code: "story_twist", Label: "故事与反转"},
	{Code: "challenge_experiment", Label: "挑战与实验"},
	{Code: "humor_persona", Label: "幽默与拟人"},
}

func ValidAnalysisCategory(code string) bool {
	for _, c := range AnalysisCategories {
		if c.Code == code {
			return true
		}
	}
	return false
}
func AnalysisCategoryLabel(code string) string {
	for _, c := range AnalysisCategories {
		if c.Code == code {
			return c.Label
		}
	}
	return "未分类"
}

type AnalysisEvidence struct {
	Field string `json:"field"`
	Quote string `json:"quote"`
}

type CaseAnalysis struct {
	Summary           string             `json:"summary"`
	Hook              string             `json:"hook"`
	Structure         string             `json:"structure"`
	Shots             []string           `json:"shots"`
	Marketing         string             `json:"marketing"`
	ProductExpression string             `json:"productExpression"`
	CreativeTags      []string           `json:"creativeTags"`
	Categories        []string           `json:"categories"`
	Evidence          []AnalysisEvidence `json:"evidence"`
	Limitations       string             `json:"limitations"`
}

type CaseAnalysisView struct {
	AnalysisID       string       `json:"analysisId"`
	CaseID           string       `json:"caseId"`
	Revision         int          `json:"revision"`
	SchemaVersion    string       `json:"schemaVersion"`
	TemplateVersion  string       `json:"templateVersion"`
	ModelFingerprint string       `json:"modelFingerprint"`
	Structured       CaseAnalysis `json:"structured"`
	CreatedAt        string       `json:"createdAt"`
}
