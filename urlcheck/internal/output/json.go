package output

import (
	"encoding/json"
	"fmt"
	"os"
	"urlcheck/internal/model"
)

func WtiteJSONFile(path string, result []model.Result) error {
	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	if err := os.WriteFile(path, b, 0644); err != nil {
		return fmt.Errorf("white json file: %w", err)
	}
	return nil
}
