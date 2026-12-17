package monitor

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/FilipeOliveira65/lookana/internal/models"
)

func PingMonitor(websiteDns string) models.PingResult {
	dnsToConsult := websiteDns
	pingReturn := make(map[string]any)

	var cmd *exec.Cmd

	cmd = exec.Command("ping", "-c", "3", dnsToConsult)

	pingResult, err := cmd.CombinedOutput()
	if err != nil {
		var pingOutput = string(pingResult)

		fmt.Println("Wasn't possible register consult the service result due to: ", pingOutput)

		// if !strings.Contains(pingOutput, "No address associated with hostname") {
		// 	fmt.Println("Got an error here", err.Error())
		// }
	}

	pingReturn["service-name"] = websiteDns

	if strings.Contains(string(pingResult), "No address associated with hostname") ||
		strings.Contains(string(pingResult), "Temporary failure in name resolution") {
		return models.PingResult{
			ServiceName:   websiteDns,
			ServiceStatus: "offline",
		}
	}

	return models.PingResult{
		ServiceName:   websiteDns,
		ServiceStatus: "online",
	}
}
