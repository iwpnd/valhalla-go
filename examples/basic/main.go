package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	valhalla "github.com/iwpnd/valhalla-go"
)

func main() {
	// Load configuration from valhalla.json
	configBytes, err := os.ReadFile("tmp/valhalla.json")
	if err != nil {
		fmt.Printf("Failed to read config file: %v\n", err)
		return
	}

	// Parse the JSON config
	var config map[string]any
	if err := json.Unmarshal(configBytes, &config); err != nil {
		fmt.Printf("Failed to parse config JSON: %v\n", err)
		return
	}

	// Update paths to point to the correct locations
	if mjolnir, ok := config["mjolnir"].(map[string]any); ok {
		mjolnir["tile_dir"] = "./valhalla_tiles"
		mjolnir["tile_extract"] = "./tmp/valhalla_tiles.tar"
	}

	// Create actor
	actor, err := valhalla.NewActor(config)
	if err != nil {
		log.Fatalf("Failed to create actor: %v", err)
	}
	defer actor.Close()

	fmt.Println("Valhalla actor created successfully!")

	// Example 1: Route calculation using structured types
	fmt.Println("\n=== Route Example (Structured) ===")
	routeRequest := map[string]any{
		"locations": []map[string]float64{
			{"lat": 49.2401, "lon": 6.9969}, // Saarbrücken city center
			{"lat": 49.4667, "lon": 7.1667}, // St. Wendel

		},
		"costing": "auto",
		"units":   "kilometers",
	}

	response, err := actor.Route(routeRequest)
	if err != nil {
		log.Printf("Route failed: %v", err)
	} else {
		fmt.Printf("Route calculated successfully\n")
		if trip, ok := response["trip"]; ok {
			fmt.Printf("Response keys: %v\n", getKeys(response))
			if tripMap, ok := trip.(map[string]any); ok {
				if summary, ok := tripMap["summary"]; ok {
					fmt.Printf("Summary: %+v\n", summary)
				}
			}
		}
	}

	// Example 2: Route calculation using JSON string
	fmt.Println("\n=== Route Example (JSON) ===")
	jsonRequest := `{
		"locations": [
    		{"lat": 49.2401, "lon": 6.9969}, 
			{"lat": 49.4667, "lon": 7.1667} 
		],
		"costing": "auto",
		"units": "kilometers"
	}`

	response, err = actor.Route(jsonRequest)
	if err != nil {
		log.Printf("Route failed: %v", err)
	} else {
		fmt.Printf("Route calculated successfully\n")
		if trip, ok := response["trip"]; ok {
			fmt.Printf("Response keys: %v\n", getKeys(response))
			if tripMap, ok := trip.(map[string]any); ok {
				if summary, ok := tripMap["summary"]; ok {
					fmt.Printf("Summary: %+v\n", summary)
				}
			}
		}
	}

	// Example 3: Matrix calculation
	fmt.Println("\n=== Matrix Example ===")
	matrixRequest := map[string]any{
		"sources": []map[string]float64{
			{"lat": 49.2401, "lon": 6.9969}, // Saarbrücken city center
			{"lat": 49.4667, "lon": 7.1667}, // St. Wendel
		},
		"targets": []map[string]float64{
			{"lat": 49.2401, "lon": 6.9969}, // Saarbrücken city center
			{"lat": 49.4667, "lon": 7.1667}, // St. Wendel

		},
		"costing": "auto",
		"units":   "kilometers",
	}

	response, err = actor.Matrix(matrixRequest)
	if err != nil {
		log.Printf("Matrix failed: %v", err)
	} else {
		fmt.Printf("Matrix calculated successfully\n")
		fmt.Printf("Response keys: %v\n", getKeys(response))
	}

	// Example 4: Status check
	fmt.Println("\n=== Status Example ===")
	statusRequest := map[string]any{
		"verbose": true,
	}

	response, err = actor.Status(statusRequest)
	if err != nil {
		log.Printf("Status failed: %v", err)
	} else {
		fmt.Printf("Status check successful\n")
		fmt.Printf("Available actions: %v\n", response["available_actions"])
	}
}

// Helper function to get map keys
func getKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
