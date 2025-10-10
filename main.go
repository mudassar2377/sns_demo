package main

import (
	// "encoding/json"
	mec "estimed_demo/MEC"
	model "estimed_demo/Model"
	onem2m "estimed_demo/oneM2M"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	// MN-CSE platform details
	platformURL   = "https://192.168.40.57"
	platformPort  = "/sbxt8mvfg1/mep1/meep-acme-mn-cse"
	cse_id        = "cse-mn"     // CSE Structured ID
	cse_name      = "mep-cse-mn" // CSE Name (for some API calls)
	AE_ID         = "CSmartCar"  // Application Entity ID
	App_Name      = "SmartCar"   // Application Resource Name
	App_Id        = "N-Smart_Car_Application"
	appVersion    = "1.0.0"
	containerName = "SmartCarContainer"

	// MEC platform details
	sandbox_name = "sbxt8mvfg1"
)

// initApp initializes the application and connects to the oneM2M platform
func initApp() error {
	log.Printf("Initializing %s (version %s)", App_Id, appVersion)
	log.Println("Obtaining MEC App Instance ID...")

	// Get MEC App Instance ID
	req_body := model.NewAppInstance(App_Name, "mep1")
	resp, err := mec.CreateMECApp(platformURL, "443", sandbox_name, req_body)
	if err != nil {
		return fmt.Errorf("failed to create MEC app instance: %v", err)
	}
	log.Printf("MEC App Instance Response: %v", resp)
	log.Println("✓ MEC App Instance created successfully")
	app_instance_id, ok := resp["id"].(string)
	if !ok {
		return fmt.Errorf("failed to extract app_instance_id from response")
	}
	log.Printf("MEC App Instance ID: %s", app_instance_id)
	
	// Wait briefly to ensure MEC app instance is created
	time.Sleep(2 * time.Second)
	
	// Confirm MEC App is READY
	_, err = mec.ConfirmMECAppReady(platformURL, "443", sandbox_name, "mep1", app_instance_id)
	if err != nil {
		return fmt.Errorf("failed to confirm MEC app ready: %v", err)
	}
	log.Println("✓ MEC App is in READY state")
	
	// Initialize oneM2M Application Entity (AE)
	log.Printf("Connecting to MN-CSE: %s:%s", platformURL, platformPort)
	// Create AE
	if err := onem2m.CreateAE(platformURL, platformPort, cse_name, App_Name, App_Id, AE_ID); err != nil {
		return err
	}
	// Wait briefly to ensure AE is registered
	time.Sleep(2 * time.Second)

	// Create Container
	if err := onem2m.CreateContainer(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName); err != nil {
		return err
	}

	// Verify container
	if err := onem2m.RetrieveContainer(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName); err != nil {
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
		latestData, err := onem2m.RetrieveLatestData(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName)
		if err != nil {
			log.Printf("Failed to retrieve latest data: %v", err)
		} else {
			log.Printf("Latest data: %s", latestData)
		}
		if err := onem2m.DeregisterAE(platformURL, platformPort, cse_name, App_Name, AE_ID); err != nil {
			log.Printf("Failed to deregister AE: %v", err)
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
	speed := []int{60, 62, 58, 65, 68}
	temperature := []float64{25.5, 26.0, 24.8, 25.2, 25.9}
	fuel := []int{75, 74, 73, 72, 71}
	// For only terminates on system kill signal
	for {
		telemetryData := fmt.Sprintf(`{"temperature": %f, "speed": %d, "fuel": %d}`,
			temperature[rand.Intn(len(temperature))],
			speed[rand.Intn(len(speed))],
			fuel[rand.Intn(len(fuel))])
		if err := onem2m.CreateContentInstance(platformURL, platformPort, cse_name, App_Name, AE_ID, containerName, telemetryData); err != nil {
			log.Printf("Failed to send telemetry: %v", err)
		}
		time.Sleep(10 * time.Second)
		// On system kill signal, the program will exit gracefully
	}
}
