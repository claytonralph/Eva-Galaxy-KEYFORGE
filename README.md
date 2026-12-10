# EVA-GALAXY KEYFORGE 1.0

<p align="center">
  <img src="docs/media/keyforge-banner.svg" alt="EVA-GALAXY KEYFORGE 1.0 | Cryptographic randomness, mathematical extraction and entropy engineering" width="100%">
</p>

<p align="center">
  <img src="keyforge-icon.png" alt="KEYFORGE application icon" width="68">
</p>

<p align="center">
  <a href="https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/tag/v1.0.0-experimental"><img src="https://img.shields.io/badge/Release-1.0%20Experimental-167d92?style=flat-square" alt="1.0 Experimental"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/Licence-Apache%202.0-3b5877?style=flat-square" alt="Apache 2.0"></a>
  <a href="https://pkg.go.dev/github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge"><img src="https://pkg.go.dev/badge/github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge.svg" alt="Go reference"></a>
  <a href="https://pypi.org/project/eva-genesis-keyforge/1.0.0rc2/"><img src="https://img.shields.io/pypi/v/eva-genesis-keyforge?label=PyPI&amp;style=flat-square" alt="PyPI version"></a>
  <a href="docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf"><img src="https://img.shields.io/badge/White%20paper-PDF-167d92?style=flat-square" alt="White paper PDF"></a>
</p>

<p align="center">
  <a href="#downloads">Downloads</a> · <a href="#technology">Technology</a> · <a href="#desktop-application">Desktop</a> · <a href="#developer-sdk">SDK</a> · <a href="#scientific-publication">Research</a> · <a href="#support-vtm-labs">Support</a>
</p>

**KEYFORGE is an open-source platform for cryptographic randomness, mathematical extraction and entropy engineering.** It brings operating-system random generation, CPU-assisted generation, statistical diagnostics and computational resource models together in a single local software suite.

Developed by **Dr. Ralph Clayton | [VTM Labs](https://vtmlabs.top/)**.

## Downloads

<p align="center">
  <a href="https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/download/v1.0.0-experimental/KEYFORGE-1.0-CPU-Hybrid-Windows-x64.zip"><img src="https://img.shields.io/badge/Download-Windows%20x64-167d92?style=for-the-badge" alt="Download Windows x64"></a>
  <a href="https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/download/v1.0.0-experimental/KEYFORGE-1.0-CPU-Hybrid-Linux-x64.zip"><img src="https://img.shields.io/badge/Download-Linux%20x64-314e70?style=for-the-badge" alt="Download Linux x64"></a>
</p>

| Package | Availability |
| --- | --- |
| Windows x64 | Desktop application, graphical installer and portable launch |
| Linux x64 | Desktop application; tested on Debian 13 / glibc 2.41 |
| [Command-line tools](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/download/v1.0.0-experimental/KEYFORGE-1.0-CPU-Hybrid-CLI-x64.zip) | Native Windows and Linux engines |
| [Developer kit](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/download/v1.0.0-experimental/KEYFORGE-1.0-CPU-Hybrid-Developer.zip) | Integration resources and documentation |
| [Source archive](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/download/v1.0.0-experimental/KEYFORGE-1.0-CPU-Hybrid-Source.zip) | Public 1.0 release source |
| [SBOM](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/download/v1.0.0-experimental/KEYFORGE-1.0-CPU-Hybrid-SBOM.zip) | Dependency inventories and third-party notices |
| [SHA256 checksums](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/download/v1.0.0-experimental/SHA256SUMS.txt) | Release archive integrity verification |

[Browse all release assets](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/tag/v1.0.0-experimental) · [User guide](USER-GUIDE.md)

## Desktop application

<p align="center">
  <a href="screenshots/generate.png"><img src="screenshots/generate.png" alt="KEYFORGE desktop generation interface" width="100%"></a>
</p>

<p align="center"><em>KEYFORGE 1.0 running on Linux. Standard and CPU Hybrid generation in one workflow.</em></p>

| SENTINEL diagnostics and extraction | AXIOM resource analysis |
| --- | --- |
| [![Diagnostics and extraction](screenshots/diagnostics.png)](screenshots/diagnostics.png) | [![AXIOM analysis](screenshots/axiom.png)](screenshots/axiom.png) |

### Quick start

**Windows:** Extract the complete archive into a private local NTFS directory. Open `INSTALL-KEYFORGE.exe` or launch the portable `keyforge-nexus/keyforge-nexus.exe`.

**Linux:** Extract the complete archive and run `./keyforge-nexus/keyforge-nexus` from a graphical desktop as a regular user.

Select Standard or CPU Hybrid, choose the binary output length, acknowledge the experimental scope and save to a new file. CPU instruction availability depends on the host processor.

## Technology

<p align="center">
  <img src="docs/media/keyforge-architecture.svg" alt="Separate Standard and CPU Hybrid generation paths, protected file publication, and scientific analysis tools" width="100%">
</p>

| Capability | Function |
| --- | --- |
| **Standard** | Operating-system cryptographic random generation |
| **CPU Hybrid** | RDSEED or RDRAND acquisition, sample checks, joint extraction and fresh OS masking |
| **SENTINEL** | Statistical diagnostics, batch monitoring and source fault detection |
| **Toeplitz extraction** | Universal hashing and joint-source extraction tools |
| **AXIOM** | Mathematical modelling and conditional computational resource estimates |
| **Protected output** | Exclusive new-file publication with overwrite prevention |

### Generation modes

| | Standard | CPU Hybrid |
| --- | --- | --- |
| OS CSPRNG | Yes | Yes |
| Processor randomness | Not required | RDSEED or RDRAND |
| Output length | 256 / 512 / 1024 bits | 256 / 512 / 1024 bits |
| CPU capability detection | Not required | Automatic |
| Supplemental sample diagnostics and extraction | Not required | Integrated |

The OS CSPRNG is the randomness foundation in both modes. CPU Hybrid does not establish additional independent entropy credit.

## Developer SDK

Integrate KEYFORGE into Go and Python projects, or use the native command-line engine.

| Distribution | Version | Documentation |
| --- | --- | --- |
| Go SDK | `v1.0.0-experimental` | [Go Packages](https://pkg.go.dev/github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge) |
| Python SDK | `1.0.0rc2` | [PyPI](https://pypi.org/project/eva-genesis-keyforge/1.0.0rc2/) |
| Native CLI | 1.0 Experimental | [Release downloads](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/tag/v1.0.0-experimental) |

### Go

Go 1.26.11 or newer; standard library only.

```sh
go get github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge@v1.0.0-experimental
```

```go
package main

import (
    "fmt"
    "github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge"
)

func main() {
    fmt.Println(keyforge.CPUCapabilities())
}
```

### Python

CPython 3.13; Windows and Linux x64. Linux tested with glibc 2.41.

```sh
python -m pip install --pre eva-genesis-keyforge==1.0.0rc2
```

```python
from eva_genesis_keyforge import Keyforge

keyforge = Keyforge()
print(keyforge.cpu_capabilities())
```

[SDK quick start](SDK-START-HERE.md) · [API reference](SDK-API-1.0.md) · [Build instructions](docs/BUILD.md) · [Go source](sdk/go)

## Scientific publication

**[EVA-GALAXY KEYFORGE 1.0: Architecture and Scientific Foundations](docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf)**

Dr. Ralph Clayton, VTM Labs | 10 December 2026

The technical white paper presents the scientific architecture of KEYFORGE, including cryptographic randomness, min-entropy, Toeplitz universal hashing, statistical diagnostics, conditional AXIOM resource models, software implementation and engineering evidence.

| Publication details | |
| --- | --- |
| Edition | 1.0, final proofread |
| Length | 11 pages |
| Illustrations | 6 technical figures |
| References | 11 scientific and technical sources |

[Read the white paper](docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf) · [Download PDF](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/raw/main/docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf)

**Suggested citation**

Clayton, R. (2026). *EVA-GALAXY KEYFORGE 1.0: Architecture and Scientific Foundations.* VTM Labs. Technical white paper.

## Research and development

| Version | Direction |
| --- | --- |
| **1.0** | Standard and CPU Hybrid generation; desktop applications, CLI, SDKs and scientific tools |
| **1.2** | Planned external hardware RNG integration and continued entropy-source research |

For the experimental usage scope, validation evidence and responsible disclosure, see [SECURITY.md](SECURITY.md) and [qualification documentation](docs/QUALIFICATION.md). Version 1.0 is intended for disposable evaluation material, not production secrets.

## EVA-GALAXY ecosystem

KEYFORGE is part of the VTM Labs EVA-GALAXY research programme. Its local randomness and extraction architecture is distinct from the Flying Key (FK-1) secure-channel technology.

| Resource | Link |
| --- | --- |
| EVA-GALAXY / Flying Key | [Main project](https://github.com/claytonralph/Eva-Galaxy) |
| FK-1 developer SDK | [Source](https://github.com/claytonralph/Eva-Galaxy-FK01) · [Go](https://pkg.go.dev/github.com/claytonralph/Eva-Galaxy-FK01/fk1) · [Python](https://pypi.org/project/eva-fk1/) |
| FK-1 technical white paper | [Zenodo](https://zenodo.org/records/24844622) |
| EVA-GALAXY consolidated research | [Zenodo](https://zenodo.org/records/24853925) |

## Release ecosystem and engineering evidence

<p align="center"><img src="docs/media/keyforge-ecosystem.svg" alt="KEYFORGE ecosystem: desktop applications, CLI, SDKs, scientific white paper and distribution channels" width="100%"></p>

<p align="center"><img src="docs/media/keyforge-validation.svg" alt="Engineering test campaigns: 179 Go engine events, 176 Go SDK events, 21 Python client tests, 29 Linux installed SDK tests, and 9 of 9 earlier Windows CPU cases" width="100%"></p>

*Recorded engineering results are described in the [white paper](docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf) and [qualification documentation](docs/QUALIFICATION.md). The physical Windows CPU campaign used an earlier engine build.*

<p align="center"><img src="docs/media/keyforge-roadmap.svg" alt="KEYFORGE 1.0 Experimental release and planned 1.2 hardware RNG integration" width="100%"></p>

## Licence

Apache License 2.0. See [LICENSE](LICENSE), [NOTICE](NOTICE) and [third-party notices](third-party-notices).

## Support VTM Labs

Support independent scientific research, open-source development and laboratory hardware acquisition.

| Cryptocurrency | Donation address |
| --- | --- |
| Zcash (ZEC) | `t1g4FKjmc4jxvVKZVRYesgHjzryFJx7SwPE` |
| Bitcoin (BTC) | `bc1qtwyqjs53ea3hfhnwer49zag5w6wnqezf3rljxp` |
| Litecoin (LTC) | `ltc1qhsjqh3lt6uvg6h7upx959rkml070yk7ul99f9m` |

Use the corresponding native cryptocurrency network and verify the address before sending. Contributions are voluntary.

<p align="center">
  <a href="https://vtmlabs.top/"><b>VTM Labs</b></a> · <a href="https://github.com/claytonralph/Eva-Galaxy-KEYFORGE">KEYFORGE</a> · <a href="https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/tag/v1.0.0-experimental">Releases</a><br>
  © 2026 Ralph Clayton
</p>
