param([string]$ExePath, [string]$NodePath, [string]$SmokePath)
$ErrorActionPreference = "Stop"
if (Get-Process deskmation -ErrorAction SilentlyContinue) { throw "An existing Deskmation process is present." }
if (Get-NetTCPConnection -State Listen -LocalPort 9227 -ErrorAction SilentlyContinue) { throw "The test CDP port is in use." }
$owned = Join-Path ([IO.Path]::GetTempPath()) ("deskmation-m5-" + [guid]::NewGuid())
$null = New-Item -ItemType Directory -Path $owned
foreach ($child in @("config", "local", "tmp", "webview")) { $null = New-Item -ItemType Directory -Path (Join-Path $owned $child) }
[IO.File]::WriteAllText((Join-Path $owned "config\write-check.txt"), "test-owned")
$exe = Join-Path $owned "m5-native.exe"
Copy-Item -LiteralPath $ExePath -Destination $exe
Write-Output ("PRIVATE_NATIVE_ROOT=" + $owned)
foreach ($phase in @("initial", "reopen")) {
    $info = New-Object Diagnostics.ProcessStartInfo
    $info.FileName = $exe
    $info.UseShellExecute = $false
    $info.WorkingDirectory = $owned
    $info.EnvironmentVariables["APPDATA"] = Join-Path $owned "config"
    $info.EnvironmentVariables["LOCALAPPDATA"] = Join-Path $owned "local"
    $info.EnvironmentVariables["TEMP"] = Join-Path $owned "tmp"
    $info.EnvironmentVariables["TMP"] = Join-Path $owned "tmp"
    $info.EnvironmentVariables["WEBVIEW2_USER_DATA_FOLDER"] = Join-Path $owned "webview"
    $info.EnvironmentVariables["DESKMATION_M5_WEBVIEW_PROFILE"] = Join-Path $owned "webview"
    $info.EnvironmentVariables["WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS"] = "--remote-debugging-port=9227 --remote-debugging-address=127.0.0.1"
    $process = [Diagnostics.Process]::Start($info)
    try {
        $ready = $false
        for ($attempt = 0; $attempt -lt 100; $attempt++) {
            if ($process.HasExited) { throw "The owned native process exited before CDP was ready." }
            try { $null = Invoke-RestMethod -Uri "http://127.0.0.1:9227/json/version" -TimeoutSec 1; $ready = $true; break } catch { Start-Sleep -Milliseconds 100 }
        }
        if (!$ready) { throw "The native CDP endpoint did not start." }
        $listeners = @(Get-NetTCPConnection -State Listen -LocalPort 9227)
        if ($listeners | Where-Object { $_.LocalAddress -notin @("127.0.0.1", "::1") }) { throw "CDP is not limited to loopback." }
        & $NodePath $SmokePath $phase $owned
        if ($LASTEXITCODE -ne 0) { throw "Native UI assertions failed." }
    } finally {
        if (!$process.HasExited) {
            $null = $process.CloseMainWindow()
            if (!$process.WaitForExit(5000)) { $process.Kill(); $process.WaitForExit() }
        }
        $process.Dispose()
    }
}
if (!(Test-Path (Join-Path $owned "config\Deskmation\deskmation.db"))) { throw "The private native database is missing." }
if (!(Test-Path (Join-Path $owned "config\Deskmation\.vault.key"))) { throw "The private native vault key is missing." }
Write-Output "NATIVE_UI_AND_RESTART_PASS"
