param([switch]$Package, [string]$OutputDirectory = 'build/bin')
$ErrorActionPreference = 'Stop'
$projectRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$outputRoot = [IO.Path]::GetFullPath((Join-Path $projectRoot $OutputDirectory))
$buildRoot = (Join-Path $projectRoot 'build') + [IO.Path]::DirectorySeparatorChar
if (-not $outputRoot.StartsWith($buildRoot, [StringComparison]::OrdinalIgnoreCase)) { throw 'OutputDirectory must be a child of this project build directory.' }
New-Item -ItemType Directory -Path $outputRoot -Force | Out-Null
$goCommand = Get-Command go -ErrorAction SilentlyContinue
if ($goCommand) { $goBinary = $goCommand.Source } else { $goBinary = Join-Path $projectRoot 'work\toolchain\go\bin\go.exe' }
if (-not (Test-Path -LiteralPath $goBinary)) { throw 'Install the Go toolchain specified in go.mod, then rerun this script.' }
function Assert-Success { if ($LASTEXITCODE -ne 0) { throw "Command failed with exit code $LASTEXITCODE" } }
Push-Location $projectRoot
try {
    & $goBinary version; Assert-Success
    Push-Location (Join-Path $projectRoot 'frontend')
    try { npm ci; Assert-Success; npm run format:check; Assert-Success; npm run build; Assert-Success } finally { Pop-Location }
    & $goBinary mod verify; Assert-Success
    & $goBinary test ./...; Assert-Success
    & $goBinary vet ./...; Assert-Success
    python scripts/check_architecture.py; Assert-Success
    python scripts/generate_command_catalog.py --check --go $goBinary; Assert-Success
    python scripts/check_docs.py; Assert-Success
    $originalPath = $env:PATH
    $wailsFilename = 'NetWorkbench-build-' + [Guid]::NewGuid().ToString('N') + '.exe'
    $wailsOutput = Join-Path $projectRoot ('build/bin/' + $wailsFilename)
    try {
        $env:PATH = (Split-Path $goBinary) + ';' + $env:PATH
        # Use the SDK version from go.mod; the CLI must never drift independently.
        $wailsVersion = & $goBinary list -m -f '{{.Version}}' github.com/wailsapp/wails/v2; Assert-Success
        & $goBinary run "github.com/wailsapp/wails/v2/cmd/wails@$wailsVersion" build -s -skipbindings -trimpath -webview2 error -o $wailsFilename; Assert-Success
        Move-Item -LiteralPath $wailsOutput -Destination (Join-Path $outputRoot 'NetWorkbench.exe') -Force
    } finally {
        $env:PATH = $originalPath
        if (Test-Path -LiteralPath $wailsOutput) { Remove-Item -LiteralPath $wailsOutput -Force }
    }
    & $goBinary build -trimpath -ldflags '-s -w' -o (Join-Path $outputRoot 'NetWorkbench-review.exe') ./cmd/review; Assert-Success
    if ($Package) {
        python scripts/package_release.py --go $goBinary --bin-dir $outputRoot; Assert-Success
    }
} finally { Pop-Location }
