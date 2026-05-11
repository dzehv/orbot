package tools

import (
	"fmt"
	"os/exec"
	"strings"
)

// gitAction ...
func gitAction(args string) string {
	fmt.Printf("\033[35m>> git %s\033[0m\n", args)

	parsedArgs := strings.Fields(args)
	cmd := exec.Command("git", parsedArgs...)
	out, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Sprintf("git error: %v\noutput: %s", err, string(out))
	}

	if len(out) == 0 {
		return "command executed successfully with no output"
	}
	return string(out)
}
