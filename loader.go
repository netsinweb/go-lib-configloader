package configloader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// `Load` reads a configuration file in JSON format and unmarshals it into a pointer of the specified type.
// If a file path is provided—for instance, via command-line arguments—that path is used;
// otherwise, the program looks for a "config.json" file in the same directory as the executable.
func Load[T any](configFileName string) (*T, error) {
	const defaultConfigFileName = "config.json"

	if configFileName == "" {
		exe, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("could not get executable path: %w", err)
		}
		configFileName = filepath.Join(filepath.Dir(exe), defaultConfigFileName)
	}

	b, err := os.ReadFile(configFileName)
	if err != nil {
		return nil, fmt.Errorf("could not read config file %s: %w", configFileName, err)
	}

	var config T
	if err := json.Unmarshal(b, &config); err != nil {
		return nil, fmt.Errorf("the configuration file format (JSON) is invalid: %w", err)
	}

	return &config, nil
}
