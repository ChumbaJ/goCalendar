package reminder

import (
	"fmt"
	"os/exec"
	"strings"
)

func platformNotify(msg string) error {
	// Use osascript to show a native notification on macOS
	escaped := strings.ReplaceAll(msg, "\"", "\\\"")
	script := fmt.Sprintf(`display notification "%s" with title "Event Reminder"`, escaped)
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}
