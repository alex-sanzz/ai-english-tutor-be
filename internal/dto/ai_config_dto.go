package dto

type AiConfigDto struct {
	Message string `json:"message,omitempty"`
	NumOfAlternativeVersion string `json:"num_of_alternative_version"`
	AlternativeVersion bool `json:"alternative_version"`
	CulturalContext string `json:"cultural_context"`
	ParaphraseVersion bool `json:"paraphrase_version"`
}