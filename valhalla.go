package valhalla

/*
// Build flags are set by Makefile targets for each environment
#cgo CXXFLAGS: -std=c++20

#include "wrapper.h"
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"unsafe"
)

// Actor wraps the C++ valhalla::tyr::actor_t class
type Actor struct {
	ptr C.valhalla_actor_t
}

// Config represents Valhalla configuration
type Config map[string]any

// NewActor creates a new Actor from configuration
// config can be a Config map, JSON string, or file path to JSON config
func NewActor(config any) (*Actor, error) {
	var configJSON string

	switch v := config.(type) {
	case string:
		// Assume it's either JSON string or file path
		configJSON = v
	case Config:
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal config: %w", err)
		}
		configJSON = string(jsonBytes)
	case map[string]any:
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal config: %w", err)
		}
		configJSON = string(jsonBytes)
	default:
		return nil, errors.New("config must be JSON string or map[string]any")
	}

	cConfigJSON := C.CString(configJSON)
	defer C.free(unsafe.Pointer(cConfigJSON))

	ptr := C.valhalla_actor_create(cConfigJSON)
	if ptr == nil {
		return nil, errors.New("failed to create Valhalla actor")
	}

	actor := &Actor{ptr: ptr}

	// Set finalizer to ensure cleanup
	runtime.SetFinalizer(actor, (*Actor).Close)

	return actor, nil
}

// Close releases the actor resources
func (a *Actor) Close() error {
	if a.ptr != nil {
		C.valhalla_actor_destroy(a.ptr)
		a.ptr = nil
		runtime.SetFinalizer(a, nil)
	}
	return nil
}

// requestToJSON is a helper to convert request to JSON
func (a *Actor) requestToJSON(request any) (string, error) {
	var requestJSON string
	switch v := request.(type) {
	case string:
		requestJSON = v
	case map[string]any:
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return "", fmt.Errorf("failed to marshal request: %w", err)
		}
		requestJSON = string(jsonBytes)
	default:
		return "", errors.New("request must be JSON string or map[string]any")
	}
	return requestJSON, nil
}

// responseFromJSON converts C string response to Go map
func (a *Actor) responseFromJSON(cResult *C.char) (map[string]any, error) {
	if cResult == nil {
		return nil, errors.New("method call failed")
	}
	defer C.valhalla_free_string(cResult)

	// Convert result back to Go
	resultJSON := C.GoString(cResult)

	var result map[string]any
	if err := json.Unmarshal([]byte(resultJSON), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// Route calculates a route between locations
func (a *Actor) Route(request any) (map[string]any, error) {
	if a.ptr == nil {
		return nil, errors.New("actor is closed")
	}

	requestJSON, err := a.requestToJSON(request)
	if err != nil {
		return nil, err
	}

	cRequestJSON := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequestJSON))

	cResult := C.valhalla_actor_route(a.ptr, cRequestJSON)
	return a.responseFromJSON(cResult)
}

// Matrix calculates a time/distance matrix between locations
func (a *Actor) Matrix(request any) (map[string]any, error) {
	if a.ptr == nil {
		return nil, errors.New("actor is closed")
	}

	requestJSON, err := a.requestToJSON(request)
	if err != nil {
		return nil, err
	}

	cRequestJSON := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequestJSON))

	cResult := C.valhalla_actor_matrix(a.ptr, cRequestJSON)
	return a.responseFromJSON(cResult)
}

// Isochrone generates isochrone contours
func (a *Actor) Isochrone(request any) (map[string]any, error) {
	if a.ptr == nil {
		return nil, errors.New("actor is closed")
	}

	requestJSON, err := a.requestToJSON(request)
	if err != nil {
		return nil, err
	}

	cRequestJSON := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequestJSON))

	cResult := C.valhalla_actor_isochrone(a.ptr, cRequestJSON)
	return a.responseFromJSON(cResult)
}

// Locate finds the nearest edges to input locations
func (a *Actor) Locate(request any) (map[string]any, error) {
	if a.ptr == nil {
		return nil, errors.New("actor is closed")
	}

	requestJSON, err := a.requestToJSON(request)
	if err != nil {
		return nil, err
	}

	cRequestJSON := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequestJSON))

	cResult := C.valhalla_actor_locate(a.ptr, cRequestJSON)
	return a.responseFromJSON(cResult)
}

// Height samples elevation at locations
func (a *Actor) Height(request any) (map[string]any, error) {
	if a.ptr == nil {
		return nil, errors.New("actor is closed")
	}

	requestJSON, err := a.requestToJSON(request)
	if err != nil {
		return nil, err
	}

	cRequestJSON := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequestJSON))

	cResult := C.valhalla_actor_height(a.ptr, cRequestJSON)
	return a.responseFromJSON(cResult)
}

// Status returns the status of the Valhalla service
func (a *Actor) Status(request any) (map[string]any, error) {
	if a.ptr == nil {
		return nil, errors.New("actor is closed")
	}

	requestJSON, err := a.requestToJSON(request)
	if err != nil {
		return nil, err
	}

	cRequestJSON := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(cRequestJSON))

	cResult := C.valhalla_actor_status(a.ptr, cRequestJSON)
	return a.responseFromJSON(cResult)
}

// RouteRequest is a convenience type for route requests
type RouteRequest struct {
	Locations []Location `json:"locations"`
	Costing   string     `json:"costing"`
	Units     string     `json:"units,omitempty"`
}

// Location represents a geographic location
type Location struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// MatrixRequest is a convenience type for matrix requests
type MatrixRequest struct {
	Sources []Location `json:"sources"`
	Targets []Location `json:"targets,omitempty"`
	Costing string     `json:"costing"`
	Units   string     `json:"units,omitempty"`
}

// IsochroneRequest is a convenience type for isochrone requests
type IsochroneRequest struct {
	Locations []Location `json:"locations"`
	Costing   string     `json:"costing"`
	Contours  []Contour  `json:"contours"`
}

// Contour represents an isochrone contour
type Contour struct {
	Time     int    `json:"time,omitempty"`
	Distance int    `json:"distance,omitempty"`
	Color    string `json:"color,omitempty"`
}
