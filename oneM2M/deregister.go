package onem2m

import (
	"estimed_demo/utils"
	"fmt"
	"io"
	"log"
	"net/http"
)

// DeregisterAE deregisters the AE from the oneM2M platform
func DeregisterAE(platformURL, platformPort, cseName, appName, aeID string) error {
	aeResource := fmt.Sprintf("%s/%s/%s/%s", platformURL, platformPort, cseName, appName)
	resp, err := utils.MakeOneM2MRequest("DELETE", aeResource, "", 2, aeID)
	if err != nil {
		return fmt.Errorf("failed to deregister AE: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("failed to deregister AE, status: %s, response: %s", resp.Status, string(body))
	}

	log.Printf("✓ AE deregistered successfully, response: %s", string(body))
	return nil
}
