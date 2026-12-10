# EVA-GALAXY KEYFORGE 1.0

<img src="keyforge-icon.png" alt="KEYFORGE application icon" width="96" align="right">

**VTM Labs | Experimental prototype**

[![Licence: Apache 2.0](https://img.shields.io/badge/Licence-Apache%202.0-blue.svg)](LICENSE) [![Version: 1.0](https://img.shields.io/badge/Version-1.0%20Experimental-blue.svg)](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases) [![VTM Labs](https://img.shields.io/badge/VTM-Labs-172b48.svg)](https://vtmlabs.top/)

[![Go Reference](https://pkg.go.dev/badge/github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge.svg)](https://pkg.go.dev/github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge) [![PyPI](https://img.shields.io/pypi/v/eva-genesis-keyforge?label=PyPI)](https://pypi.org/project/eva-genesis-keyforge/1.0.0rc2/)

[Downloads](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/tag/v1.0.0-experimental) · [Go SDK](https://pkg.go.dev/github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge) · [Python SDK](https://pypi.org/project/eva-genesis-keyforge/1.0.0rc2/) · [White paper](docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf) · [User guide](USER-GUIDE.md) · [SDK](SDK-START-HERE.md) · [Security](SECURITY.md) · [EVA-GALAXY](https://github.com/claytonralph/Eva-Galaxy) · [Support VTM Labs](#support-vtm-labs)

KEYFORGE creates local binary files using Standard (OS CSPRNG) or CPU Hybrid (OS plus RDSEED or RDRAND). The desktop includes source diagnostics, batch monitoring, joint extraction and AXIOM resource calculations using built-in public samples.

## Scientific white paper

[![White paper](https://img.shields.io/badge/White%20paper-PDF-167d92.svg)](docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf)

**[EVA-GALAXY KEYFORGE 1.0: Architecture and Scientific Foundations](docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf)**

Dr. Ralph Clayton, VTM Labs | 10 December 2026 | Version 1.0

The 11-page technical white paper presents the KEYFORGE architecture, operating-system and CPU-assisted randomness, Toeplitz extraction, SENTINEL diagnostics, AXIOM mathematical models, software implementation and engineering evidence. It includes six technical figures and eleven references.

[Read the white paper (PDF)](docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf) · [Download PDF](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/raw/main/docs/EVA-GALAXY-KEYFORGE-1.0-White-Paper%20FINAL.pdf)

## Desktop application

![KEYFORGE 1.0 Generate screen with Standard and CPU Hybrid modes](screenshots/generate.png)

*Actual KEYFORGE 1.0 Linux desktop application. Processor availability depends on the host.*

| Diagnostics & extraction | AXIOM resource calculations |
| --- | --- |
| [![Diagnostics screen](screenshots/diagnostics.png)](screenshots/diagnostics.png) | [![AXIOM screen](screenshots/axiom.png)](screenshots/axiom.png) |

All three screenshots are genuine captures of the modernised application, using public sample data. No generated keys or private information are displayed.

## Start
- Windows x64: extract the whole Windows archive into a private local NTFS directory. Open `INSTALL-KEYFORGE.exe` for the setup dialog, or `keyforge-nexus/keyforge-nexus.exe` for the portable application. The new installer and desktop application have been manually exercised on a physical Windows PC; formal integrated qualification remains outstanding.
- Linux x64: extract the whole archive and run `./keyforge-nexus/keyforge-nexus` from your graphical desktop. Debian 13 / glibc 2.41 is the tested runtime. Do not run as root.
- Select Standard or CPU Hybrid, choose 256, 512 or 1024 bits, confirm experimental use and save a new `.bin` file. CPU Hybrid is enabled only when supported by your processor. An existing file will never be overwritten.

External USB/serial RNG acquisition is deferred to 1.2 and rejected by the 1.0 engine and SDKs. The processor instructions do not establish independent entropy from the OS CSPRNG. File size is not a security-strength claim. See [security scope](SECURITY.md).

## Developer resources
[User guide](USER-GUIDE.md) | [SDK](SDK-START-HERE.md) | [Build](docs/BUILD.md) | [Qualification](docs/QUALIFICATION.md)

The KEYFORGE SDKs are available through the official Go and Python package registries.

| Distribution | Published version | Link |
| --- | --- | --- |
| Desktop and CLI | 1.0 Experimental | [GitHub releases](https://github.com/claytonralph/Eva-Galaxy-KEYFORGE/releases/tag/v1.0.0-experimental) |
| Go SDK | `v1.0.0-experimental` | [Go package documentation](https://pkg.go.dev/github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge) |
| Python SDK | `1.0.0rc2` | [PyPI package](https://pypi.org/project/eva-genesis-keyforge/1.0.0rc2/) |

### Go SDK

Go 1.26.11 or newer. Run in your Go module:

```sh
go get github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge@v1.0.0-experimental
```

### Python SDK

CPython 3.13; Windows x64 and Linux x64 (glibc 2.41 or newer).

```sh
python -m pip install --pre eva-genesis-keyforge==1.0.0rc2
```

The root engine handshake remains `0.12.0-experimental`.

Apache 2.0 first-party licensing was approved by the owner. Third-party terms remain applicable. This CPU Hybrid integration candidate is not the earlier reviewed OS-only release; its exact new binaries still require native qualification and independent confirmation. No production keys or real secrets.

## EVA-GALAXY research ecosystem

KEYFORGE is part of the VTM Labs EVA-GALAXY research ecosystem. It focuses on local key-file generation and extraction tooling, distinct from the Flying Key (FK-1) secure-channel architecture.

- [EVA-GALAXY: Flying Key (FK-1) official repository](https://github.com/claytonralph/Eva-Galaxy)
- [FK-1 developer SDK](https://github.com/claytonralph/Eva-Galaxy-FK01)
- [FK-1 Python package on PyPI](https://pypi.org/project/eva-fk1/)
- [FK-1 Go library](https://pkg.go.dev/github.com/claytonralph/Eva-Galaxy-FK01/fk1)
- [EVA-GALAXY FK-1 technical white paper](https://zenodo.org/records/24844622)
- [EVA-GALAXY consolidated scientific research](https://zenodo.org/records/24853925)

The linked publications describe FK-1 research, not an independent security assessment or certification of KEYFORGE.

## Support VTM Labs

If you believe in open-source software and equal access to technology for everyone, consider donating to VTM Labs.

Your donation will go directly towards cutting-edge research and the acquisition of laboratory hardware, helping us develop, test and improve open-source technology for the benefit of everyone.

### Cryptocurrency donations

| Cryptocurrency | Donation address |
| --- | --- |
| Zcash (ZEC) | `t1g4FKjmc4jxvVKZVRYesgHjzryFJx7SwPE` |
| Bitcoin (BTC) | `bc1qtwyqjs53ea3hfhnwer49zag5w6wnqezf3rljxp` |
| Litecoin (LTC) | `ltc1qhsjqh3lt6uvg6h7upx959rkml070yk7ul99f9m` |

Please use the corresponding native cryptocurrency network and verify the address before sending. Donations are entirely voluntary.

[Visit VTM Labs](https://vtmlabs.top/)

**EVA-GALAXY KEYFORGE | VTM Labs**
