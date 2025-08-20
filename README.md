# Go PIR Service with Lattigo

This is a Go implementation of a Private Information Retrieval (PIR) service using the Lattigo v4 library for homomorphic encryption. The service is designed to work with the encryption database structure from Apple's Swift Homomorphic Encryption project.

## Features

- **Homomorphic Encryption**: Uses Lattigo v4 BFV scheme for secure data retrieval
- **Database Support**: Connects to encrypted databases with configurable parameters
- **HTTP API**: RESTful API for PIR queries and service management
- **Client Library**: Go client for easy integration
- **Database Utilities**: Helper functions for database operations

## Architecture

The service is based on Apple's PIR implementation and includes:

- **PIR Service**: Main service that handles encrypted queries
- **Database Utils**: Utilities for database operations and validation
- **PIR Client**: Client library for making requests to the service
- **Configuration**: JSON-based configuration for database parameters

## Database Structure

The service expects the following database structure in the `encryption_database/` directory:

```
encryption_database/
├── pir_config.json              # Main configuration
├── pir-parameters-0.txtpb       # PIR parameters
├── block_database-0.bin         # Encrypted database
├── evaluation-key-config.txtpb  # Evaluation key configuration
└── ...
```

## Installation

1. Ensure you have Go 1.22+ installed
2. Clone the repository
3. Install dependencies:

```bash
go mod tidy
```

## Usage

### Starting the Service

```bash
go run .
```

The service will start on port 8080 by default.

### API Endpoints

#### Health Check

```bash
GET /health
```

#### Configuration

```bash
GET /config
```

#### PIR Query

```bash
POST /query
Content-Type: application/json

{
  "index": 0
}
```

### Using the Client

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    client := NewPIRClient("http://localhost:8080")

    // Check service health
    health, err := client.GetHealth()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Service health: %+v\n", health)

    // Get service configuration
    config, err := client.GetConfig()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Service config: %+v\n", config)

    // Query database entry at index 0
    data, err := client.Query(0)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Retrieved %d bytes\n", len(data))
}
```

## Configuration

The service reads configuration from `encryption_database/pir_config.json`. Key parameters include:

- `algorithm`: PIR algorithm (e.g., "mulPir")
- `inputDatabase`: Input database file
- `outputDatabase`: Output database pattern with shard placeholders
- `sharding.shardCount`: Number of database shards
- `rlweParameters`: RLWE encryption parameters

## Encryption Parameters

The service uses BFV (Brakerski-Fan-Vercauteren) homomorphic encryption with:

- Polynomial degree: 4096 (2^12)
- Plaintext modulus: 17
- Coefficient moduli: [134176769, 268369921, 268361729]
- Security level: 128-bit quantum security

## Database Operations

The service provides several database utilities:

- **Entry Retrieval**: Get database entries by index
- **Database Statistics**: View database metadata and utilization
- **Integrity Validation**: Verify database structure consistency
- **Keyword Search**: Basic search functionality (simplified, not homomorphic)

## Security Features

- **Homomorphic Encryption**: All queries are processed using encrypted operations
- **Private Retrieval**: Server cannot determine which specific data is being accessed
- **Parameter Validation**: Strict validation of encryption parameters
- **Secure Key Management**: Automatic key generation and management

## Performance Considerations

- **Database Size**: Large databases may impact query performance
- **Entry Size**: Fixed entry sizes optimize storage and retrieval
- **Sharding**: Database sharding improves parallel processing
- **Memory Usage**: Database is loaded into memory for fast access

## Limitations

- **Simplified PIR**: This is a basic PIR implementation for demonstration
- **Memory Constraints**: Entire database is loaded into memory
- **Single Shard**: Currently supports single-shard databases
- **Basic Search**: Keyword search is not homomorphically encrypted

## Development

### Project Structure

```
.
├── main.go              # Main service and HTTP handlers
├── pir_client.go        # PIR client library
├── database_utils.go    # Database utility functions
├── go.mod              # Go module file
├── go.sum              # Go dependencies
└── encryption_database/ # Encrypted database files
```

### Building

```bash
go build -o pir-service .
```

### Testing

```bash
go test ./...
```

## Dependencies

- **Lattigo v4**: Homomorphic encryption library
- **Standard Library**: HTTP, JSON, file I/O

## License

This project is based on Apple's Swift Homomorphic Encryption project and follows similar licensing terms.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## References

- [Lattigo Documentation](https://github.com/tuneinsight/lattigo)
- [Apple Swift Homomorphic Encryption](https://github.com/apple/swift-homomorphic-encryption)
- [PIR Research Papers](https://eprint.iacr.org/2020/152)
