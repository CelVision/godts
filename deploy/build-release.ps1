param(
    [switch]$SkipFrontendBuild
)

$ErrorActionPreference = 'Stop'

$RootDir = Split-Path -Parent $PSScriptRoot
$ClientDir = Join-Path $RootDir 'client'
$ServerDir = Join-Path $RootDir 'server'
$DistDir = Join-Path $PSScriptRoot 'dist'
$StagingDir = Join-Path $DistDir 'staging'
$TarballPath = Join-Path $DistDir 'dts2d-linux-amd64.tar.gz'

if (-not $SkipFrontendBuild) {
    Write-Host '[1/4] Building Player & Admin Vue/PixiJS SPAs (client/dist & client/dist-admin)...' -ForegroundColor Cyan
    & npm --prefix $ClientDir run build
    if ($LASTEXITCODE -ne 0) {
        throw "Frontend build failed with exit code $LASTEXITCODE"
    }
}

$WebDist = Join-Path $ClientDir 'dist'
$AdminWebDist = Join-Path $ClientDir 'dist-admin'
if (-not (Test-Path (Join-Path $WebDist 'index.html'))) {
    throw "Missing player frontend dist at $WebDist"
}
if (-not (Test-Path (Join-Path $AdminWebDist 'admin.html'))) {
    throw "Missing admin frontend dist at $AdminWebDist"
}

Write-Host '[2/4] Cross-compiling dts2d-server for linux/amd64 (CGO_ENABLED=0)...' -ForegroundColor Cyan
$prevGOOS = $env:GOOS
$prevGOARCH = $env:GOARCH
$prevCGO = $env:CGO_ENABLED

if (Test-Path $StagingDir) {
    Remove-Item -Recurse -Force $StagingDir
}
New-Item -ItemType Directory -Force -Path $StagingDir | Out-Null

$BinaryOut = Join-Path $StagingDir 'dts2d-server'
Push-Location $ServerDir
try {
    $env:GOOS = 'linux'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    & go build -trimpath '-ldflags=-s -w' -o $BinaryOut ./cmd/server
    if ($LASTEXITCODE -ne 0) {
        throw "Go linux/amd64 cross-compile failed with exit code $LASTEXITCODE"
    }
}
finally {
    $env:GOOS = $prevGOOS
    $env:GOARCH = $prevGOARCH
    $env:CGO_ENABLED = $prevCGO
    Pop-Location
}

Write-Host '[3/4] Staging server/data, client/dist -> web/, client/dist-admin -> admin-web/, and deploy scripts...' -ForegroundColor Cyan
Copy-Item -Recurse -Force (Join-Path $ServerDir 'data') (Join-Path $StagingDir 'data')
Copy-Item -Recurse -Force $WebDist (Join-Path $StagingDir 'web')
Copy-Item -Recurse -Force $AdminWebDist (Join-Path $StagingDir 'admin-web')

foreach ($f in @('install-vm.sh', 'dts2d.service', 'dts2d.env.example', 'Caddyfile.example')) {
    $src = Join-Path $PSScriptRoot $f
    $dst = Join-Path $StagingDir $f
    $content = [System.IO.File]::ReadAllText($src) -replace "`r`n", "`n"
    [System.IO.File]::WriteAllText($dst, $content, (New-Object System.Text.UTF8Encoding($false)))
}

# Explicit guard: guarantee legacy/ archive is never bundled into the production release package.
$legacyHits = @(Get-ChildItem $StagingDir -Recurse -Force | Where-Object { $_.FullName -match '([\\/])legacy([\\/]|$)' })
if ($legacyHits.Count -gt 0) {
    throw ("Legacy path leaked into release staging dir: " + $legacyHits[0].FullName)
}
Write-Host 'Verified release staging dir excludes legacy/ (0 legacy entries).' -ForegroundColor Green

Write-Host '[4/4] Packing dts2d-linux-amd64.tar.gz...' -ForegroundColor Cyan
if (Test-Path $TarballPath) {
    Remove-Item -Force $TarballPath
}

& tar.exe -czf $TarballPath -C $StagingDir .
if ($LASTEXITCODE -ne 0) {
    throw "tar.exe failed with exit code $LASTEXITCODE"
}

Remove-Item -Recurse -Force $StagingDir

$info = Get-Item $TarballPath
$hash = (Get-FileHash -Algorithm SHA256 $TarballPath).Hash.ToLowerInvariant()
Write-Host ("Release ready: {0} ({1:N2} MB)" -f $info.FullName, ($info.Length / 1MB)) -ForegroundColor Green
Write-Host ("SHA256: {0}" -f $hash) -ForegroundColor Green
