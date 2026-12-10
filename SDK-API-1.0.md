# KEYFORGE 1.0 SDK

Python: `Keyforge.check()`, `cpu_capabilities()`, `generate_disposable(bits, destination, acknowledge=True)`, `generate_supplemental(bits, destination, source, acknowledge=True)`, `simulate(fault)`, `monitor(rounds, fault)`, `extract_concatenated_public(bits)`, `assess_resources_example()`, `quantum_diagnostics()`.

Go: `CPUCapabilities()`, `GenerateFile(ctx, "os", bits, path)`, `GenerateSupplementalFile(ctx, source, bits, path)`, and the existing laboratory extraction/diagnostics and AXIOM functions. `HardwareSource()` reports an empty string in 1.0 because USB/serial hardware is not released. `source` accepts only `cpu-rdseed` or `cpu-rdrand`. All new-file and filesystem security checks remain in force. See source for typed signatures and errors.

Read the [SDK quick start](SDK-START-HERE.md) and [security scope](SECURITY.md). CPU generation uses a fresh OS mask and claims no additional independent entropy. The original physically qualified hybrid mode remains disabled. Native Windows acceptance of the current candidate is pending.
