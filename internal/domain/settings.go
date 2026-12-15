package domain

type AppSettings struct {
	DefaultMode         string `json:"defaultMode"`
	DefaultScope        string `json:"defaultScope"`
	DefaultStrength     string `json:"defaultStrength"`
	DefaultQuantity     int    `json:"defaultQuantity"`
	AutoAnalyze         bool   `json:"autoAnalyze"`
	AutoWiki            bool   `json:"autoWiki"`
	VisionUploadEnabled bool   `json:"visionUploadEnabled"`
}
