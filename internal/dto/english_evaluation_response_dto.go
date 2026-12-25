package dto

import "ai-tutor-backend/internal/helper"

type CorrectionItem struct {
	Original   string `json:"original" jsonschema:"required"`
	Correction string `json:"correction" jsonschema:"required"`
}

type AlternativeGroup struct {
	Original     string   `json:"original"`
	Alternatives []string `json:"alternatives"`
}

type EnglishEvaluationResponseDto struct {
	AlreadyCorrect      bool                `json:"already_correct" jsonschema:"required"`
	Corrections         []CorrectionItem    `json:"corrections" jsonschema:"required"`
	ParaphrasedVersion  string              `json:"paraphrased_versions" jsonschema:"required"`
	AlternativeVersions []AlternativeGroup `json:"alternative_versions" jsonschema:"required"`
	Reply               string              `json:"reply" jsonschema:"required"`
	EndScenario         bool                `json:"end_scenario" jsonschema:"required"`
	
}

var EnglishEvaluationResponsJSON = helper.GenerateSchema[EnglishEvaluationResponseDto]()