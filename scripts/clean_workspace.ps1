param([switch]$Apply, [switch]$KeepToolchain, [switch]$DevelopmentCache, [switch]$RuntimeOnly, [switch]$ArchiveOnly)
$ErrorActionPreference = 'Stop'
if ($ArchiveOnly) { $RuntimeOnly = $true }
$projectRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$prefix = $projectRoot + [IO.Path]::DirectorySeparatorChar
$workRoot = Join-Path $projectRoot 'work'
$buildRoot = Join-Path $projectRoot 'build'
$versionMatch = [regex]::Match([IO.File]::ReadAllText((Join-Path $projectRoot 'internal/domain/model.go')), 'const Version = "([^"]+)"')
if (-not $versionMatch.Success) { throw 'Cannot identify the current version.' }
$version = $versionMatch.Groups[1].Value

# A fixed allowlist of disposable development artifacts. Unknown directories,
# local-only, application data and .git are never candidates. Development caches
# are opt-in and can be restored from package-lock.json by npm ci.
$candidates = [Collections.Generic.List[string]]::new()
if (Test-Path -LiteralPath $workRoot) {
    foreach ($item in Get-ChildItem -LiteralPath $workRoot -Force) {
        if ($item.Name -match '^(analysis-(?:review(?:-data|-[0-9]{8}|\.exe|\.(?:stdout|stderr)\.log)?|retry-results)|audit-[A-Za-z0-9._-]+|ci-review(?:-[0-9]+)?|review[0-9.]+(?:-[A-Za-z0-9._-]+)?|research|portable-smoke)$') {
            $candidates.Add($item.FullName)
        }
    }
    $oldToolchain = Join-Path $workRoot 'toolchain'
    if (-not $KeepToolchain -and (Test-Path -LiteralPath $oldToolchain)) {
        Push-Location $projectRoot
        try { $goBinary = python -c "import sys; from pathlib import Path; sys.path.insert(0,'scripts'); from toolchain import find_go; print(find_go(Path.cwd()))" } finally { Pop-Location }
        if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $goBinary -PathType Leaf)) { throw 'A working replacement Go toolchain is required.' }
        if ([IO.Path]::GetFullPath($goBinary).StartsWith($oldToolchain + '\', [StringComparison]::OrdinalIgnoreCase)) { throw 'The work/toolchain copy is still in use.' }
        $candidates.Add($oldToolchain)
    }
}
$releaseRoot = Join-Path $buildRoot 'release'
if (Test-Path -LiteralPath $releaseRoot) {
    foreach ($item in Get-ChildItem -LiteralPath $releaseRoot -File) {
        if ($item.Name -match '^NetWorkbench-(0\.2\.0-review\.[0-9]+)-windows-amd64(?:-portable)?\.zip$' -and $Matches[1] -ne $version) {
            $candidates.Add($item.FullName)
        }
    }
}
# Empty unpacked release trees contain no user data; keep any tree with files.
if (Test-Path -LiteralPath $releaseRoot) {
    foreach ($item in Get-ChildItem -LiteralPath $releaseRoot -Directory) {
        if (@(Get-ChildItem -LiteralPath $item.FullName -Recurse -Force -File).Count -eq 0) { $candidates.Add($item.FullName) }
    }
}
if (Test-Path -LiteralPath $buildRoot) {
    foreach ($item in Get-ChildItem -LiteralPath $buildRoot -Directory) {
        if ($item.Name -match '^review[0-9]+$') { $candidates.Add($item.FullName) }
    }
}
foreach ($relative in @('frontend/test-results', 'frontend/playwright-report', 'frontend/wailsjs', 'scripts/__pycache__', 'storage.test.exe', 'test-results', 'playwright-report')) {
    $path = Join-Path $projectRoot $relative
    if (Test-Path -LiteralPath $path) { $candidates.Add($path) }
}
if ($DevelopmentCache) {
    foreach ($relative in @('frontend/node_modules', 'frontend/dist')) {
        $path = Join-Path $projectRoot $relative
        if (Test-Path -LiteralPath $path) { $candidates.Add($path) }
    }
}
# Opt-in compact runtime layout: keep the desktop executable and portable ZIP.
# The simulator executable and source archive can be rebuilt from this checkout.
$portableName = "NetWorkbench-$version-windows-amd64-portable.zip"
$portablePath = Join-Path $releaseRoot $portableName
if ($ArchiveOnly) {
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    if (-not (Test-Path -LiteralPath $portablePath -PathType Leaf)) { throw 'The current portable ZIP is required for archive-only cleanup.' }
    $desktopPath = Join-Path $buildRoot 'bin/NetWorkbench.exe'
    $archive = [IO.Compression.ZipFile]::OpenRead($portablePath)
    try {
        $entry = $archive.GetEntry('NetWorkbench.exe')
        if (-not $entry) { throw 'The portable ZIP does not contain the desktop application.' }
        if (Test-Path -LiteralPath $desktopPath -PathType Leaf) {
            $stream = $entry.Open()
            $hasher = [Security.Cryptography.SHA256]::Create()
            try { $packedHash = [BitConverter]::ToString($hasher.ComputeHash($stream)).Replace('-', '') }
            finally { $stream.Dispose(); $hasher.Dispose() }
            if ($packedHash -ne (Get-FileHash -LiteralPath $desktopPath -Algorithm SHA256).Hash) { throw 'The portable ZIP differs from the desktop application; keep both.' }
            $candidates.Add($desktopPath)
        }
    } finally { $archive.Dispose() }
}
if ($RuntimeOnly) {
    foreach ($relative in @('build/bin/NetWorkbench-review.exe', "build/release/NetWorkbench-$version-windows-amd64.zip")) {
        $path = Join-Path $projectRoot $relative
        if (Test-Path -LiteralPath $path -PathType Leaf) { $candidates.Add($path) }
    }
}
# Empty historical directory trees are safe; any remaining files keep the tree.
foreach ($relative in @('pending-delete','runtime-data')) {
    $path = Join-Path $projectRoot $relative
    if ((Test-Path -LiteralPath $path -PathType Container) -and @(Get-ChildItem -LiteralPath $path -Recurse -Force -File).Count -eq 0) { $candidates.Add($path) }
}
if ($Apply) {
    $running = @(Get-CimInstance Win32_Process | Where-Object { $_.ExecutablePath -and $_.ExecutablePath.StartsWith($prefix, [StringComparison]::OrdinalIgnoreCase) })
    if ($running.Count) { throw 'Close workspace applications and tests before cleanup.' }
    if (-not $ArchiveOnly -and -not (Test-Path -LiteralPath (Join-Path $buildRoot 'bin/NetWorkbench.exe') -PathType Leaf)) { throw 'Build and keep the current desktop application before deleting old artifacts.' }
    if ($RuntimeOnly -and -not (Test-Path -LiteralPath $portablePath -PathType Leaf)) { throw 'Build the current portable ZIP before runtime-only cleanup.' }
}
$deleted = 0L
foreach ($candidate in $candidates) {
    $resolved = [IO.Path]::GetFullPath((Resolve-Path -LiteralPath $candidate).Path)
    if (-not $resolved.StartsWith($prefix, [StringComparison]::OrdinalIgnoreCase)) { throw "Target escapes workspace: $resolved" }
    $item = Get-Item -LiteralPath $resolved -Force
    if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Refusing linked target: $resolved" }
    $entries = if ($item.PSIsContainer) { @(Get-ChildItem -LiteralPath $resolved -Recurse -Force) } else { @($item) }
    if (@($entries | Where-Object { $_.Attributes -band [IO.FileAttributes]::ReparsePoint }).Count) { throw "Refusing linked descendant: $resolved" }
    $bytes = ($entries | Where-Object { -not $_.PSIsContainer } | Measure-Object Length -Sum).Sum
    [PSCustomObject]@{Path=$resolved; MiB=[math]::Round($bytes/1MB,2); Action=$(if ($Apply) {'Delete'} else {'Preview'})}
    if ($Apply) {
        # Remove known leaves before their parents. Recursive provider deletion on
        # Windows can otherwise stop at a directory whose children are pending deletion.
        foreach ($leaf in $entries | Where-Object { -not $_.PSIsContainer }) {
            Remove-Item -LiteralPath $leaf.FullName -Force
        }
        if ($item.PSIsContainer) {
            $directories = @($entries | Where-Object { $_.PSIsContainer } | Sort-Object { $_.FullName.Length } -Descending) + @($item)
            foreach ($directory in $directories) {
                if (@(Get-ChildItem -LiteralPath $directory.FullName -Force).Count) { throw "Directory changed during cleanup: $($directory.FullName)" }
                for ($attempt = 0; $attempt -lt 3; $attempt++) {
                    try { Remove-Item -LiteralPath $directory.FullName -Force -ErrorAction Stop; break }
                    catch {
                        if ($attempt -eq 2 -or ($_.Exception.HResult -band 0xffff) -ne 145) { throw }
                        Start-Sleep -Milliseconds 200
                    }
                }
            }
        }
    }
    $deleted += $bytes
}
Write-Host ("{0}: {1:N2} MiB" -f $(if ($Apply) {'Deleted'} else {'Eligible'}), ($deleted/1MB))

if ($Apply -and $RuntimeOnly) {
    $checksum = (Get-FileHash -LiteralPath $portablePath -Algorithm SHA256).Hash.ToLowerInvariant()
    [IO.File]::WriteAllText((Join-Path $releaseRoot 'SHA256SUMS.txt'), "$checksum  $portableName`n", [Text.UTF8Encoding]::new($false))
}
