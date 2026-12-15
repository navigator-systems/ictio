package config

import (
	"os"

	"github.com/BurntSushi/toml"
)

type IctioConfig struct {
	Model          string             `toml:"model"`
	OneModel       string             `toml:"system_one_model"`
	OneModelURL    string             `toml:"system_one_model_url"`
	OneModelAPIKey string             `toml:"system_one_model_api_key,omitempty"`
	Prompts        map[string]Prompts `toml:"prompts"`
	URL            string             `toml:"url"`
	APIKey         string             `toml:"api_key,omitempty"`
	Temperature    float64            `toml:"temperature"`
	TopP           float64            `toml:"top_p"`
	MaxTokens      int                `toml:"max_tokens"`
	Seed           int                `toml:"seed"`
	Stop           []string           `toml:"stop"`
}

type Prompts struct {
	Prompt         string `toml:"prompt"`
	ExpectedAnswer string `toml:"expected_answer"`
}

func ReadIctioConfig(cfgFile string) (IctioConfig, error) {
	var ictioConfig IctioConfig

	if _, err := os.Stat(cfgFile); err != nil {
		return ictioConfig, err
	}

	_, err := toml.DecodeFile(cfgFile, &ictioConfig)
	if err != nil {
		return ictioConfig, err
	}

	return ictioConfig, nil
}
