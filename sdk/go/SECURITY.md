# Security and usage scope

Version 1.0 is intended for evaluation using disposable material, not production keys or real secrets. CPU Hybrid uses the OS random generator as its credited randomness source; independent additional physical entropy has not been established for RDSEED or RDRAND. Public research fixtures and AXIOM model outputs are not entropy certification. External hardware integration is deferred to version 1.2.

Use a supported private local filesystem and handle returned byte buffers appropriately. Clear them after use. See the [project security policy](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/blob/main/SECURITY.md) for the full threat model, qualification status and reporting procedure.
