param([switch]$Package, [string]$OutputDirectory = 'build/bin', [string]$GoBinary = '', [ValidateSet('Full','Targeted')][string]$Validation = 'Full')
$ErrorActionPreference = 'Stop'
$projectRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$outputRoot = [IO.Path]::GetFullPath((Join-Path $projectRoot $OutputDirectory))
$buildRoot = (Join-Path $projectRoot 'build') + [IO.Path]::DirectorySeparatorChar
if (-not $outputRoot.StartsWith($buildRoot, [StringComparison]::OrdinalIgnoreCase)) { throw 'OutputDirectory must be a child of this project build directory.' }
New-Item -ItemType Directory -Path $outputRoot -Force | Out-Null
# Wails also runs ./... during embed discovery. Isolate disposable tools/data
# even when local cleanup is unavailable; never modify an existing module file.
$workRoot = Join-Path $projectRoot 'work'
New-Item -ItemType Directory -Path $workRoot -Force | Out-Null
$workModule = Join-Path $workRoot 'go.mod'
if (-not (Test-Path -LiteralPath $workModule)) {
    [IO.File]::WriteAllText($workModule, "module networkworkbench-workspace`n", [Text.UTF8Encoding]::new($false))
}
if (-not $GoBinary) {
    $goCommand = Get-Command go -ErrorAction SilentlyContinue
    if ($goCommand) { $GoBinary = $goCommand.Source } else {
        $toolchain = [regex]::Match([IO.File]::ReadAllText((Join-Path $projectRoot 'go.mod')), '(?m)^toolchain (go\S+)').Groups[1].Value
        $goCacheRoot = if ($env:GOPATH) { ($env:GOPATH -split ';')[0] } else { Join-Path $env:USERPROFILE 'go' }
        $GoBinary = Join-Path $goCacheRoot "pkg\mod\golang.org\toolchain@v0.0.1-$toolchain.windows-amd64\bin\go.exe"
    }
}
if (-not (Test-Path -LiteralPath $goBinary)) { throw 'Install the Go toolchain specified in go.mod, then rerun this script.' }
function Assert-Success { if ($LASTEXITCODE -ne 0) { throw "Command failed with exit code $LASTEXITCODE" } }
Push-Location $projectRoot
try {
    & $goBinary version; Assert-Success
    Push-Location (Join-Path $projectRoot 'frontend')
    try { npm ci; Assert-Success; npm run format:check; Assert-Success; npm run build; Assert-Success } finally { Pop-Location }
    & $goBinary mod verify; Assert-Success
    $testPackages = if ($Validation -eq 'Full') { @('.','./cmd/...','./frontend','./internal/...') } else { @('./internal/application','./internal/storage','./internal/audit','./internal/session/cli','./internal/bridge','./internal/architecture') }
    & $goBinary run ./cmd/contract -check; Assert-Success
    & $goBinary test @testPackages; Assert-Success
    & $goBinary vet @testPackages; Assert-Success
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
