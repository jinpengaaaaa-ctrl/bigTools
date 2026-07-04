param(
  [string]$EnvFile = ".env"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $EnvFile)) {
  throw "Missing $EnvFile. Copy .env.example to .env first."
}

$content = Get-Content $EnvFile
foreach ($key in @("SHOP_DOMAIN", "ADMIN_DOMAIN", "API_DOMAIN", "SUPPLIER_DOMAIN", "REDIS_PASSWORD")) {
  if (-not ($content | Where-Object { $_ -match "^$key=" })) {
    throw "Missing required key: $key"
  }
}

Write-Host "Environment file structure looks OK."
