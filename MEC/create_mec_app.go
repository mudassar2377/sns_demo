package mec

import (
	"encoding/json"
	model "estimed_demo/Model"
	"fmt"
	"log"
	"estimed_demo/utils"
)

// Step # 1: CreateMECApp creates a MEC application instance id on the specified MEC platform and Switches to confirm Ready State.
func CreateMECApp(platformURL, platformPort, sandbox_name string, payload *model.AppInstance) (map[string]interface{}, error) {
	reqBody, err := json.Marshal(payload)
	log.Println(string(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %v", err)
	}
	url := fmt.Sprintf("%s:%s/%s/sandbox-ctrl/v1/applications", platformURL, platformPort, sandbox_name)
	resp, err := utils.SendMECRequest("POST", url, payload)
	if err != nil {
		return nil, fmt.Errorf("failed to create MEC app: %v", err)
	}
	defer resp.Body.Close()

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if resp.StatusCode != 201 {
		return nil, fmt.Errorf("failed to create MEC app, status code: %d, response: %v", resp.StatusCode, response)
	}
	return response, nil
}

// Step # 2: Create ConfirmMECAppReady of the MEC application instance until it reaches the "READY" state or times out. (/mec_app_support/v2/applications/{app_instance_id}/confirm_ready)
func ConfirmMECAppReady(platformURL, platformPort, sandbox_name,mec_platform, appInstanceID string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s:%s/%s/%s/mec_app_support/v2/applications/%s/confirm_ready", platformURL, platformPort, sandbox_name, mec_platform,appInstanceID)
	// Request body
	payload := model.ConfirmReady{
		Indication: "READY",
	}
	resp, err := utils.SendMECRequest("POST", url, &payload)
	if err != nil {
		return nil, fmt.Errorf("failed to confirm MEC app ready: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 204 {
		return nil, fmt.Errorf("failed to confirm MEC app ready, status code: %d", resp.StatusCode)
	}
	return nil, nil
}

// Step # 3: Declare as a service to the MEC platform. (/mec_service_mgmt/v1/applications/{app_instance_id}/services)
// Step # 4: Create a subscription (/mec_app_support/v2/applications/{app_instance_id}/subscriptions)