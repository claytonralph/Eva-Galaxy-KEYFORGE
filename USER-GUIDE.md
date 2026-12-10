# KEYFORGE 1.0 | User guide

## Install or run
On Windows, extract the entire archive to a local NTFS folder controlled by your account. Double-click `INSTALL-KEYFORGE.exe`. Confirm the installation; the installer verifies the exact payload, ownership and permissions, and uses a per-user directory in LocalAppData. It will not overwrite an existing installation. On success, choose whether to launch the application. If the installer reports an error, do not disable security checks. The portable application is `keyforge-nexus/keyforge-nexus.exe`. On Linux, extract the complete archive and launch `./keyforge-nexus/keyforge-nexus` from a graphical session. Do not move individual runtime files out of the bundle.

## Generate
1. Select **Standard** (operating-system random generator) or **CPU Hybrid** (operating-system randomness plus processor randomness).
2. Select 256, 512 or 1024 bits. This sets the output to 32, 64 or 128 bytes respectively.
3. For CPU Hybrid, select a supported RDSEED or RDRAND instruction. The app detects support automatically. If neither is exposed, select Standard. It never silently switches an explicitly selected CPU mode to Standard.
4. Confirm experimental use and click **Generate key file…**. Choose a new `.bin` file in a private supported local directory. The activity panel reports completion or failure, never key bytes. The confirmation resets after each attempted generation. Do not retry an uncertain publication blindly.

## Diagnostics
The diagnostics screen tests source health, monitors eight batches and runs joint extraction on built-in public fixtures. Choose a sample condition and select the corresponding operation. Intentional fault conditions should be rejected. The public extraction vectors are not secret key material.

## AXIOM
Select **Calculate resource bounds** to calculate the supplied model's resource and extraction bounds. These are model results, not measurements of hardware security.

## Settings & help
Check the processor capabilities, the bundled engine handshake, or run quantum diagnostics. The activity area is scrollable. The window can be resized. External USB/serial hardware is reserved for version 1.2.

## Troubleshooting
If the CPU source is unavailable, Standard is an alternative. If file publication fails, inspect the destination without exposing its contents. Select a new filename in a private local folder. On Windows use local fixed NTFS. The installer refuses directories with unsafe ownership or permissions. Keep the complete application directory together. See SECURITY.md for experimental limitations. This is an integration candidate: the final Windows GUI and graphical installer are awaiting native acceptance.
