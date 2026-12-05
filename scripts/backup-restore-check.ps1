param([string]$Database = 'fufu', [string]$DatabaseUser = 'fufu')
$ErrorActionPreference = 'Stop'
if ($Database -notmatch '^[a-zA-Z][a-zA-Z0-9_]*$' -or $DatabaseUser -notmatch '^[a-zA-Z][a-zA-Z0-9_]*$') { throw 'Use simple PostgreSQL identifiers.' }
$taskRoot = Split-Path -Parent $PSScriptRoot
Push-Location $taskRoot
function Invoke-DockerChecked {
    & docker @args
    if ($LASTEXITCODE -ne 0) { throw "Docker operation failed ($LASTEXITCODE)." }
}
$suffix = [guid]::NewGuid().ToString('N')
$restoreDatabase = "fufu_restore_${suffix}_test"
$archiveName = "fufu-$suffix.dump"
$archivePath = Join-Path $taskRoot "backend/.local/backups/$archiveName"
$created = $false
try {
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $archivePath) | Out-Null
    $countsQuery = "SELECT (SELECT count(*) FROM users)||','||(SELECT count(*) FROM posts)||','||(SELECT count(*) FROM messages)||','||(SELECT count(*) FROM schema_migrations)"
    # A transaction-consistent archive; run during a quiet local test window for count comparison.
    $before = Invoke-DockerChecked compose exec -T postgres psql -U $DatabaseUser -d $Database -At -c $countsQuery
    Invoke-DockerChecked compose exec -T postgres pg_dump -U $DatabaseUser -d $Database -Fc -f "/tmp/$archiveName"
    Invoke-DockerChecked compose cp "postgres:/tmp/$archiveName" $archivePath
    Invoke-DockerChecked compose exec -T postgres createdb -U $DatabaseUser $restoreDatabase
    $created = $true
    Invoke-DockerChecked compose exec -T postgres pg_restore -U $DatabaseUser -d $restoreDatabase --no-owner --exit-on-error "/tmp/$archiveName"
    $after = Invoke-DockerChecked compose exec -T postgres psql -U $DatabaseUser -d $restoreDatabase -At -c $countsQuery
    if ($before.Trim() -ne $after.Trim()) { throw 'Restored counts differ. Check for writes during the snapshot and inspect the archive.' }
    Write-Output "Restore verified: users, posts, messages and migration counts agree. Archive: $archivePath"
} finally {
    # Only this script's freshly created disposable database can be dropped.
    if ($created -and $restoreDatabase -match '^fufu_restore_[a-f0-9]{32}_test$') {
        Invoke-DockerChecked compose exec -T postgres dropdb -U $DatabaseUser $restoreDatabase
    }
    Pop-Location
}
