package onem2m
import (
	"estimed_demo/utils"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

// CreateContentInstance creates a ContentInstance (data) in the container
func CreateContentInstance(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName, data string) error {
	log.Printf("Creating ContentInstance with data: %s", data)

	// Escape JSON quotes in the content field
	escapedData := strings.ReplaceAll(data, `"`, `\"`)

	reqBody := fmt.Sprintf(`{
		"m2m:cin": {
			"con": "%s",
			"lbl": ["telemetry"]
		}
	}`, escapedData)

	url := fmt.Sprintf("%s:%s/%s/%s/%s", platformURL, platformPort, cse_name, App_Name, containerName)

	resp, err := utils.MakeOneM2MRequest("POST", url, reqBody, 4, AE_ID)
	if err != nil {
		return fmt.Errorf("request error: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusCreated {
		log.Println("✓ ContentInstance created successfully")
		return nil
	}

	return fmt.Errorf("failed to create content instance: status %d, body: %s", resp.StatusCode, string(body))
}