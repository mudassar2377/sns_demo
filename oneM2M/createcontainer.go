package onem2m

import (
	"estimed_demo/utils"
	"fmt"
	"io"
	"log"
	"net/http"
)

// CreateContainer creates a container under the AE
func CreateContainer(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName string) error {
	log.Println("Creating Container...")

	reqBody := fmt.Sprintf(`{
		"m2m:cnt": {
			"rn": "%s",
			"mni": 10,
			"lbl": ["Data/Telemetry"]
		}
	}`, containerName)

	url := fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_name, App_Name)
	log.Println("url (Create Container):", url)
	resp, err := utils.MakeOneM2MRequest("POST", url, reqBody, 3, AE_ID)
	if err != nil {
		return fmt.Errorf("request error: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusCreated {
		log.Println("✓ Container created successfully")
		return nil
	} else if resp.StatusCode == http.StatusConflict {
		log.Println("⚠ Container already exists")
		return nil
	}

	return fmt.Errorf("failed to create container: status %d, body: %s", resp.StatusCode, string(body))
}