package main

import (
	"avitotech-task-autumn2025/internal/app"
	"log"
)

func main() {
	service, err := app.New()
	if err != nil {
		log.Fatal("failed to init application: %w", err)
	}

	if err := service.Run(); err != nil {
		log.Fatal("failed to run application: %w", err)
	}
}
