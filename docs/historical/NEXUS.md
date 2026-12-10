> HISTORICAL BASELINE: For current API, limitations and release status, see AXIOM-V2.md and the root ENGINEERING-REPORT.md. The one-epsilon calculator is disabled in v0.11.

# NEXUS v0.5 Experimental
VTM Labs | Research director Dr. Ralph Clayton

The desktop application is a working Python/Tk frontend invoking the bundled Go CLI with an argument array, without a shell. It is not a mock-up. No network service, automatic updates, telemetry, key preview or secret clipboard operation is implemented. No real secrets. All application output is allowlisted metadata; public extractor vectors are intentionally discarded by the wrapper.

## Start
Windows x86-64: install Python 3 with Tcl/Tk and the Python launcher, then double-click launch-nexus.cmd. Linux x86-64: install Python 3 and Tk (distribution-specific packages); from private extracted root run `sh launch-nexus.sh`. Test environment Python 3.13.5, Tk 8.6. Windows Python runtime and GUI are not bundled, cross-compiled Go CLI only; native Windows launch not verified. No installer is included. Linux needs a display server. Xvfb is only needed for headless tests.

OS generation requires disposable acknowledgement every attempted generation, a new absolute .bin path, private directory, supported filesystem, no overwrite. Output is written by Go only. If failure or timeout occurs, the file may already be completely published; inspect before retrying. Never use valuable material. Windows still inherits ACLs and named staging restrictions. The application cannot attest to installation integrity; verify the manifest from an independently trusted source before running and use a trusted local installation and Python runtime. A version match is not authentication.

SENTINEL and joint extraction operate on bundled public fixtures only; monitor is eight batches in GUI, SDK accepts 1–64. Fault commands return a generic rejection/failure, not a diagnosis of a physical source. AXIOM displays seven conditional log2 upper bounds of the bundled hypothetical model, not entropy ratings. Hybrid is disabled; no Python API enables it. The CLI remains the authoritative engine. No arbitrary adapters or real physical source integration.

## Python SDK example
```python
from nexus import Keyforge
from pathlib import Path
k = Keyforge()
print(k.check())
print(k.extract_public(512))  # length only, zero entropy credit
print(k.assess_example())
# In a private local directory, disposable only:
# k.generate_disposable(256, Path('/absolute/private/test.bin'), acknowledge=True)
```

The subprocess wrapper is synchronous, with a 15-second timeout per invocation and a native engine deadline of ten seconds. GUI dispatches work on one background thread at a time; it disables action buttons and refuses normal window close while busy. It does not expose a cancellation control. Forced process termination, hostile binary replacement, hard pipe-output memory limits, GUI accessibility, platform DPI and Windows ACLs are not qualified. The 256 KiB output check occurs after capture and is not a streaming memory limit. Error output is suppressed, so fault rejections cannot be distinguished from unexpected engine failures in the UI. No claim of forensic erasure or secret memory protection. Python wrapper does not replace SDK/CLI security boundaries.

## Reproduction
Run `bash scripts/build.sh` then `sh scripts/qualify-nexus.sh` locally. Native GUI tests use actual widgets and actual CLI; chooser and warning dialogs are mocked for deterministic testing, not manually qualified. Evidence desktop PNG captured from actual Linux Xvfb session. Screenshot capture used Pillow in the lab only; not a runtime dependency. No third-party Python packages required at runtime. Previous gates remain open.
