package model

import (
	"fmt"
	"ictio/config"

	"github.com/ardanlabs/kronk/sdk/kronk"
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

func ExecTest(fileName string) error {

	// Read filename first
	data, err := config.ReadIctioConfig(fileName)
	if err != nil {
		fmt.Println(err)
		return err
	}
	var krn *kronk.Kronk
	if data.OneModel != "" {
		krn, err = setupKronk(data.OneModel)

		if err != nil {
			return err
		}
	}

	var decisionResult AnswerCheckResult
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
		if data.OneModel != "" {
			decisionResult, err = decision(krn, v.Prompt, v.ExpectedAnswer, modelResult.Response)
			if err != nil {
				return err
			}
		}

		fmt.Printf("Decision result: %+v\n", decisionResult)

	}

	/*


		if oneModelSet == oneModelURLSet {
			return fmt.Errorf("set exactly one of system_one_model or system_one_model_url")
		}

		if oneModelSet {
			krn, err := setupKronkandCheck(data.OneModel)
			if err != nil {
				return err

			}

			fmt.Println("Kronk setup complete.", krn.SystemInfo())
		}*/
	return nil
}

func setupKronk(oneModel string) (*kronk.Kronk, error) {
	// Setup kronk first, download model if needed
	modelKronk, err := installSystem(oneModel)
	if err != nil {
		fmt.Println(err)
		return &kronk.Kronk{}, err
	}

	// Load the model into kronk
	krn, err := newKronk(modelKronk)
	if err != nil {
		fmt.Println(err)
		return &kronk.Kronk{}, err
	}
	fmt.Println(krn.SystemInfo())
	return krn, nil

}
