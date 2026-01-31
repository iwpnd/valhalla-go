# valhalla-go

> [!NOTE]
> experimental, just don't use it. :)
> still trying to figure out how to build this correctly.

Go bindings for the [Valhalla](https://valhalla.mapzen.com/) routing engine.

Valhalla is an open source routing engine and accompanying libraries for use with OpenStreetMap data. This Go package provides a native interface to Valhalla's routing, matrix, isochrone, and other geospatial services.

## Features

- **Route calculation**: Find optimal paths between locations
- **Matrix computation**: Calculate time/distance matrices between multiple points
- **Isochrone generation**: Create service area polygons
- **Location search**: Find nearest roads to coordinates
- **Elevation sampling**: Get elevation data for locations
- **Status monitoring**: Check service health

## Prerequisites

- **Go 1.25+**: Required for building the bindings
- **Valhalla C++ library**: Must be installed with development headers
- **Boost C++ libraries**: Development headers required (boost-devel/libboost-dev)
- **CGo**: Enabled in your Go installation (default)
- **pkg-config**: For automatic library detection

## Installation

### Step 1: Install Valhalla

#### Ubuntu/Debian
```bash
sudo apt-get install libvalhalla-dev valhalla-bin libboost-dev
```

#### CentOS/RHEL/Fedora
```bash
sudo yum install valhalla-devel boost-devel
# or on newer systems:
sudo dnf install valhalla-devel boost-devel
```

#### macOS (Homebrew)
```bash
brew install valhalla boost
```

#### From Source
```bash
git clone https://github.com/valhalla/valhalla.git
cd valhalla
cmake -B build -DCMAKE_BUILD_TYPE=Release -DENABLE_SERVICES=OFF
cmake --build build
sudo cmake --install build
```

### Step 2: Install Go Module

```bash
go get github.com/iwpnd/valhalla-go
```

### Step 3: Verify Installation

Check that pkg-config can find Valhalla:

```bash
pkg-config --cflags --libs valhalla
```

If this fails, you may need to set `PKG_CONFIG_PATH`:

```bash
export PKG_CONFIG_PATH="/usr/local/lib/pkgconfig:$PKG_CONFIG_PATH"
```

## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "log"

    valhalla "github.com/iwpnd/valhalla-go"
)

func main() {
    // create a configuration
    config := valhalla.Config{
        "mjolnir": map[string]interface{}{
            "tile_dir": "/path/to/valhalla_tiles",
        },
        "loki": map[string]interface{}{
            "actions": []string{"route", "locate"},
        },
    }

    // Create actor
    actor, err := valhalla.NewActor(config)
    if err != nil {
        log.Fatal(err)
    }
    defer actor.Close()

    // calculate a route
    request := valhalla.RouteRequest{
        Locations: []valhalla.Location{
            {Lat: 42.358431, Lon: -71.063611}, // Boston
            {Lat: 42.354558, Lon: -71.060225}, // Boston
        },
        Costing: "auto",
        Units:   "kilometers",
    }

    response, err := actor.Route(request)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Route response: %+v\n", response)
}
```

### Request Types

The bindings support both structured Go types and raw JSON strings:

```go
// Option 1: Use structured types
routeReq := valhalla.RouteRequest{
    Locations: []valhalla.Location{
        {Lat: 40.7128, Lon: -74.0060}, // NYC
        {Lat: 40.7589, Lon: -73.9851}, // NYC
    },
    Costing: "auto",
}
response, _ := actor.Route(routeReq)

// Option 2: Use raw JSON string
jsonReq := `{
    "locations": [
        {"lat": 40.7128, "lon": -74.0060},
        {"lat": 40.7589, "lon": -73.9851}
    ],
    "costing": "auto"
}`
response, _ = actor.Route(jsonReq)

// Option 3: Use map[string]interface{}
mapReq := map[string]interface{}{
    "locations": []map[string]float64{
        {"lat": 40.7128, "lon": -74.0060},
        {"lat": 40.7589, "lon": -73.9851},
    },
    "costing": "auto",
}
response, _ = actor.Route(mapReq)
```

### Available Methods

All methods return `(map[string]interface{}, error)`:

- `Route(request)` - Calculate route between locations
- `Matrix(request)` - Compute time/distance matrix
- `Isochrone(request)` - Generate service area contours
- `Locate(request)` - Find nearest road edges
- `Height(request)` - Sample elevation data
- `Status(request)` - Get service status

### Configuration

Configuration uses the same format as other Valhalla bindings:

```go
config := valhalla.Config{
    "mjolnir": map[string]interface{}{
        "tile_dir":     "/path/to/tiles",
        "concurrency":  4,
    },
    "loki": map[string]interface{}{
        "actions": []string{"route", "locate", "matrix", "isochrone"},
        "service_defaults": map[string]interface{}{
            "radius": 0,
            "search_cutoff": 35000,
        },
    },
    "thor": map[string]interface{}{
        "service_defaults": map[string]interface{}{
            "max_distance": 5000000,
            "max_locations": 20,
        },
    },
}
```

### Error Handling

```go
actor, err := valhalla.NewActor(config)
if err != nil {
    log.Fatalf("Failed to create actor: %v", err)
}

response, err := actor.Route(request)
if err != nil {
    log.Printf("Route failed: %v", err)
    return
}

// Check for application-level errors in response
if errMsg, exists := response["error"]; exists {
    log.Printf("Valhalla error: %v", errMsg)
}
```

## Examples

See the `examples/` directory for complete working examples.

## Building from Source

If you need to build with custom Valhalla installations:

```bash
export CGO_CPPFLAGS="-I/usr/local/include"
export CGO_LDFLAGS="-L/usr/local/lib -lvalhalla"
go build
```

## Performance Notes

- **Thread Safety**: Each `Actor` instance is thread-safe
- **Reuse Actors**: Create one actor per configuration and reuse it
- **Memory**: Actors cache tile data in memory for performance
- **CGo Overhead**: Minimal overhead for typical request sizes

## Troubleshooting

### Build Issues

1. **pkg-config not found**: Install pkg-config and ensure Valhalla is installed with development headers
2. **CGo not enabled**: `export CGO_ENABLED=1`
3. **Missing Valhalla**: Install Valhalla development packages or build from source

### Runtime Issues

1. **Tile data**: Most methods require tile data to be available at configured paths
2. **Configuration errors**: Validate JSON configuration format
3. **Memory usage**: Monitor memory with large tile datasets

### Common Error Messages

- `"failed to create Valhalla actor"`: Configuration or dependency issue
- `"actor is closed"`: Attempting to use actor after Close()
- `"failed to marshal request"`: Invalid request structure

### Docker 

```bash
# Interactive development shell (currently broken)
docker-compose run --rm valhalla-go-dev
```

## Contributing

## License

MIT License - same as main Valhalla project
