param()
$ErrorActionPreference = 'Stop'
# Keep one build pipeline: tests and documentation checks precede both ZIPs.
& (Join-Path $PSScriptRoot 'build.ps1') -Package
Write-Host 'Portable ZIP created in build/release. Extract it, then run NetWorkbench.exe.'
