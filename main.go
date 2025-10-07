package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"crypto/tls"
	"math/rand"
	"os/signal"
	"syscall"

	"github.com/google/uuid"
)

const (
	// MN-CSE platform details
	platformURL   = "https://192.168.40.57"
	platformPort  = "/sbxt8mvfg1/mep1/meep-acme-mn-cse"
	cse_id        = "cse-mn"     // CSE Structured ID
	cse_name      = "mep-cse-mn"      // CSE Name (for some API calls)
	AE_ID         = "CSmartCar"  // Application Entity ID
	App_Name        = "SmartCar"   // Application Resource Name
	App_Id       = "N-Smart_Car_Application"
	appVersion    = "1.0.0"
	containerName = "SmartCarContainer"
)

// makeOneM2MRequest creates and sends a oneM2M HTTP request
func makeOneM2MRequest(method, url, body string, ty int, originator string) (*http.Response, error) {
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	},
		Timeout: 10 * time.Second}
	reqID := uuid.New().String()

	if originator == "" {
		originator = AE_ID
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

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}

	return resp, nil
}

// createAE creates an Application Entity on the oneM2M platform
func createAE() error {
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
	resp, err := makeOneM2MRequest("POST", url, reqBody, 2, AE_ID)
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

// createContainer creates a container under the AE
func createContainer() error {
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
	resp, err := makeOneM2MRequest("POST", url, reqBody, 3, AE_ID)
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

// retrieveContainer retrieves container details
func retrieveContainer() error {
	url := fmt.Sprintf("%s:%s/%s/%s/%s", platformURL, platformPort, cse_name, App_Name, containerName)

	resp, err := makeOneM2MRequest("GET", url, "", 0, AE_ID)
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

// createContentInstance creates a ContentInstance (data) in the container
func createContentInstance(data string) error {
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

	resp, err := makeOneM2MRequest("POST", url, reqBody, 4, AE_ID)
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

// retrieveLatestData retrieves the latest ContentInstance from the container
func retrieveLatestData() (string, error) {
	// Use 'la' (latest) to get the most recent ContentInstance
	url := fmt.Sprintf("%s:%s/%s/%s/%s/la", platformURL, platformPort, cse_id, App_Name, containerName)

	resp, err := makeOneM2MRequest("GET", url, "", 0, AE_ID)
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

// initApp initializes the application and connects to the oneM2M platform
func initApp() error {
	log.Printf("Initializing %s (version %s)", App_Id, appVersion)
	log.Printf("Connecting to MN-CSE: %s:%s", platformURL, platformPort)
	// Create AE
	if err := createAE(); err != nil {
		return err
	}
	// Wait briefly to ensure AE is registered
	time.Sleep(2 * time.Second)

	// Create Container
	if err := createContainer(); err != nil {
		return err
	}

	// Verify container
	if err := retrieveContainer(); err != nil {
		log.Printf("Warning: Could not verify container: %v", err)
	}

	log.Println("✓ Application initialized successfully")
	return nil
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	// Handle graceful shutdown on system kill signals
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		latestData, err := retrieveLatestData()
		if err != nil {
			log.Printf("Failed to retrieve latest data: %v", err)
		} else {
			log.Printf("Latest data: %s", latestData)
		}
		log.Println("\nReceived shutdown signal, exiting...")
		os.Exit(0)
	}()

	// Initialize the application
	if err := initApp(); err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
		os.Exit(1)
	}

	// Example: Send telemetry data
	speed := []int{60,62,58,65,68}
	temperature := []float64{25.5, 26.0, 24.8, 25.2, 25.9}
	fuel := []int{75,74,73,72,71}
	// For only terminates on system kill signal
	for {
		telemetryData := fmt.Sprintf(`{"temperature": %f, "speed": %d, "fuel": %d}`,
			temperature[rand.Intn(len(temperature))],
			speed[rand.Intn(len(speed))],
			fuel[rand.Intn(len(fuel))])
		if err := createContentInstance(telemetryData); err != nil {
			log.Printf("Failed to send telemetry: %v", err)
		}
		time.Sleep(10 * time.Second)
		// On system kill signal, the program will exit gracefully
	}
}