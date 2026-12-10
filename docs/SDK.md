# SDK quick start

Python 3.13, Windows/Linux x64. Install the matching `eva_genesis_keyforge-1.0.0rc2-py3-none-*.whl` offline with `python -m pip install --no-index --no-deps PATH_TO_WHEEL`.

```python
from eva_genesis_keyforge import Keyforge
from pathlib import Path
k = Keyforge()
print(k.cpu_capabilities())
k.generate_disposable(256, Path.cwd() / 'standard.bin', acknowledge=True)
if k.cpu_capabilities()['rdseed']:
    k.generate_supplemental(256, Path.cwd() / 'cpu.bin', 'cpu-rdseed', acknowledge=True)
```

Use a private local directory and new names. The client accepts `cpu-rdseed` and `cpu-rdrand`; external hardware is deferred to 1.2. Go 1.26.11 module: `github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go`. After publication use `go get github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go@v1.0.0-experimental`.

```go
package main
import (
    "context"
    "log"
    "path/filepath"
    k "github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge"
)
func main() {
    path, err := filepath.Abs("cpu-test.bin")
    if err != nil { log.Fatal(err) }
    if k.CPUCapabilities()["rdseed"] {
        if err := k.GenerateSupplementalFile(context.Background(), "cpu-rdseed", 256, path); err != nil { log.Fatal(err) }
    }
}
```

See ../SECURITY.md. Additional independent entropy is not credited. No production keys or real secrets. Linux tests are current; Windows native acceptance of the new build remains pending. PyPI and the public Go module registry have not yet been published.
