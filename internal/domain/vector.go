package domain

type EmbeddingGeneration struct {
	ID                string `json:"id"`
	ProfileID         string `json:"profileId"`
	Provider          string `json:"provider"`
	Model             string `json:"model"`
	Dimension         int    `json:"dimension"`
	ConfigFingerprint string `json:"configFingerprint"`
	State             string `json:"state"` // building | validating | active | retired | failed
	Error             string `json:"error,omitempty"`
	CreatedAt         string `json:"createdAt"`
	UpdatedAt         string `json:"updatedAt"`
}

type EmbeddingSwitchResult struct {
	Generation EmbeddingGeneration `json:"generation"`
	JobID      string              `json:"jobId,omitempty"`
	Status     string              `json:"status"` // active | building
	Note       string              `json:"note,omitempty"`
}
