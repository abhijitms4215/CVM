# Builds the Linux binary and stages deployment artifacts under ./out
# in a layout that mirrors the target rootfs.
#
#   out/usr/local/bin/attestation-server
#   out/etc/systemd/system/attestation-server.service
#   out/etc/systemd/system-generators/attestation-server-generator
#
# Just `cp -a out/. "$ROOT/"` — the generator wires up autostart at boot.
#
# Usage:  pwsh ./build.ps1

$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
Push-Location $root
try {
    $out = Join-Path $root "out"
    $bin = Join-Path $out  "usr/local/bin"
    $svc = Join-Path $out  "etc/systemd/system"
    $gen = Join-Path $out  "etc/systemd/system-generators"

    if (Test-Path $out) { Remove-Item -Recurse -Force $out }
    New-Item -ItemType Directory -Force -Path $bin, $svc, $gen | Out-Null

    $env:GOOS = "linux"
    $env:GOARCH = "amd64"
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags "-s -w" -o (Join-Path $bin "attestation-server") .

    Copy-Item (Join-Path $root "systemd/attestation-server.service") `
              (Join-Path $svc  "attestation-server.service")

    # The generator script must use LF line endings and ship +x on Linux.
    $genSrc = Join-Path $root "systemd/attestation-server-generator"
    $genDst = Join-Path $gen  "attestation-server-generator"
    $genText = (Get-Content -Raw $genSrc) -replace "`r`n", "`n"
    [System.IO.File]::WriteAllText($genDst, $genText)

    Write-Host "`nStaged in ./out:"
    Get-ChildItem -Recurse -File $out |
        ForEach-Object { "  " + $_.FullName.Substring($root.Length + 1).Replace('\','/') + "  ($($_.Length) bytes)" }
}
finally {
    Pop-Location
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
}
