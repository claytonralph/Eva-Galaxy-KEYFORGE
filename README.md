# EVA-GALAXY KEYFORGE 1.0
VTM Labs | Experimental prototype

KEYFORGE creates local binary files using Standard (OS CSPRNG) or CPU Hybrid (OS plus RDSEED or RDRAND). The desktop includes source diagnostics, batch monitoring, joint extraction and AXIOM resource calculations using built-in public samples.

## Start
- Windows x64: extract the whole Windows archive into a private local NTFS directory. Open `INSTALL-KEYFORGE.exe` for the setup dialog, or `keyforge-nexus/keyforge-nexus.exe` for the portable application. The new installer and GUI require native Windows acceptance before release.
- Linux x64: extract the whole archive and run `./keyforge-nexus/keyforge-nexus` from your graphical desktop. Debian 13 / glibc 2.41 is the tested runtime. Do not run as root.
- Select Standard or CPU Hybrid, choose 256, 512 or 1024 bits, confirm experimental use and save a new `.bin` file. CPU Hybrid is enabled only when supported by your processor. An existing file will never be overwritten.

External USB/serial RNG acquisition is deferred to 1.2 and rejected by the 1.0 engine and SDKs. The processor instructions do not establish independent entropy from the OS CSPRNG. File size is not a security-strength claim. See [security scope](SECURITY.md).

## Developer resources
[User guide](USER-GUIDE.md) | [SDK](SDK-START-HERE.md) | [Build](docs/BUILD.md) | [Qualification](docs/QUALIFICATION.md)

Go module: `github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go` (tag `sdk/go/v1.0.0-experimental` at publication). Python package: `eva-genesis-keyforge` 1.0.0rc2, CPython 3.13, offline platform-specific wheels. The root engine handshake remains `0.12.0-experimental`.

Apache 2.0 first-party licensing was approved by the owner. Third-party terms remain applicable. This CPU Hybrid integration candidate is not the earlier reviewed OS-only release; its exact new binaries still require native qualification and independent confirmation. No production keys or real secrets.
