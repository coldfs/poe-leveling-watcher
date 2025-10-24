package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"poe-leveling-watcher/internal/client"
	"poe-leveling-watcher/internal/config"
	"poe-leveling-watcher/internal/logger"
	"poe-leveling-watcher/internal/monitor"
	"poe-leveling-watcher/internal/setup"
)

func main() {
	fmt.Println("PoE Leveling Watcher v1.0.0")
	fmt.Println("Starting application...")

	// Initialize logger
	log, err := logger.NewLogger()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Close()

	log.Info("Application starting...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Run setup wizard if needed
	if setup.IsSetupRequired(cfg) {
		fmt.Println("\nПервичная настройка требуется...")
		wizard := setup.NewWizard(cfg)
		if err := wizard.Run(); err != nil {
			log.Fatalf("Setup failed: %v", err)
		}
		fmt.Println()
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	log.Info("Configuration loaded and validated successfully")

	// Initialize HTTP client
	httpClient := client.NewClient(cfg.Server.URL, cfg.Server.UUID)
	defer httpClient.Close()

	// Initialize log monitor
	logPath := cfg.GetClientLogPath()
	logMonitor, err := monitor.NewMonitor(logPath)
	if err != nil {
		log.Fatalf("Failed to create log monitor: %v", err)
	}
	defer logMonitor.Stop()

	// Start monitoring
	if err := logMonitor.Start(); err != nil {
		log.Fatalf("Failed to start log monitoring: %v", err)
	}

	log.Infof("Monitoring PoE client log: %s", logPath)
	log.Infof("Sending data to: %s", cfg.Server.URL)
	fmt.Println("Application started. Press Ctrl+C to stop.")

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Location events handler
	go func() {
		for event := range logMonitor.LocationEvents() {
			log.Infof("Player entered: %s", event.Location)
			
			if err := httpClient.SendLocation(event.Location, event.Timestamp); err != nil {
				log.Errorf("Failed to send location data: %v", err)
			} else {
				fmt.Printf("[SUCCESS] Location '%s' sent\n", event.Location)
			}
		}
	}()

	// Level events handler
	go func() {
		for event := range logMonitor.LevelEvents() {
			log.Infof("Player reached level: %d", event.Level)
			
			if err := httpClient.SendLevel(event.Level); err != nil {
				log.Errorf("Failed to send level data: %v", err)
			} else {
				fmt.Printf("[SUCCESS] Level %d sent\n", event.Level)
			}
		}
	}()

	// Wait for shutdown signal
	<-sigChan
	fmt.Println("\nShutdown signal received. Stopping application...")
	
	log.Info("Application stopped.")
}