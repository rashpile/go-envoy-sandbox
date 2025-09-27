# go-envoy-sandbox

A sandbox environment for developing and testing Go-based HTTP filters for Envoy Proxy. This project provides a foundation for building custom Envoy filters using Go and the Envoy Go extension API.

## Overview

This sandbox demonstrates how to create custom HTTP filters for Envoy using Go, compile them as shared objects, and integrate them into Envoy's filter chain. It's designed for experimentation and learning about Envoy's extensibility through Go plugins.

## Features

- Go-based HTTP filter implementation
- Docker-based development environment
- Example Envoy configuration
- Build scripts for creating shared object files
- Pre-configured test environment

## Prerequisites

- Docker and Docker Compose
- Go 1.20+ (for local development)
- Make

## Project Structure

```
go-envoy-sandbox/
├── filter/          # Go filter implementation
├── plugin/          # Plugin configuration
├── example/         # Example Envoy configuration
├── scripts/         # Build and utility scripts
├── dist/            # Compiled shared objects (generated)
└── Dockerfile       # Container configuration
```

## Quick Start

### Building the Filter

Build the Go filter as a shared object:

```bash
make build
```

This creates the filter shared object file in the `dist` directory.

### Running the Sandbox

Start the Envoy proxy with the custom filter:

```bash
make start
```

### Testing the Filter

Send a test request through Envoy:

```bash
curl http://localhost:10000/
```

### Stopping the Environment

```bash
make stop
```

## Development

### Filter Implementation

The main filter logic is located in `filter/`. Modify the filter implementation to add custom HTTP processing logic.

### Configuration

Envoy configuration can be modified in `example/envoy.yaml` to adjust routing, listeners, and filter chain configuration.

### Building for Production

For production builds with optimizations:

```bash
make build-prod
```

## Debugging

View Envoy logs:

```bash
docker logs envoy-sandbox
```

Enable debug logging by modifying the Envoy configuration:

```yaml
static_resources:
  listeners:
    - name: listener_0
      # ... configuration with debug logging
```

## Contributing

Feel free to submit issues and pull requests for improvements or additional examples.

## License

See LICENSE file for details.

## Resources

- [Envoy Documentation](https://www.envoyproxy.io/docs)
- [Envoy Go Extensions](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/golang_filter)
- [Go Plugins Documentation](https://pkg.go.dev/plugin)