package tools

import (
	"fmt"
	"os"
)

// readFile ...
func readFile(path string) string {
	fmt.Printf("\033[36m>> reading file: %s\033[0m\n", path)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("error reading file: %v", err)
	}
	return string(data)
}

// writeFile ...
func writeFile(path, content string) string {
	fmt.Printf("\033[36m>> writing file: %s\033[0m\n", path)
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		return fmt.Sprintf("error writing file: %v", err)
	}
	return "file written successfully"
}
