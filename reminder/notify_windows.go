package reminder

import (
	"fmt"
	"os/exec"
	"strings"
)

func platformNotify(msg string) error {
	escaped := strings.ReplaceAll(msg, "\"", "`\"")
	cmd := exec.Command(
		"powershell",
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		fmt.Sprintf(`New-BurntToastNotification -Text "Event Reminder", "%s"`, escaped),
	)
	return cmd.Run()
}
