package mec

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	model "estimed_demo/Model"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func CreateMECApp(platformURL, platformPort, sandbox_name string, payload *model.AppInstance) (map[string]interface{}, error) {
	client := &http.Client{Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	reqBody, err := json.Marshal(payload)
	log.Println(string(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %v", err)
	}

	url := fmt.Sprintf("%s/%s/sandbox-ctrl/v1/applications", platformURL, sandbox_name)
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Go-http-client/1.1")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("failed to create MEC app, status: %s", resp.Status)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %v", err)
	}
	return response, nil
}
