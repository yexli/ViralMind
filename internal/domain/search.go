package domain

type SearchFilter struct {
	Scope       string   `json:"scope"` // current | similar | all | smart
	ProductID   string   `json:"productId,omitempty"`
	ProductTags []string `json:"productTags,omitempty"`
	CaseTags    []string `json:"caseTags,omitempty"`
	Status      string   `json:"status,omitempty"`
}

type SearchRequest struct {
	Query  string       `json:"query"`
	Filter SearchFilter `json:"filter"`
	Limit  int          `json:"limit"`
}

type SearchHit struct {
	SourceKind    string    `json:"sourceKind"` // case | wiki
	SourceID      string    `json:"sourceId"`
	Revision      int       `json:"revision"`
	ChunkID       string    `json:"chunkId"`
	ChunkOrdinal  int       `json:"chunkOrdinal"`
	Title         string    `json:"title"`
	Excerpt       string    `json:"excerpt"`
	Score         float64   `json:"score"`
	MatchedBy     string    `json:"matchedBy"`
	MatchedChunks int       `json:"matchedChunks"`
	ProductID     string    `json:"productId,omitempty"`
	ProductName   string    `json:"productName,omitempty"`
	ProductTags   []Tag     `json:"productTags,omitempty"`
	CaseTags      []CaseTag `json:"caseTags,omitempty"`
	SourceURL     string    `json:"sourceUrl,omitempty"`
	StartRune     int       `json:"startRune"`
	EndRune       int       `json:"endRune"`
	ChunkHash     string    `json:"chunkHash,omitempty"`
}

type SearchResponse struct {
	Query          string      `json:"query"`
	Terms          []string    `json:"terms"`
	Mode           string      `json:"mode"`
	UsedShortWords bool        `json:"usedShortWords"`
	VectorUsed     bool        `json:"vectorUsed"`
	Reranked       bool        `json:"reranked"`
	Degraded       bool        `json:"degraded"`
	Hits           []SearchHit `json:"hits"`
	Total          int         `json:"total"`
	Note           string      `json:"note,omitempty"`
}
