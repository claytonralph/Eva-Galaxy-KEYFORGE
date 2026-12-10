# EVA-GALAXY KEYFORGE | Go SDK

**Dr. Ralph Clayton | VTM Labs**

A native Go SDK for cryptographic key generation, CPU-assisted randomness, entropy diagnostics and mathematical extraction.

## Features

- Standard generation using the operating system random generator.
- CPU Hybrid generation with RDSEED and RDRAND capability detection.
- 256, 512 and 1024-bit binary output.
- SENTINEL diagnostics, Toeplitz extraction and AXIOM resource calculations.
- Exclusive file publication with overwrite prevention.

## Installation

Go 1.26.11 or newer. Standard library only.

```sh
go get github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge@v1.0.0-experimental
```

## API

| Function | Purpose |
|---|---|
| `GenerateOS` | Generate random bytes |
| `GenerateFile` | Standard file generation |
| `GenerateSupplementalFile` | CPU Hybrid file generation |
| `CPUCapabilities` | Discover RDSEED and RDRAND support |
| `Diagnose` | Source health diagnostics |
| `CalculateExact` | AXIOM model evaluation |

Version 1.0 Experimental. See [security scope and usage](SECURITY.md) and the [main project](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE).

Apache License 2.0. [VTM Labs](https://vtmlabs.top/).
