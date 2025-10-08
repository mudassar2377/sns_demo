package onem2m
import (
	"estimed_demo/utils"
	"fmt"
	"io"
	"log"
	"net/http"
)

// RetrieveLatestData retrieves the latest ContentInstance from the container
func RetrieveLatestData(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName string) (string, error) {
	// Use 'la' (latest) to get the most recent ContentInstance
	// ToDo: Fix variable name cse_id to cse_name // check this file
	url := fmt.Sprintf("%s:%s/%s/%s/%s/la", platformURL, platformPort, cse_name, App_Name, containerName)

	resp, err := utils.MakeOneM2MRequest("GET", url, "", 0, AE_ID)
	if err != nil {
		return "", fmt.Errorf("error retrieving data: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusOK {
		log.Println("✓ Latest data retrieved successfully")
		return string(body), nil
	}

	return "", fmt.Errorf("failed to retrieve data: status %d", resp.StatusCode)
}