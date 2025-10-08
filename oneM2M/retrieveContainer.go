package onem2m
import (
	"estimed_demo/utils"
	"fmt"
	"io"
	"log"
	"net/http"
)

// RetrieveContainer retrieves container details
func RetrieveContainer(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName string) error {
	url := fmt.Sprintf("%s:%s/%s/%s/%s", platformURL, platformPort, cse_name, App_Name, containerName)

	resp, err := utils.MakeOneM2MRequest("GET", url, "", 0, AE_ID)
	if err != nil {
		return fmt.Errorf("error retrieving container: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusOK {
		log.Println("✓ Container exists and is accessible")
		return nil
	}

	return fmt.Errorf("container not found: status %d, body: %s", resp.StatusCode, string(body))
}