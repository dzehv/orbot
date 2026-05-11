package tools

import (
	"fmt"
	"os"
	"strings"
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

// patchFile replaces a specific block of text to avoid full file rewrites
func patchFile(path, search, replace string) string {
	fmt.Printf("\033[36m>> patching file: %s\033[0m\n", path)

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("error reading file: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, search) {
		return "error: exact search string not found in file. ensure indents and line breaks match perfectly."
	}

	// replace only the first occurrence to be safe
	newContent := strings.Replace(content, search, replace, 1)

	err = os.WriteFile(path, []byte(newContent), 0644)
	if err != nil {
		return fmt.Sprintf("error writing file: %v", err)
	}

	return "file patched successfully"
}

// listDirectory ...
func listDirectory(path string) string {
	fmt.Printf("\033[36m>> listing directory: %s\033[0m\n", path)
	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Sprintf("error reading directory: %v", err)
	}

	var sb strings.Builder
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		mode := info.Mode()
		sb.WriteString(fmt.Sprintf("%s %9d %s\n", mode.String(), info.Size(), entry.Name()))
	}
	return sb.String()
}
