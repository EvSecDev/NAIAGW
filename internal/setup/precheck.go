package setup

import (
	"fmt"
	"os"
	"os/exec"
)

// Runs pre-flight checks on local system to ensure supported state.
func CheckSystem() (err error) {
	// Ensure required commands are on system
	requiredCommands := []string{"ip", "nft", "vnstat"}
	var missingCommands []string
	for _, requiredCommand := range requiredCommands {
		_, err := exec.LookPath(requiredCommand)
		if err != nil {
			missingCommands = append(missingCommands, requiredCommand)
		}
	}
	if len(missingCommands) > 0 {
		err = fmt.Errorf("missing required commands: %q", missingCommands)
		return
	}

	if os.Geteuid() != 0 {
		err = fmt.Errorf("this program must be run with root privileges")
		return
	}

	return
}
