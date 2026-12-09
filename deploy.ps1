param(
	[ValidateSet("BE", "FE", "Both")]
	[string]$Target = "Both"
)

$ErrorActionPreference = "Stop"

$Region = "ap-south-1"
$Registry = "152088127957.dkr.ecr.ap-south-1.amazonaws.com"
$ImageBE = "$Registry/weathermap/weathermap-backend:latest"
$ImageFE = "$Registry/weathermap/weathermap-frontend:latest"
$Key = "$HOME\Downloads\weathermap-ec2-key-pair.pem"
$HostName = "ec2-user@ec2-3-110-118-146.ap-south-1.compute.amazonaws.com"


if ($Target -in @("BE", "Both")) {
	Write-Host "`nBuilding the backend image..."
	docker build -t weathermap-backend $HOME\Desktop\projects\weathermap\backend

	Write-Host "`nTagging the backend image..."
	docker tag weathermap-backend:latest $ImageBE
}

if ($Target -in @("FE", "Both")) {
	Write-Host "`nBuilding the frontend image..."
	docker build -t weathermap-frontend $HOME\Desktop\projects\weathermap\frontend

	Write-Host "`nTagging the frontend image..."
	docker tag weathermap-frontend:latest $ImageFE
}

Write-Host "`nLocal public IP = "
curl.exe https://checkip.amazonaws.com

Write-Host "`nLogging in to ECR locally..."
aws ecr get-login-password `
    --region $Region `
    --profile weathermap |
    docker login `
        --username AWS `
        --password-stdin $Registry

Write-Host "`nPushing image to ECR..."
if ($Target -in @("BE", "Both")) {
	docker push $ImageBE
}
if ($Target -in @("FE", "Both")) {
	docker push $ImageFE
}

$RemotePullCommands = @()
if ($Target -in @("BE", "Both")) {
	$RemotePullCommands += 'printf "\nPulling the latest backend image...\n"'
	$RemotePullCommands += "docker pull $ImageBE"
}
if ($Target -in @("FE", "Both")) {
	$RemotePullCommands += 'printf "\nPulling the latest frontend image...\n"'
	$RemotePullCommands += "docker pull $ImageFE"
}
$RemotePullCommands = $RemotePullCommands -join "`n"

Write-Host "`nDeploying to EC2..."
$RemoteScript = @"

printf "\nAuthenticating Docker with Amazon ECR...\n"
aws ecr get-login-password --region $Region |
    docker login --username AWS --password-stdin $Registry

$RemotePullCommands

printf "\nStopping the existing containers...\n"
docker compose down

printf "\nStarting the updated containers...\n"
docker compose --env-file ./.env.stg up --no-build -d

printf "\nDeployment commands completed.\n"
"@

# Convert Windows CRLF line endings to Unix LF before sending to Bash.
$RemoteScript = $RemoteScript -replace "`r`n", "`n"
$RemoteScript | ssh -i $Key $HostName "bash -s"

Write-Host "`nDeployment complete."
