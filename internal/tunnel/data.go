package tunnel

import (
	"fmt"
	"os/exec"
	"strings"
)

// Checks local interface data usage over the past month.
// Raw output prints only the bytes with no formatting.
func PrintDataUsage(interfaceName string, rawOutput bool) (err error) {
	var cmd *exec.Cmd
	if !rawOutput {
		// Get vnstat output in readable size
		cmd = exec.Command("vnstat", "-i", interfaceName, "-m", "--oneline")
	} else {
		// Get vnstat output in bytes
		cmd = exec.Command("vnstat", "-i", interfaceName, "-m", "--oneline", "b")
	}

	dataUsageBytes, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("failed to get data usage from vnstat: %w", err)
		return
	}
	dataUsage := strings.Split(string(dataUsageBytes), ";")
	if len(dataUsage) <= 10 {
		err = fmt.Errorf("unexpected vnstat output")
		return
	}

	if !rawOutput {
		fmt.Printf("Interface '%s': Total (rx+tx) data for this month: %s\n", interfaceName, dataUsage[10])
	} else {
		fmt.Printf("%s\n", dataUsage[10])
	}
	return
}
