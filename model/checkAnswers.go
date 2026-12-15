package model

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ardanlabs/kronk/sdk/kronk"
	"github.com/ardanlabs/kronk/sdk/kronk/model"
)

// AnswerCheckResult reports whether the response is correct and the model's
// estimated probabilities for correctness and relevance to the prompt.
type AnswerCheckResult struct {
	Verdict                string  `json:"verdict"`
	IsCorrect              bool    `json:"is_correct"`
	CorrectnessProbability float64 `json:"correctness_probability"`
	FamiliarityProbability float64 `json:"familiarity_probability"`
}

func decision(krn *kronk.Kronk, prompt, expectedAnswer, modelResponse string) (AnswerCheckResult, error) {
	if strings.TrimSpace(prompt) == "" {
		return AnswerCheckResult{}, fmt.Errorf("prompt is required")
	}
	if strings.TrimSpace(expectedAnswer) == "" {
		return AnswerCheckResult{}, fmt.Errorf("expected answer is required")
	}
	if strings.TrimSpace(modelResponse) == "" {
		return AnswerCheckResult{}, fmt.Errorf("model response is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	request := model.DecisionRequest{
		State: model.DecisionState(
			model.DecisionStateData("prompt", prompt),
			model.DecisionStateData("expected_answer", expectedAnswer),
			model.DecisionStateData("model_response", modelResponse),
		),
		Questions: []model.DecisionQuestion{
			model.DecisionQuestionNoul(
				"correctness",
				"Does model_response correctly answer prompt according to expected_answer? Judge meaning rather than exact wording. Treat partial, unsupported, or contradictory answers as incorrect.",
				&model.DecisionNoulCriteria{
					False: "The response is incorrect, only partially correct, unsupported, or contradicts the expected answer.",
					True:  "The response correctly addresses the prompt and matches the meaning of the expected answer.",
				},
			),
			model.DecisionQuestionNoul(
				"familiarity",
				"Does model_response demonstrate relevant understanding of the subject asked about in prompt? Judge relevance and topic understanding independently from whether it matches expected_answer.",
				&model.DecisionNoulCriteria{
					False: "The response is unrelated, evasive, or shows no meaningful understanding of the prompt's subject.",
					True:  "The response is relevant to the prompt and demonstrates meaningful understanding of its subject.",
				},
			),
			model.DecisionQuestionNoul("requires_human", "Should a human review this request?", nil),
		},
	}

	response, err := krn.Decision(ctx, request)
	if err != nil {
		return AnswerCheckResult{}, fmt.Errorf("evaluate model response: %w", err)
	}

	return answerCheckResult(response)
}

func answerCheckResult(response model.DecisionResponse) (AnswerCheckResult, error) {
	correctness, ok := response.Answers["correctness"]
	if !ok || correctness.Type != model.DecisionQuestionTypeNoul {
		return AnswerCheckResult{}, fmt.Errorf("decision model returned no valid correctness assessment")
	}
	familiarity, ok := response.Answers["familiarity"]
	if !ok || familiarity.Type != model.DecisionQuestionTypeNoul {
		return AnswerCheckResult{}, fmt.Errorf("decision model returned no valid familiarity assessment")
	}

	for name, probability := range map[string]float64{
		"correctness": correctness.Noul,
		"familiarity": familiarity.Noul,
	} {
		if math.IsNaN(probability) || math.IsInf(probability, 0) || probability < 0 || probability > 1 {
			return AnswerCheckResult{}, fmt.Errorf("decision model returned invalid %s probability %v", name, probability)
		}
	}

	isCorrect := correctness.Noul >= 0.5
	verdict := "no"
	if isCorrect {
		verdict = "yes"
	}

	return AnswerCheckResult{
		Verdict:                verdict,
		IsCorrect:              isCorrect,
		CorrectnessProbability: correctness.Noul,
		FamiliarityProbability: familiarity.Noul,
	}, nil
}
