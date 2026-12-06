$ErrorActionPreference = "Stop"

$Region = "ap-south-1"
$Registry = "152088127957.dkr.ecr.ap-south-1.amazonaws.com"
$Image = "$Registry/weathermap/weathermap-backend:latest"
$Key = "$HOME\Downloads\weathermap-ec2-key-pair.pem"
$HostName = "ec2-user@ec2-3-110-118-146.ap-south-1.compute.amazonaws.com"


Write-Host "`nBuilding the image..."
docker build -t weathermap-backend $HOME\Desktop\projects\weathermap\backend

Write-Host "`ntagging the image..."
docker tag weathermap-backend:latest $Image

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
docker push $Image

Write-Host "`nDeploying to EC2..."
$RemoteScript = @"

printf "\nAuthenticating Docker with Amazon ECR...\n"
aws ecr get-login-password --region $Region |
    docker login --username AWS --password-stdin $Registry

printf "\nPulling the latest backend image...\n"
docker pull $Image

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
