param(
  [switch]$SkipBuild
)

$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$failures = New-Object System.Collections.Generic.List[string]

function Write-Section([string]$title) {
  Write-Host ''
  Write-Host ("=== " + $title + " ===") -ForegroundColor Cyan
}

function Fail-Check([string]$msg) {
  Write-Host ("[FAIL] " + $msg) -ForegroundColor Red
  $failures.Add($msg) | Out-Null
}

function Pass-Check([string]$msg) {
  Write-Host ("[PASS] " + $msg) -ForegroundColor Green
}

Push-Location $repoRoot
try {
  # 1. UTF-8 No-BOM Check
  Write-Section '1. UTF-8 No-BOM Check'
  $bomHits = New-Object System.Collections.Generic.List[string]
  $bomExts = @('.go', '.ts', '.vue', '.css', '.json', '.md', '.ps1', '.sql')
  $scanRoots = @('AGENTS.md', '.gitattributes', '.editorconfig', 'docs', 'scripts', 'client/src', 'server/cmd', 'server/internal', 'server/data')
  foreach ($entry in $scanRoots) {
    if (-not (Test-Path $entry)) { continue }
    $items = if ((Get-Item $entry).PSIsContainer) {
      Get-ChildItem $entry -Recurse -File | Where-Object { $bomExts -contains $_.Extension.ToLowerInvariant() }
    } else {
      @(Get-Item $entry)
    }
    foreach ($f in $items) {
      $bytes = [System.IO.File]::ReadAllBytes($f.FullName)
      if ($bytes.Length -ge 3 -and $bytes[0] -eq 0xEF -and $bytes[1] -eq 0xBB -and $bytes[2] -eq 0xBF) {
        $bomHits.Add($f.FullName.Substring($repoRoot.Length + 1)) | Out-Null
      }
    }
  }
  if ($bomHits.Count -gt 0) {
    $bomHits | ForEach-Object { Write-Host ('  BOM: ' + $_) -ForegroundColor Yellow }
    Fail-Check ('Found ' + $bomHits.Count + ' file(s) with UTF-8 BOM')
  } else {
    Pass-Check '0 files contain UTF-8 BOM'
  }

  # 2. Legacy Isolation Check
  Write-Section '2. Legacy Isolation Check'
  $legacyHits = New-Object System.Collections.Generic.List[string]
  $activeCodeDirs = @('server/internal', 'server/cmd/server', 'server/cmd/catalog-ctl', 'client/src')
  foreach ($dir in $activeCodeDirs) {
    if (-not (Test-Path $dir)) { continue }
    $matches = Get-ChildItem $dir -Recurse -File -Include '*.go','*.ts','*.vue','*.css' |
      Select-String -Pattern '(legacy/|legacy\\|\.\./legacy)'
    foreach ($m in $matches) {
      $rel = $m.Path.Substring($repoRoot.Length + 1)
      $legacyHits.Add(('{0}:{1}: {2}' -f $rel, $m.LineNumber, $m.Line.Trim())) | Out-Null
    }
  }
  if ($legacyHits.Count -gt 0) {
    $legacyHits | ForEach-Object { Write-Host ('  ' + $_) -ForegroundColor Yellow }
    Fail-Check ('Found ' + $legacyHits.Count + ' active reference(s) to legacy/')
  } else {
    Pass-Check 'Active server/client code has 0 legacy/ dependencies'
  }

  # 3. Client Raw fetch() Boundary Check
  Write-Section '3. Client Raw fetch() Boundary Check'
  $fetchHits = New-Object System.Collections.Generic.List[string]
  if (Test-Path 'client/src') {
    $allowedFetch = @('client\src\game\api.ts', 'client\src\game\configCache.ts', 'client\src\admin\api.ts')
    $matches = Get-ChildItem 'client/src' -Recurse -File -Include '*.ts','*.vue' |
      Select-String -Pattern '\bfetch\s*\('
    foreach ($m in $matches) {
      $rel = $m.Path.Substring($repoRoot.Length + 1).Replace('/', '\')
      if ($allowedFetch -notcontains $rel) {
        $fetchHits.Add(('{0}:{1}: {2}' -f $rel, $m.LineNumber, $m.Line.Trim())) | Out-Null
      }
    }
  }
  if ($fetchHits.Count -gt 0) {
    $fetchHits | ForEach-Object { Write-Host ('  ' + $_) -ForegroundColor Yellow }
    Fail-Check 'Raw fetch() outside api.ts / configCache.ts'
  } else {
    Pass-Check 'All client fetch() calls route through api.ts or configCache.ts'
  }

  # 4. Docs Relative Link Check
  Write-Section '4. Docs Relative Link Check'
  $brokenLinks = New-Object System.Collections.Generic.List[string]
  if (Test-Path 'docs') {
    $mdFiles = Get-ChildItem 'docs' -Recurse -File -Include '*.md'
    foreach ($mf in $mdFiles) {
      $lines = Get-Content $mf.FullName -Encoding UTF8
      for ($i = 0; $i -lt $lines.Count; $i++) {
        $line = $lines[$i]
        $absMatches = [regex]::Matches($line, 'file:///[^\s\)]+')
        foreach ($am in $absMatches) {
          $rel = $mf.FullName.Substring($repoRoot.Length + 1)
          $brokenLinks.Add(('{0}:{1}: local absolute URI {2}' -f $rel, ($i + 1), $am.Value)) | Out-Null
        }
        $linkMatches = [regex]::Matches($line, '\]\(([^)]+\.md(?:#[^)]+)?)\)')
        foreach ($lm in $linkMatches) {
          $targetRaw = $lm.Groups[1].Value
          if ($targetRaw -match '^https?://' -or $targetRaw -match '^file://') { continue }
          $targetPathOnly = ($targetRaw -split '#')[0]
          $resolved = Join-Path $mf.DirectoryName $targetPathOnly
          if (-not (Test-Path $resolved)) {
            $rel = $mf.FullName.Substring($repoRoot.Length + 1)
            $brokenLinks.Add(('{0}:{1}: missing target {2}' -f $rel, ($i + 1), $targetRaw)) | Out-Null
          }
        }
      }
    }
  }
  if ($brokenLinks.Count -gt 0) {
    $brokenLinks | ForEach-Object { Write-Host ('  ' + $_) -ForegroundColor Yellow }
    Fail-Check ('Found ' + $brokenLinks.Count + ' broken or absolute doc link(s)')
  } else {
    Pass-Check 'All docs relative markdown links resolve cleanly'
  }

  # 5. Go gofmt Check
  Write-Section '5. Go gofmt Check'
  Push-Location 'server'
  try {
    $unfmt = @(gofmt -l .)
    if ($unfmt.Count -gt 0 -and ($unfmt | Where-Object { $_ -ne '' }).Count -gt 0) {
      $unfmt | Where-Object { $_ -ne '' } | ForEach-Object { Write-Host ('  unformatted: ' + $_) -ForegroundColor Yellow }
      Fail-Check 'gofmt found unformatted Go file(s)'
    } else {
      Pass-Check 'gofmt -l . clean'
    }

    # 6. Go go vet Check
    Write-Section '6. Go go vet Check'
    & go vet ./...
    if ($LASTEXITCODE -ne 0) {
      Fail-Check ('go vet ./... exited with ' + $LASTEXITCODE)
    } else {
      Pass-Check 'go vet ./... passed'
    }

    # 7. Go Tests
    Write-Section '7. Go Test Suite'
    & go test -count=1 ./...
    if ($LASTEXITCODE -ne 0) {
      Fail-Check ('go test -count=1 ./... exited with ' + $LASTEXITCODE)
    } else {
      Pass-Check 'go test -count=1 ./... passed'
    }

    # 8. Go Binary Build
    if (-not $SkipBuild) {
      Write-Section '8. Go Server Binary Build'
      $running = Get-Process -Name 'dts2d-server' -ErrorAction SilentlyContinue
      if ($running) {
        $tmpBin = 'bin/dts2d-server.verify.exe'
        & go build -o $tmpBin ./cmd/server
        $buildExit = $LASTEXITCODE
        if (Test-Path $tmpBin) { Remove-Item -Force $tmpBin }
        if ($buildExit -ne 0) {
          Fail-Check ('go build (verify binary while server running) exited with ' + $buildExit)
        } else {
          Pass-Check 'go build verified via bin/dts2d-server.verify.exe (live dts2d-server running)'
        }
      } else {
        & go build -o bin/dts2d-server.exe ./cmd/server
        if ($LASTEXITCODE -ne 0) {
          Fail-Check ('go build exited with ' + $LASTEXITCODE)
        } else {
          Pass-Check 'go build -o bin/dts2d-server.exe passed'
        }
      }
    } else {
      Write-Section '8. Go Server Binary Build (Skipped via -SkipBuild)'
    }
  } finally {
    Pop-Location
  }

  # 9. Frontend Typecheck & Build
  if (-not $SkipBuild) {
    Write-Section '9. Frontend Build Check'
    & npm --prefix client run build
    if ($LASTEXITCODE -ne 0) {
      Fail-Check ('npm --prefix client run build exited with ' + $LASTEXITCODE)
    } else {
      Pass-Check 'npm --prefix client run build passed'
    }
  } else {
    Write-Section '9. Frontend Build Check (Skipped via -SkipBuild)'
  }

  # 10. Lobby Typed Protocol Check (0 untyped map[string]any)
  Write-Section '10. Lobby Typed Protocol Check'
  $mapAnyHits = @(Get-ChildItem 'server/internal/lobby/*' -File -Include '*.go' -Exclude '*_test.go' |
    Select-String -Pattern 'map\[string\]any')
  if ($mapAnyHits.Count -gt 0) {
    $mapAnyHits | ForEach-Object { Write-Host ('  ' + $_.Path.Substring($repoRoot.Length + 1) + ':' + $_.LineNumber + ': ' + $_.Line.Trim()) -ForegroundColor Yellow }
    Fail-Check ('Found ' + $mapAnyHits.Count + ' untyped map[string]any occurrence(s) in server/internal/lobby/')
  } else {
    Pass-Check '0 untyped map[string]any occurrences in server/internal/lobby/'
  }

  # 11. Frontend ESLint Check
  Write-Section '11. Frontend ESLint Check'
  & npm --prefix client run lint
  if ($LASTEXITCODE -ne 0) {
    Fail-Check ('npm --prefix client run lint exited with ' + $LASTEXITCODE)
  } else {
    Pass-Check 'npm --prefix client run lint passed'
  }

  # 12. Governance Ratchet Metrics (informational)
  Write-Section '12. Governance Ratchet Metrics (Info)'
  $oversized = New-Object System.Collections.Generic.List[string]
  foreach ($dir in @('server/internal', 'client/src')) {
    if (-not (Test-Path $dir)) { continue }
    Get-ChildItem $dir -Recurse -File -Include '*.go','*.ts','*.vue','*.css' -Exclude '*_test.go' | ForEach-Object {
      $lc = (Get-Content $_.FullName | Measure-Object -Line).Lines
      if ($lc -gt 800) {
        $rel = $_.FullName.Substring($repoRoot.Length + 1)
        $oversized.Add(('{0,5}  {1}' -f $lc, $rel)) | Out-Null
      }
    }
  }
  Write-Host ('Oversized files (>800 lines, excl *_test.go): ' + $oversized.Count)
  $oversized | Sort-Object -Descending | ForEach-Object { Write-Host ('  ' + $_) }

  Write-Host ''
  if ($failures.Count -gt 0) {
    Write-Host ('VERIFY FAILED (' + $failures.Count + ' check(s) failed)') -ForegroundColor Red
    exit 1
  }
  Write-Host 'ALL VERIFICATION GATES PASSED' -ForegroundColor Green
  exit 0
} finally {
  Pop-Location
}
