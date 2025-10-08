package utils

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"crypto/tls"

	"github.com/google/uuid"
)

// MakeOneM2MRequest creates and sends a oneM2M HTTP request
func MakeOneM2MRequest(method, url, body string, ty int, originator string) (*http.Response, error) {
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	},
		Timeout: 10 * time.Second}
	reqID := uuid.New().String()

	// if originator == "" {
	// 	originator = AE_ID
	// }

	headers := map[string]string{
		"X-M2M-Origin": originator,
		"X-M2M-RI":     reqID,
		"X-M2M-RVI":    "3",
		"Accept":       "application/json",
	}

	if method == "POST" {
		headers["Content-Type"] = fmt.Sprintf("application/json;ty=%d", ty)
	}

	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}

	return resp, nil
}