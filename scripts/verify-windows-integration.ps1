$ErrorActionPreference='Stop'
Set-Location -LiteralPath $PSScriptRoot
$report=Join-Path $PSScriptRoot 'WINDOWS-QUALIFICATION.txt'
$lines=[System.Collections.Generic.List[string]]::new()
function Record([string]$message) { $lines.Add($message); Write-Host $message; $lines | Set-Content -Encoding UTF8 -LiteralPath $report }
$root=$null
function Run([string]$exe,[string[]]$arguments,[int]$expected) {
    $stdout=Join-Path $root ('stdout-'+[guid]::NewGuid().ToString()+'.txt'); $stderr=$stdout+'.err'
    $proc=Start-Process -FilePath $exe -ArgumentList $arguments -WorkingDirectory $PSScriptRoot -RedirectStandardOutput $stdout -RedirectStandardError $stderr -PassThru
    if(-not $proc.WaitForExit(120000)){ $proc.Kill(); throw 'Operation timed out' }
    $proc.Refresh(); if($proc.ExitCode -ne $expected){throw ('Unexpected exit '+$proc.ExitCode+': '+(Get-Content -LiteralPath $stderr -Raw))}
    return ((Get-Content -LiteralPath $stdout -Raw)+(Get-Content -LiteralPath $stderr -Raw))
}
try {
    Record 'KEYFORGE 1.0 integrated Windows qualification'
    $root=Join-Path $env:LOCALAPPDATA ('KEYFORGE-qualification-'+[guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $root | Out-Null
    $sid=[System.Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    & icacls $root /inheritance:r /grant:r "*$($sid):(OI)(CI)(F)" '*S-1-5-18:(OI)(CI)(F)' '*S-1-5-32-544:(OI)(CI)(F)' | Out-Null
    if($LASTEXITCODE -ne 0){throw 'Cannot establish a private qualification directory'}
    $env:TEMP=$root; $env:TMP=$root
    $engine=Join-Path $PSScriptRoot 'keyforge-nexus\_internal\bin\windows-amd64\keyforge.exe'
    $gui=Join-Path $PSScriptRoot 'keyforge-nexus\keyforge-nexus.exe'
    $installer=Join-Path $PSScriptRoot 'INSTALL-KEYFORGE.exe'
    Record ('Engine SHA256 '+(Get-FileHash -LiteralPath $engine).Hash.ToLower())
    Record ('GUI SHA256 '+(Get-FileHash -LiteralPath $gui).Hash.ToLower())
    Record ('Installer SHA256 '+(Get-FileHash -LiteralPath $installer).Hash.ToLower())
    $result=Run $installer @('--verify-only') 0; if($result -notmatch '1051 payload hashes'){throw 'Manifest verification missing'}; Record 'Payload verification PASS'
    $result=Run $gui @('--self-test') 0; if($result -notmatch 'GUI: QUANTUM diagnostics'){throw 'Portable GUI self-test marker missing'}; Record 'Portable GUI PASS'
    $quoted='"'+$root+'"'; $result=Run $installer @('--install-root',$quoted) 0; if($result -notmatch 'PASS: installed 1051 payload files'){throw 'Installation marker missing'}; Record 'Private local installation PASS'
    $installed=Join-Path $root 'VTM Labs\KEYFORGE\1.0-cpu-hybrid\keyforge-nexus.exe'
    if((Get-FileHash -LiteralPath $installed).Hash -ne (Get-FileHash -LiteralPath $gui).Hash){throw 'Installed application hash mismatch'}
    $result=Run $installed @('--self-test') 0; if($result -notmatch 'GUI: QUANTUM diagnostics'){throw 'Installed GUI self-test marker missing'}; Record 'Installed GUI PASS'
    $result=Run $installer @('--install-root',$quoted) 1; if($result -notmatch 'no overwrite'){throw 'Repeated installation was not refused'}; Record 'Repeat installation rejection PASS'
    Record 'RESULT: PASS (portable, installed, engine, manifest; graphical setup requires separate visual confirmation)'
} catch {Record ('RESULT: FAIL - '+$_.Exception.Message)} finally {
    if($root -and (Test-Path -LiteralPath $root)){Remove-Item -LiteralPath $root -Recurse -Force -ErrorAction SilentlyContinue}
}
