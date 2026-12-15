package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"ictio/config"
	"strings"
)

type ModelData struct {
	URL         string
	APIKey      string
	Temperature float64
	TopP        float64
	Model       string
	MaxTokens   int
	Seed        int
	Stop        []string
}

type AnswerCheckResult struct {
	Verdict                string  `json:"verdict"`
	IsCorrect              bool    `json:"is_correct"`
	CorrectnessProbability float64 `json:"correctness_probability"`
	FamiliarityProbability float64 `json:"familiarity_probability"`
}

func ExecTest(fileName string) error {

	// Read filename first
	data, err := config.ReadIctioConfig(fileName)
	if err != nil {
		fmt.Println(err)
		return err
	}

	endpoint := strings.TrimSpace(data.OneModelURL)
	if endpoint == "" && data.OneModel == "" {
		return errors.New("decision model URL is required when using a decision model")
	}

	for k, v := range data.Prompts {
		fmt.Printf("Testing prompt: %s\n", k)
		modelResult, err := modelTesting(v.Prompt, ModelData{
			URL:         data.URL,
			APIKey:      data.APIKey,
			Temperature: data.Temperature,
			TopP:        data.TopP,
			Model:       data.Model,
			MaxTokens:   data.MaxTokens,
			Seed:        data.Seed,
			Stop:        data.Stop,
		})
		if err != nil {
			return err
		}
		var decisionResult any = AnswerCheckResult{}
		if endpoint != "" {
			decisionModel := data.OneModel
			if strings.TrimSpace(decisionModel) == "" {
				decisionModel = data.Model
			}
			decisionResult, err = decisionEndpoint(
				endpoint,
				data.OneModelAPIKey,
				decisionModel,
				v.Prompt,
				v.ExpectedAnswer,
				modelResult.Response,
			)
			if err != nil {
				return err
			}
			if err := prettyPrint(decisionResult); err != nil {
				return err
			}
		}

	}

	return nil
}

func prettyPrint(value any) error {
	prettyJSON, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("format decision result as JSON: %w", err)
	}

	fmt.Printf("Decision result:\n%s\n", prettyJSON)
	return nil
}
