package encoding

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/hive-bootcamp/final-project-encoding-go/models"
	"gopkg.in/yaml.v3"
)

// JSONData тип для перекодирования из JSON в YAML
type JSONData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// YAMLData тип для перекодирования из YAML в JSON
type YAMLData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// MyEncoder интерфейс для структур YAMLData и JSONData
type MyEncoder interface {
	Encoding() error
}

// Encoding перекодирует файл из JSON в YAML
func (j *JSONData) Encoding() error {
	// ниже реализуйте метод
	// ...
	jsonData, err := os.ReadFile(j.FileInput)
	if err != nil {
		return fmt.Errorf("failed reading JSON: %w", err)
	}

	if err := json.Unmarshal(jsonData, &j.DockerCompose); err != nil {
		return fmt.Errorf("invalid JSON format: %w", err)
	}
	yamlData, err := yaml.Marshal(j.DockerCompose)
	if err != nil {
		return fmt.Errorf("failed marshal to YAML: %w", err)
	}

	if err := os.WriteFile(j.FileInput, yamlData, 0644); err != nil {
		return fmt.Errorf("failed to write YAML file: %w", err)
	}

	return nil
}

// Encoding перекодирует файл из YAML в JSON
func (y *YAMLData) Encoding() error {
	// Ниже реализуйте метод
	// ...
	yamlData, err := os.ReadFile(y.FileInput)
	if err != nil {
		return fmt.Errorf("failed reading YAML: %w", err)
	}

	if err := yaml.Unmarshal(yamlData, &y.DockerCompose); err != nil {
		return fmt.Errorf("invalid YAML format: %w", err)
	}
	jsonData, err := json.Marshal(y.DockerCompose)
	if err != nil {
		return fmt.Errorf("failed marshal to JSON: %w", err)
	}

	if err := os.WriteFile(y.FileInput, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	return nil
}
