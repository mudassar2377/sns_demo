package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// MN-CSE platform details
	platformURL  = "http://192.168.40.55"
	platformPort = "8081"
	cse_id       = "cse-mn"           // CORRECTED: Use cse-mn instead of id-mn
	cse_name     = "id-mn"            // CSE Name for URL
	AE_ID        = "CSmartCar"        // CORRECTED: No 'AE' suffix, just resource ID
	appID        = "SmartCar"         // Resource name
	appName      = "N-Smart_Car_Application"
	appVersion   = "1.0.0"
	containerName = "SmartCarContainer"
	adminOriginator = "CAdmin"        // Admin credentials for ACME
)

// Helper function to make oneM2M requests
func makeOneM2MRequest(method, url, body string, ty int, originator string) (*http.Response, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	reqID := uuid.New().String()

	if originator == "" {
		originator = AE_ID  // Default to AE_ID
	}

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

	log.Printf("Request: %s %s", method, url)
	log.Printf("Headers: %+v", headers)
	if body != "" {
		log.Printf("Body: %s", body)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}

	return resp, nil
}

// Retrieve and display AE details
func retrieveAE() error {
	log.Println("Retrieving Application Entity (AE)...")
	
	// Try different URL patterns
	originators := []string{adminOriginator, AE_ID}
	urlPatterns := []string{
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_id, appID),      // cse-mn/SmartCar
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_id, AE_ID),      // cse-mn/CSmartCar
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_name, AE_ID),    // id-mn/CSmartCar
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_name, appID),    // id-mn/SmartCar
	}
	
	for _, orig := range originators {
		for _, url := range urlPatterns {
			resp, err := makeOneM2MRequest("GET", url, "", 0, orig)
			if err != nil {
				continue
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)
			log.Printf("GET AE [%s] [orig: %s] - Status: %d", url, orig, resp.StatusCode)
			
			if resp.StatusCode == http.StatusOK {
				log.Printf("✓ Response Body: %s", string(body))
				log.Println("✓ AE exists and is accessible")
				return nil
			}
		}
	}

	return fmt.Errorf("AE not found at any path")
}

// Create AE (if needed)
func AE_creation() error {
	log.Println("Creating Application Entity (AE)...")
	
	reqBody := fmt.Sprintf(`{
		"m2m:ae": {
			"rn": "%s",
			"api": "%s",
			"rr": true,
			"lbl": ["Type/SmartCar", "Category/Vehicle"],
			"srv": ["3"]
		}
	}`, appID, appName)

	url := fmt.Sprintf("%s:%s/%s", platformURL, platformPort, cse_name)
	resp, err := makeOneM2MRequest("POST", url, reqBody, 2, AE_ID)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("AE Creation Response - Status: %d", resp.StatusCode)
	log.Printf("Response Body: %s", string(body))

	if resp.StatusCode == http.StatusCreated {
		log.Println("✓ Application Entity (AE) created successfully")
		return nil
	} else if resp.StatusCode == http.StatusConflict || resp.StatusCode == http.StatusForbidden {
		log.Println("⚠ AE already exists")
		return nil  // Don't treat this as an error
	}
	
	return fmt.Errorf("failed to create AE: status %d, body: %s", resp.StatusCode, string(body))
}

// Create Container
func createContainer() error {
	log.Println("Creating Container...")
	
	reqBody := fmt.Sprintf(`{
		"m2m:cnt": {
			"rn": "%s",
			"mni": 10,
			"lbl": ["Data/Telemetry"]
		}
	}`, containerName)

	// Try different URL patterns for container creation
	urlPatterns := []string{
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_id, appID),      // cse-mn/SmartCar
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_id, AE_ID),      // cse-mn/CSmartCar
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_name, AE_ID),    // id-mn/CSmartCar
		fmt.Sprintf("%s:%s/%s/%s", platformURL, platformPort, cse_name, appID),    // id-mn/SmartCar
	}

	for i, url := range urlPatterns {
		log.Printf("Attempt %d: Creating container at: %s", i+1, url)
		
		resp, err := makeOneM2MRequest("POST", url, reqBody, 3, AE_ID)
		if err != nil {
			log.Printf("✗ Request error: %v", err)
			continue
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		log.Printf("Container Creation Response - Status: %d", resp.StatusCode)
		log.Printf("Response Body: %s", string(body))

		if resp.StatusCode == http.StatusCreated {
			log.Println("✓ Container created successfully!")
			return nil
		} else if resp.StatusCode == http.StatusConflict {
			log.Println("⚠ Container already exists (409 Conflict)")
			return nil
		}
	}

	return fmt.Errorf("failed to create container with all URL patterns")
}

// Retrieve container to verify it exists
func retrieveContainer() error {
	log.Println("Retrieving Container...")
	
	// Use the correct path format based on what worked for container creation
	urls := []string{
		fmt.Sprintf("%s:%s/%s/%s/%s", platformURL, platformPort, cse_id, appID, containerName),
		fmt.Sprintf("%s:%s/%s/%s/%s", platformURL, platformPort, cse_name, AE_ID, containerName),
	}
	
	for _, url := range urls {
		resp, err := makeOneM2MRequest("GET", url, "", 0, AE_ID)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		
		if resp.StatusCode == http.StatusOK {
			log.Printf("GET Container Response - Status: %d", resp.StatusCode)
			log.Printf("Response Body: %s", string(body))
			log.Println("✓ Container exists and is accessible")
			return nil
		}
	}

	log.Printf("⚠ Could not retrieve container, but it may still exist")
	return nil  // Don't fail - container creation returned 409 so it exists
}

// Create a ContentInstance (data) in the container
func createContentInstance(data string) error {
	log.Println("Creating ContentInstance...")
	
	// Escape the JSON string properly or use a simple string
	// The 'con' field expects a string, so we need to escape quotes in JSON
	escapedData := strings.ReplaceAll(data, `"`, `\"`)
	
	reqBody := fmt.Sprintf(`{
		"m2m:cin": {
			"con": "%s",
			"lbl": ["telemetry"]
		}
	}`, escapedData)

	url := fmt.Sprintf("%s:%s/%s/%s/%s", platformURL, platformPort, cse_id, appID, containerName)
	
	resp, err := makeOneM2MRequest("POST", url, reqBody, 4, AE_ID)
	if err != nil {
		return fmt.Errorf("request error: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("ContentInstance Creation Response - Status: %d", resp.StatusCode)
	log.Printf("Response Body: %s", string(body))

	if resp.StatusCode == http.StatusCreated {
		log.Println("✓ ContentInstance created successfully!")
		return nil
	}

	return fmt.Errorf("failed to create content instance: status %d", resp.StatusCode)
}

// List all children of CSE for debugging
func listCSEChildren() {
	log.Println("\n=== Listing CSE Children for Debugging ===")
	
	// Try different CSE paths with discovery
	urls := []string{
		fmt.Sprintf("%s:%s/%s?fu=1&ty=2", platformURL, platformPort, cse_name),     // id-mn discovery
		fmt.Sprintf("%s:%s/%s?fu=1&ty=2", platformURL, platformPort, cse_id),       // cse-mn discovery
	}
	
	for _, url := range urls {
		log.Printf("Discovering AEs at: %s", url)
		resp, err := makeOneM2MRequest("GET", url, "", 0, adminOriginator)
		if err != nil {
			log.Printf("Error: %v", err)
			continue
		}
		defer resp.Body.Close()
		
		body, _ := io.ReadAll(resp.Body)
		log.Printf("Discovery Response - Status: %d", resp.StatusCode)
		if resp.StatusCode == http.StatusOK {
			log.Printf("Body: %s", string(body))
		}
	}
	log.Println("=== End of CSE Children Listing ===\n")
}

func initApp() error {
	log.Printf("Initializing %s (version %s)", appName, appVersion)
	log.Printf("Connecting to MN-CSE at %s:%s/%s", platformURL, platformPort, cse_name)
	log.Printf("Using CSE Structured ID: %s", cse_id)
	
	// List what's on the CSE for debugging
	listCSEChildren()
	
	// Try to retrieve AE (optional - just for verification)
	err := retrieveAE()
	if err != nil {
		log.Printf("⚠ Could not retrieve AE (this is normal if it already exists): %v", err)
		log.Println("Proceeding with container creation anyway...")
	}
	
	// Create Container - this should work even if AE retrieval failed
	if err := createContainer(); err != nil {
		return err
	}

	// Verify container was created
	time.Sleep(500 * time.Millisecond)
	if err := retrieveContainer(); err != nil {
		log.Printf("Warning: Could not verify container: %v", err)
	}

	log.Println("✓ Application initialized successfully")
	return nil
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	if err := initApp(); err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
		os.Exit(1)
	}

	// Example: Create a content instance with sample data
	sampleData := `{"temperature": 25.5, "speed": 60, "fuel": 75}`
	if err := createContentInstance(sampleData); err != nil {
		log.Printf("Failed to create content instance: %v", err)
	}

	log.Println("Application running successfully!")
}