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
	url := fmt.Sprintf("%s/%s/sandbox-ctrl/v1/applications", platformURL, sandbox_name)
	return utils.SendMECRequest("POST", url, payload)
}

// Step # 2: ConfirmMECAppReady checks the status of the MEC application instance until it reaches the "READY" state or times out. (/mec_app_support/v2/applications/{app_instance_id}/confirm_ready)
// Step # 3: Declare as a service to the MEC platform. (/mec_service_mgmt/v1/applications/{app_instance_id}/services)
// Step # 4: Create a subscription (/mec_app_support/v2/applications/{app_instance_id}/subscriptions)