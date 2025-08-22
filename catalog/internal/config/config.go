package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const configFile = "config.yml"

type Config struct {
	Port             string           `yaml:"port"`
	Storages         Storages         `yaml:"storages"`
	ExternalServices ExternalServices `yaml:"external_services"`
}

type Storages struct {
	MongoDB string `yaml:"mongodb"`
}

type ExternalServices struct {
	PedigreeUrl  string `yaml:"pedigree_url"`
	AnalyticsUrl string `yaml:"analytics_url"`
}

func Init() (Config, error) {
	rawYAML, err := os.ReadFile(configFile)
	if err != nil {
		return Config{}, fmt.Errorf("error reading config file: %s", err.Error())
	}

	var configData Config
	err = yaml.Unmarshal(rawYAML, &configData)
	if err != nil {
		return Config{}, fmt.Errorf("error parsing yaml: %s", err.Error())
	}
	return configData, nil
}
