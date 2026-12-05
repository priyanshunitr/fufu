param(
    [string]$ApiUrl = 'https://fufu-ofqd.onrender.com',
    [string]$AndroidSdk = $env:ANDROID_HOME,
    [string]$JavaHome = $env:JAVA_HOME
)

$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$frontendRoot = Join-Path $repoRoot 'frontend'
$signingRoot = Join-Path $frontendRoot '.local/android-signing'
$secretFile = Join-Path $signingRoot 'credentials.json'
$keystore = Join-Path $signingRoot 'fufu-release.jks'
$artifactRoot = Join-Path $repoRoot 'artifacts/android'
$uri = [Uri]$ApiUrl
if (!$uri.IsAbsoluteUri -or $uri.Scheme -ne 'https' -or $uri.UserInfo -or $uri.Query -or $uri.Fragment -or $uri.AbsolutePath -ne '/') {
    throw 'ApiUrl must be an HTTPS origin without credentials, a path, query or fragment.'
}
if (!$AndroidSdk -or !(Test-Path -LiteralPath (Join-Path $AndroidSdk 'platform-tools/adb.exe'))) {
    throw 'Pass -AndroidSdk with the installed Android SDK directory, or set ANDROID_HOME.'
}
if (!$JavaHome -or !(Test-Path -LiteralPath (Join-Path $JavaHome 'bin/keytool.exe'))) {
    throw 'Pass -JavaHome with a supported JDK directory, or set JAVA_HOME.'
}

$env:ANDROID_HOME = $AndroidSdk
$env:ANDROID_SDK_ROOT = $AndroidSdk
$env:JAVA_HOME = $JavaHome
$configFile = Join-Path $frontendRoot 'src/config.ts'
$originalConfig = Get-Content -LiteralPath $configFile -Raw
$env:NODE_ENV = 'production'
$env:CI = '1'

New-Item -ItemType Directory -Path $signingRoot -Force | Out-Null
if ((Test-Path -LiteralPath $secretFile) -ne (Test-Path -LiteralPath $keystore)) {
    throw 'Signing files are incomplete. Restore the existing key and credentials together; do not replace them.'
}
if (!(Test-Path -LiteralPath $secretFile)) {
    $secret = [Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
    $signing = @{ alias = 'fufu-release'; storePassword = $secret; keyPassword = $secret }
    $env:FUFU_ANDROID_STORE_PASSWORD = $signing.storePassword
    $env:FUFU_ANDROID_KEY_PASSWORD = $signing.keyPassword
    & (Join-Path $JavaHome 'bin/keytool.exe') -genkeypair -noprompt -keystore $keystore -storetype PKCS12 -alias $signing.alias -keyalg RSA -keysize 3072 -validity 10000 -dname 'CN=fufu Android, O=fufu, C=IN' -storepass:env FUFU_ANDROID_STORE_PASSWORD -keypass:env FUFU_ANDROID_KEY_PASSWORD
    if ($LASTEXITCODE -ne 0) { throw 'Could not generate the release signing key.' }
    $signing | ConvertTo-Json | Set-Content -LiteralPath $secretFile
} else {
    $signing = Get-Content -LiteralPath $secretFile -Raw | ConvertFrom-Json
}
$env:FUFU_ANDROID_KEYSTORE = $keystore
$env:FUFU_ANDROID_KEY_ALIAS = $signing.alias
$env:FUFU_ANDROID_STORE_PASSWORD = $signing.storePassword
$env:FUFU_ANDROID_KEY_PASSWORD = $signing.keyPassword

Push-Location $frontendRoot
try {
    $originLiteral = ConvertTo-Json -InputObject $ApiUrl.TrimEnd('/') -Compress
    [IO.File]::WriteAllText($configFile, "export const API_ORIGIN = $originLiteral;`n")
    Push-Location (Join-Path $frontendRoot 'android')
    try {
        & .\gradlew.bat :app:assembleRelease --no-daemon --no-parallel --max-workers=1 '-Pkotlin.compiler.execution.strategy=in-process' '-PreactNativeArchitectures=arm64-v8a,x86_64'
        if ($LASTEXITCODE -ne 0) { throw 'Android release build failed.' }
    } finally { Pop-Location }

    $apk = Join-Path $frontendRoot 'android/app/build/outputs/apk/release/app-release.apk'
    $toolsDir = Get-ChildItem -LiteralPath (Join-Path $AndroidSdk 'build-tools') -Directory | Sort-Object { [version]$_.Name } -Descending | Select-Object -First 1
    & (Join-Path $toolsDir.FullName 'apksigner.bat') verify --verbose --print-certs $apk
    if ($LASTEXITCODE -ne 0) { throw 'APK signature verification failed.' }
    $gradleConfig = Get-Content -LiteralPath (Join-Path $frontendRoot 'android/app/build.gradle') -Raw
    $version = [regex]::Match($gradleConfig, 'versionName "([^"]+)"').Groups[1].Value
    $versionCode = [int][regex]::Match($gradleConfig, 'versionCode (\d+)').Groups[1].Value
    if (!$version -or !$versionCode) { throw 'Could not read Android version from app/build.gradle.' }
    New-Item -ItemType Directory -Path $artifactRoot -Force | Out-Null
    $output = Join-Path $artifactRoot ('fufu-' + $version + '.apk')
    Copy-Item -LiteralPath $apk -Destination $output -Force
    $metadata = @{
        package = 'com.priyanshunitr.fufu'
        version = $version
        versionCode = $versionCode
        apiUrl = $ApiUrl.TrimEnd('/')
        architectures = @('arm64-v8a', 'x86_64')
        sha256 = (Get-FileHash -LiteralPath $output -Algorithm SHA256).Hash.ToLowerInvariant()
        bytes = (Get-Item -LiteralPath $output).Length
    }
    $metadata | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $artifactRoot 'release.json')
    Write-Output "Signed APK: $output"
} finally {
    [IO.File]::WriteAllText($configFile, $originalConfig)
    Pop-Location
    Remove-Item Env:FUFU_ANDROID_STORE_PASSWORD,Env:FUFU_ANDROID_KEY_PASSWORD -ErrorAction SilentlyContinue
}
