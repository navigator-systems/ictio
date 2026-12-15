package model

import (
	"errors"
	"fmt"
	"ictio/config"
	"os"
	"strings"
	"text/tabwriter"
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
	table, err := formatDecisionTable(value)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprint(os.Stdout, table); err != nil {
		return fmt.Errorf("print decision result table: %w", err)
	}
	return nil
}

type decisionTableRow struct {
	assessment  string
	decision    string
	probability float64
}

func formatDecisionTable(value any) (string, error) {
	var rows []decisionTableRow
	switch result := value.(type) {
	case AnswerCheckResult:
		rows = []decisionTableRow{
			{assessment: "Correctness", decision: yesNo(result.IsCorrect), probability: result.CorrectnessProbability},
			{assessment: "Familiarity", decision: yesNo(result.FamiliarityProbability >= 0.5), probability: result.FamiliarityProbability},
		}
	case EndpointDecisionResult:
		rows = []decisionTableRow{
			{assessment: "Correctness", decision: yesNo(result.IsCorrect), probability: result.CorrectnessProbability},
			{assessment: "Familiarity", decision: yesNo(result.IsFamiliar), probability: result.FamiliarityProbability},
			{assessment: "Requires human", decision: yesNo(result.RequiresHuman), probability: result.RequiresHumanProbability},
		}
	default:
		return "", fmt.Errorf("format decision result: unsupported type %T", value)
	}

	var output strings.Builder
	writer := tabwriter.NewWriter(&output, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "Decision result"); err != nil {
		return "", fmt.Errorf("write decision result title: %w", err)
	}
	if _, err := fmt.Fprintln(writer, "Assessment\tDecision\tProbability"); err != nil {
		return "", fmt.Errorf("write decision result header: %w", err)
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%.1f%%\n", row.assessment, row.decision, row.probability*100); err != nil {
			return "", fmt.Errorf("write decision result row: %w", err)
		}
	}
	if err := writer.Flush(); err != nil {
		return "", fmt.Errorf("format decision result table: %w", err)
	}
	return output.String(), nil
}

func yesNo(value bool) string {
	if value {
		return "Yes"
	}
	return "No"
}
