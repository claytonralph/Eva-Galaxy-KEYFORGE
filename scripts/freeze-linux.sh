#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
PYTHON=${PYTHON:-python3}
"$PYTHON" -m PyInstaller --version | grep -Fx 6.22.3
"$PYTHON" -m PyInstaller --noconfirm --clean --onedir --name keyforge-nexus --distpath dist/linux-amd64 --workpath build/freeze-linux --specpath build --add-binary "$PWD/bin/linux-amd64/keyforge:bin/linux-amd64" --add-data "$PWD/fixtures/axiom-hypothetical.json:fixtures" --add-data "$PWD/fixtures/axiom-resource-hypothetical.json:fixtures" nexus_entry.py
