package config

import (
	"os"

	"github.com/BurntSushi/toml"
)

type IctioConfig struct {
	Model       string   `toml:"model"`
	Prompts     []string `toml:"prompts"`
	URL         string   `toml:"url"`
	APIKey      string   `toml:"api_key,omitempty"`
	Temperature float64  `toml:"temperature"`
	TopP        float64  `toml:"top_p"`
	MaxTokens   int      `toml:"max_tokens"`
	Seed        int      `toml:"seed"`
	Stop        []string `toml:"stop"`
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
