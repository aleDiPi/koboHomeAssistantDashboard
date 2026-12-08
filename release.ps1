# Builds a new version, signs it and (with -Publish) uploads it as a GitHub
# release, from where the Kobo picks it up over Wi-Fi.
param([switch]$Publish, [string]$Notes = 'Aggiornamento della dashboard')
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$local = Join-Path $PSScriptRoot '.tools\go\bin\go.exe'
$go = if (Test-Path $local) { $local } else { 'go' }
$env:GOTOOLCHAIN = 'local'

# The Nth release of the day: shown as YYYYMMDD.N, compared as the number
# YYYYMMDDNN. Every release already on GitHub counts, drafts included.
$day = Get-Date -Format 'yyyyMMdd'
$tags = gh release list --limit 200 --json tagName --jq '.[].tagName'
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$last = 0
foreach ($tag in $tags) {
    if ($tag -match "^v$day\.(\d+)$") { $last = [Math]::Max($last, [int]$Matches[1]) }
}
$next = $last + 1
if ($next -gt 99) { throw 'Troppe versioni in un giorno (massimo 99).' }
$version = [int64]$day * 100 + $next
$name = "$day.$next"

& $go test ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$env:GOOS = 'linux'; $env:GOARCH = 'arm'; $env:GOARM = '7'; $env:CGO_ENABLED = '0'
try {
    & $go build -trimpath -ldflags "-s -w -X main.version=$version" -o dist\kobodash ./cmd/kobodash
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:GOARM, Env:CGO_ENABLED
}

& $go run ./tools/release -version $version
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

if ($Publish) {
    # Tag the commit that was built, which must already be on GitHub.
    gh release create "v$name" --target (git rev-parse HEAD) dist\release\kobodash.zip dist\release\kobodash.zip.sig dist\release\version.txt --title "v$name" --notes $Notes --latest
} else {
    Write-Output "Pronta in dist\release (versione $name). Con -Publish la pubblichi su GitHub."
}
