package tools

import (
	"fmt"
	"os/exec"
)

// searchCode ...
func searchCode(pattern, path string) string {
	fmt.Printf("\033[33m>> searching for '%s' in %s\033[0m\n", pattern, path)

	cmd := exec.Command("grep", "-rn", pattern, path)
	out, err := cmd.CombinedOutput()

	if err != nil && cmd.ProcessState.ExitCode() == 1 {
		return "no matches found"
	} else if err != nil {
		return fmt.Sprintf("search error: %v\noutput: %s", err, string(out))
	}

	return string(out)
}
