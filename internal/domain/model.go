package domain

const (
	RoleChat      = "chat"
	RoleEmbedding = "embedding"
	RoleVision    = "vision"
	RoleRerank    = "rerank"
)

var ModelRoles = []string{RoleChat, RoleEmbedding, RoleVision, RoleRerank}

type CapabilitySet struct {
	Chat      bool `json:"chat"`
	Streaming bool `json:"streaming"`
	Tools     bool `json:"tools"`
	Vision    bool `json:"vision"`
	Embedding bool `json:"embedding"`
	Rerank    bool `json:"rerank"`
}

// Supports reports whether a verified capability is sufficient for a role.
// Tool use is optional for chat: tool-less models use the bounded fixed path.
func (c CapabilitySet) Supports(role string) bool {
	switch role {
	case RoleChat:
		return c.Chat
	case RoleEmbedding:
		return c.Embedding
	case RoleVision:
		return c.Vision
	case RoleRerank:
		return c.Rerank
	}
	return false
}

type CapabilityCheck struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	Status    string `json:"status"` // passed | failed | skipped
	Detail    string `json:"detail"`
	LatencyMs int64  `json:"latencyMs"`
}

type ModelTestReport struct {
	OK           bool              `json:"ok"`
	Fingerprint  string            `json:"fingerprint"`
	Protocol     string            `json:"protocol"`
	BaseURL      string            `json:"baseUrl"`
	Model        string            `json:"model"`
	Capabilities CapabilitySet     `json:"capabilities"`
	Dimension    int               `json:"dimension"`
	Checks       []CapabilityCheck `json:"checks"`
	ErrorCode    string            `json:"errorCode,omitempty"`
	ErrorMessage string            `json:"errorMessage,omitempty"`
	RetryAfterMs int64             `json:"retryAfterMs,omitempty"`
	TestedAt     string            `json:"testedAt"`
}

type ModelProfile struct {
	ID                string        `json:"id"`
	DisplayName       string        `json:"displayName"`
	Protocol          string        `json:"protocol"`
	BaseURL           string        `json:"baseUrl"`
	Model             string        `json:"model"`
	CredentialMask    string        `json:"credentialMask"`
	HasCredential     bool          `json:"hasCredential"`
	Capabilities      CapabilitySet `json:"capabilities"`
	Dimension         int           `json:"dimension"`
	ConfigFingerprint string        `json:"configFingerprint"`
	VerifiedAt        string        `json:"verifiedAt"`
	AssignedRoles     []string      `json:"assignedRoles"`
	CreatedAt         string        `json:"createdAt"`
	UpdatedAt         string        `json:"updatedAt"`
}

type ModelProfileInput struct {
	ID                string `json:"id"`
	DisplayName       string `json:"displayName"`
	Protocol          string `json:"protocol"`
	BaseURL           string `json:"baseUrl"`
	Model             string `json:"model"`
	APIKey            string `json:"apiKey"` // write-only; never returned by any API
	AllowLoopbackHTTP bool   `json:"allowLoopbackHttp"`
}

type ModelAssignments struct {
	Chat      string `json:"chat"`
	Embedding string `json:"embedding"`
	Vision    string `json:"vision"`
	Rerank    string `json:"rerank"`
}
