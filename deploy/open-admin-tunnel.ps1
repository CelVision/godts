param(
    [string]$ServerHost = '',
    [string]$User = 'davidzhouyuzhou',
    [int]$LocalPort = 9090,
    [int]$RemotePort = 9090
)

$ErrorActionPreference = 'Stop'

if ([string]::IsNullOrWhiteSpace($ServerHost)) {
    $vmCfg = Join-Path $PSScriptRoot 'vmsetting.json'
    if (Test-Path $vmCfg) {
        try {
            $parsed = Get-Content $vmCfg -Raw -Encoding UTF8 | ConvertFrom-Json
            $natIP = $parsed.networkInterfaces[0].accessConfigs[0].natIP
            if ($natIP) { $ServerHost = $natIP }
        } catch {
            # ignore parse failures and require explicit -ServerHost
        }
    }
}

if ([string]::IsNullOrWhiteSpace($ServerHost)) {
    throw 'Please pass -ServerHost <VM_IP_OR_HOST>'
}

$target = "${User}@${ServerHost}"
$forward = "${LocalPort}:127.0.0.1:${RemotePort}"
Write-Host ("Opening SSH tunnel to {0} ({1})..." -f $target, $forward) -ForegroundColor Cyan
Write-Host ("Once connected, open http://127.0.0.1:{0} in your browser. Press Ctrl+C to close." -f $LocalPort) -ForegroundColor Green

& ssh -N -o ExitOnForwardFailure=yes -L $forward $target
