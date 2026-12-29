# hashtree-bindings

Go bindings for the high-performance [hashtree](https://github.com/OffchainLabs/hashtree) SHA-256 library with CPU-optimized implementations.

## Overview

This repository provides Go bindings for the hashtree library, which implements highly optimized SHA-256 hashing with support for:
- **x86-64**: AVX2, AVX512, SHA-NI (Intel SHA Extensions)
- **ARM64**: NEON, ARM SHA2 crypto extensions
- **RISC-V 64**: Zbb (bit-manipulation), Zknh (scalar SHA-2 crypto) extensions
- **Fallback**: Pure Go implementation for unsupported architectures

The library automatically selects the best available implementation at runtime based on CPU capabilities.

















## Hashtree Version

Built from [hashtree](https://github.com/OffchainLabs/hashtree) library:
- **Commit:** [`955675d`](https://github.com/OffchainLabs/hashtree/commit/955675d9b6d1c43312969eb9ffbebb8e48acedb5)
- **Version:** `untagged`


## Installation

```bash
go get github.com/pk910/hashtree-bindings
```

## Usage

```go
package main

import (
    "fmt"
    hashtree "github.com/pk910/hashtree-bindings"
)

func main() {
    // Single hash
    data := []byte("hello world")
    hash := hashtree.Hash(data)
    fmt.Printf("SHA256: %x\n", hash)
    
    // Parallel hashing (optimized for multiple inputs)
    inputs := [][]byte{
        []byte("input1"),
        []byte("input2"),
        []byte("input3"),
        []byte("input4"),
    }
    hashes := hashtree.HashParallel(inputs)
    for i, hash := range hashes {
        fmt.Printf("Hash[%d]: %x\n", i, hash)
    }
}
```

## Performance

The hashtree library provides significant performance improvements over standard implementations:
- Up to 8x faster than pure Go crypto/sha256 on AVX512 CPUs
- Up to 4x faster on CPUs with SHA-NI support
- Optimized parallel hashing for batch operations

## Supported Platforms

| Platform | Architecture | Optimizations |
|----------|-------------|---------------|
| Linux | amd64 | AVX2, AVX512, SHA-NI |
| Linux | arm64 | NEON, SHA2 |
| Linux | riscv64 | Zbb, Zknh (scalar SHA-2 crypto) |
| macOS | arm64 (Apple Silicon) | SHA2 |
| Windows | amd64 | AVX2, AVX512, SHA-NI |
| Others | any | Pure Go fallback |

## Build Process

This repository uses GitHub Actions to automatically build and update static libraries from the hashtree submodule. The workflow:
1. Runs daily to check for upstream changes
2. Builds platform-specific static libraries
3. Automatically commits updates when libraries change

### Manual Build

To build the libraries manually:

```bash
# Clone with submodules
git clone --recursive https://github.com/pk910/hashtree-bindings
cd hashtree-bindings

# Build hashtree C library
cd hashtree
make libhashtree

# Build Go bindings
cd ..
go build
```

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

The hashtree library implementation is based on work by:
- Original implementation: [Offchain Labs](https://github.com/OffchainLabs/hashtree)
- Go bindings and modifications: [pk910](https://github.com/pk910/hashtree-bindings)

## Acknowledgments

- Original hashtree implementation by [Offchain Labs](https://github.com/OffchainLabs/hashtree)
