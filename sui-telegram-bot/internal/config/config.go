package config

import (
	"os"
	"io/ioutil"
	"gopkg.in/yaml.v3"
)

// Config struct holds all configuration for the application.
type Config struct {
	Telegram struct {
		Token    string  `yaml:"token"`
		AdminIDs []int64 `yaml:"admin_ids"`
	} `yaml:"telegram"`
	SUI struct {
		APIHost  string `yaml:"api_host"`
		APIToken string `yaml:"api_token"`
	} `yaml:"sui_panel"`
}

// LoadConfig reads configuration from file.
func LoadConfig(path string) (*Config, error) {
	var cfg Config

	// Check if the file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// If not, try to copy from the example file
		examplePath := "configs/config.example.yml"
		data, err := ioutil.ReadFile(examplePath)
		if err != nil {
			return nil, err
		}
		err = ioutil.WriteFile(path, data, 0644)
		if err != nil {
			return nil, err
		}
	}


	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
