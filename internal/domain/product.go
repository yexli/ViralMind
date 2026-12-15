package domain

type Tag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ProductFact struct {
	ID   string `json:"id"`
	Kind string `json:"kind"` // confirmed | forbidden
	Text string `json:"text"`
}

type Asset struct {
	ID        string `json:"id"`
	Hash      string `json:"hash"`
	RelPath   string `json:"-"`
	Mime      string `json:"mime"`
	Size      int    `json:"size"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	CreatedAt string `json:"createdAt"`
}

type Product struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Description     string        `json:"description"`
	ImageAssetID    string        `json:"imageAssetId"`
	Revision        int           `json:"revision"`
	Tags            []Tag         `json:"tags"`
	Facts           []ProductFact `json:"facts"`
	CreatedAt       string        `json:"createdAt"`
	UpdatedAt       string        `json:"updatedAt"`
	CaseCount       int           `json:"caseCount"`
	ExperienceCount int           `json:"experienceCount"`
	CreativeCount   int           `json:"creativeCount"`
	Image           *Asset        `json:"image,omitempty"`
}

type ProductFactInput struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type ProductInput struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Description  string             `json:"description"`
	ImageAssetID string             `json:"imageAssetId"`
	Tags         []string           `json:"tags"`
	Facts        []ProductFactInput `json:"facts"`
}

type ProductDeleteImpact struct {
	ProductID string `json:"productId"`
	Name      string `json:"name"`
	CaseCount int    `json:"caseCount"`
	CanDelete bool   `json:"canDelete"`
	Reason    string `json:"reason"`
}

// Product revision fields used by later snapshots and scope checks.
type ProductSnapshot struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Revision    int           `json:"revision"`
	Tags        []Tag         `json:"tags"`
	Facts       []ProductFact `json:"facts"`
}
