package onem2m
import (
	"estimed_demo/utils"
	"fmt"
	"io"
	"log"
	"net/http"
)

// CreateAE creates an Application Entity on the oneM2M platform
func CreateAE(platformURL, platformPort, cse_name, App_Name, App_Id, AE_ID string) error {
	log.Println("Creating Application Entity (AE)...")

	reqBody := fmt.Sprintf(`{
		"m2m:ae": {
			"rn": "%s",
			"api": "%s",
			"rr": true,
			"lbl": ["Type/SmartCar", "Category/Vehicle"],
			"srv": ["3"]
		}
	}`, App_Name, App_Id)

	url := fmt.Sprintf("%s:%s/%s", platformURL, platformPort, cse_name)
	log.Println("url (Create AE):", url)
	resp, err := utils.MakeOneM2MRequest("POST", url, reqBody, 2, AE_ID)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusCreated {
		log.Println("✓ Application Entity (AE) created successfully")
		return nil
	} else if resp.StatusCode == http.StatusConflict || resp.StatusCode == http.StatusForbidden {
		log.Println("⚠ AE already exists")
		return nil
	}

	return fmt.Errorf("failed to create AE: status %d, body: %s", resp.StatusCode, string(body))
}