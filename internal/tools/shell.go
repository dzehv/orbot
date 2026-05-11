package tools

import (
	"fmt"
	"os/exec"
)

// executeCommand ...
func executeCommand(cmdStr string) string {
	fmt.Printf("\033[33m>> running command: %s\033[0m\n", cmdStr)
	cmd := exec.Command("sh", "-c", cmdStr)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("error: %v\noutput: %s", err, string(out))
	}
	return string(out)
}
