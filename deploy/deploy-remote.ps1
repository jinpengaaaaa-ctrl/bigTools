param(
    [string]$HostName = "203.0.113.10",
    [string]$RemoteUser = "ubuntu",
    [string]$KeyPath = "$HOME\.ssh\dujiao_next_server",
    [string]$ShopDomain = "shop.example.com",
    [string]$ApiDomain = "api.example.com",
    [string]$AdminDomain = "admin.example.com",
    [string]$SupplierDomain = "supplier.example.com"
)

$ErrorActionPreference = "Stop"
$Remote = "${RemoteUser}@${HostName}"
$SshOptions = @(
    "-i", $KeyPath,
    "-o", "BatchMode=yes",
    "-o", "IdentitiesOnly=yes",
    "-o", "StrictHostKeyChecking=accept-new"
)

function Invoke-Ssh {
    param([string]$Command)

    & ssh @SshOptions $Remote $Command
    if ($LASTEXITCODE -ne 0) {
        throw "Remote command failed with exit code $LASTEXITCODE"
    }
}

Invoke-Ssh "whoami && sudo docker version --format '{{.Server.Version}}' && sudo docker compose version"
Invoke-Ssh "sudo mkdir -p /opt/bigtools && sudo chown ${RemoteUser}:${RemoteUser} /opt/bigtools"

$Files = @(
    "compose.yaml",
    "Dockerfile.branded",
    "Dockerfile.fullstack",
    "brand_sources.py",
    "bigtools-logo.png",
    "change_admin.py",
    "Caddyfile.ip",
    "Caddyfile.domain",
    "install.sh",
    "backup.sh",
    "update.sh",
    "configure.py",
    "dujiao-next-backup.service",
    "dujiao-next-backup.timer",
    "README.md"
)

foreach ($File in $Files) {
    & scp @SshOptions (Join-Path $PSScriptRoot $File) "${Remote}:/opt/bigtools/$File"
    if ($LASTEXITCODE -ne 0) {
        throw "Upload failed for $File"
    }
}

$Install = "cd /opt/bigtools && sudo SHOP_DOMAIN='$ShopDomain' API_DOMAIN='$ApiDomain' ADMIN_DOMAIN='$AdminDomain' SUPPLIER_DOMAIN='$SupplierDomain' bash install.sh domain"
Invoke-Ssh $Install
Invoke-Ssh "cd /opt/bigtools && sudo BASE_URL='https://$ShopDomain' python3 configure.py"
Invoke-Ssh "cd /opt/bigtools && sudo docker compose ps && sudo test -f runtime/bootstrap-credentials.txt && echo 'Initial credentials are stored at /opt/bigtools/runtime/bootstrap-credentials.txt'"

Write-Host "Storefront: https://$ShopDomain/"
Write-Host "API health: https://$ApiDomain/health"
Write-Host "Admin: https://$AdminDomain/"
Write-Host "Supplier: https://$SupplierDomain/ (reserved, disabled)"
