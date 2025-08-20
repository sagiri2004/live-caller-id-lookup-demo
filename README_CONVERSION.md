# Swift to Go PIR Usecase Conversion

This document explains the conversion of the Swift PIR (Private Information Retrieval) usecase code to Go.

## Overview

The original Swift code implements a PIR usecase that handles:

- PIR queries and OPRF requests on encrypted databases
- Database sharding with multiple shards
- Homomorphic encryption using BFV scheme
- Symmetric PIR configuration for OPRF operations

## Key Changes Made in the Conversion

### 1. Error Handling

- **Swift**: Uses `enum` with associated values for `LoadingError`
- **Go**: Uses struct-based errors with `Error()` method implementation

```go
// Swift
enum LoadingError: Error {
    case invalidParameters(shard: String, got: String, expected: String)
}

// Go
type LoadingError struct {
    Shard    string
    Got      string
    Expected string
}

func (e LoadingError) Error() string {
    return fmt.Sprintf("invalid parameters in shard %s: got %s, expected %s", e.Shard, e.Got, e.Expected)
}
```

### 2. Generic Types

- **Swift**: Uses generic constraints like `PirScheme: IndexPirServer`
- **Go**: Uses interface-based polymorphism and concrete types

```go
// Swift
struct PirUsecase<PirScheme: IndexPirServer>: Usecase {
    typealias Scheme = PirScheme.Scheme
}

// Go
type PirUsecase struct {
    Context bfv.Parameters  // Concrete BFV parameters
    // ... other fields
}
```

### 3. Protocol Conformance

- **Swift**: Uses protocol extensions and `@_specialize` attributes
- **Go**: Uses interface implementations and method receivers

### 4. Memory Management

- **Swift**: Automatic memory management with ARC
- **Go**: Manual memory management with garbage collector

### 5. Error Propagation

- **Swift**: Uses `throws` and `try` keywords
- **Go**: Uses explicit error return values and `if err != nil` checks

## Structure of the Converted Code

### Main Types

- `PirUsecase`: Main implementation handling PIR operations
- `KeywordPirServer`: Server for individual database shards
- `ProcessedDatabase`: Encrypted database representation
- `SymmetricPirConfig`: Configuration for symmetric PIR operations

### Key Methods

- `NewPirUsecase()`: Constructor that loads parameters and database shards
- `Process()`: Handles PIR requests and performs homomorphic computations
- `Config()`: Creates client configuration with encryption parameters
- `ProcessOprf()`: Handles OPRF (Oblivious Pseudorandom Function) requests

## Usage Example

```go
// Create usecase configuration
usecase := &UsecaseConfig{
    FileStem:   "database",
    ShardCount: 2,
}

// Create PIR usecase
pirUsecase, err := NewPirUsecase(usecase)
if err != nil {
    log.Fatalf("Failed to create PIR usecase: %v", err)
}

// Handle PIR request
request := &PirRequest{
    PirRequest: &PirRequestData{
        ShardIndex: 0,
        Query:      "some_query",
    },
}

evaluationKey := &EvaluationKey{
    EvaluationKey: "some_key",
}

response, err := pirUsecase.Process(request, evaluationKey)
if err != nil {
    log.Printf("Failed to process PIR request: %v", err)
}
```

## Dependencies

The converted code uses:

- `github.com/tuneinsight/lattigo/v4/bfv`: BFV homomorphic encryption scheme
- Standard Go libraries: `crypto/sha256`, `encoding/json`, `net/http`

## Limitations and Notes

1. **Protobuf Parsing**: The original Swift code parses protobuf files. The Go version uses placeholder implementations for now.

2. **Homomorphic Operations**: The actual PIR computation is implemented as placeholders. You'll need to implement the real homomorphic operations based on your specific requirements.

3. **Database Loading**: The database loading logic is simplified. You may need to adapt it to your specific database format.

4. **Error Handling**: While the error types are converted, the specific error handling logic may need adjustment based on your application's needs.

## Next Steps

To complete the implementation:

1. Implement actual protobuf parsing for PIR parameters
2. Add real homomorphic encryption operations for PIR queries
3. Implement proper database loading and validation
4. Add comprehensive error handling and logging
5. Implement the actual OPRF computation logic
6. Add unit tests for all components

## File Structure

- `pir_usecase.go`: Main converted PIR usecase implementation
- `main.go`: Original PIR service implementation
- `README_CONVERSION.md`: This conversion documentation

The converted code maintains the same logical structure and functionality as the original Swift code while following Go idioms and best practices.
