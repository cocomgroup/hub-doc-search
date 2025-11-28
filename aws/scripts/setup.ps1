# setup.ps1 - Initial AWS infrastructure setup
# Usage: $env:DB_PASSWORD="password"; $env:OPENAI_API_KEY="key"; .\setup.ps1 [environment]

param(
    [string]$Environment = "hub-doc-search"
)

# Configuration
$Region = if ($env:AWS_REGION) { $env:AWS_REGION } else { "us-east-1" }
$StackName = "$Environment-infrastructure"

Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "Setting up RAG Application Infrastructure" -ForegroundColor Cyan
Write-Host "Environment: $Environment" -ForegroundColor Cyan
Write-Host "Region: $Region" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan

# Check for required parameters
if (-not $env:DB_PASSWORD) {
    Write-Host "Error: DB_PASSWORD environment variable is required" -ForegroundColor Red
    Write-Host 'Usage: $env:DB_PASSWORD="password"; $env:OPENAI_API_KEY="key"; .\setup.ps1 [environment]' -ForegroundColor Yellow
    exit 1
}

if (-not $env:OPENAI_API_KEY) {
    Write-Host "Error: OPENAI_API_KEY environment variable is required" -ForegroundColor Red
    exit 1
}

# Get AWS account ID
Write-Host "Getting AWS account ID..." -ForegroundColor Yellow
$AccountId = aws sts get-caller-identity --query Account --output text
if ($LASTEXITCODE -ne 0) {
    Write-Host "Error: Failed to get AWS account ID. Check your AWS CLI configuration." -ForegroundColor Red
    exit 1
}

$EcrBackend = "$AccountId.dkr.ecr.$Region.amazonaws.com/$Environment-backend"
$EcrFrontend = "$AccountId.dkr.ecr.$Region.amazonaws.com/$Environment-frontend"

# Create ECR repositories
Write-Host "Creating ECR repositories..." -ForegroundColor Yellow

# Check and create backend repo (redirect stderr to stdout, then suppress all output)
$null = aws ecr describe-repositories --repository-names "$Environment-backend" --region $Region 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "  Creating backend repository..." -ForegroundColor Gray
    aws ecr create-repository `
        --repository-name "$Environment-backend" `
        --image-scanning-configuration scanOnPush=true `
        --region $Region | Out-Null
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: Failed to create backend ECR repository" -ForegroundColor Red
        exit 1
    }
} else {
    Write-Host "  Backend repository already exists" -ForegroundColor Gray
}

# Check and create frontend repo (redirect stderr to stdout, then suppress all output)
$null = aws ecr describe-repositories --repository-names "$Environment-frontend" --region $Region 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "  Creating frontend repository..." -ForegroundColor Gray
    aws ecr create-repository `
        --repository-name "$Environment-frontend" `
        --image-scanning-configuration scanOnPush=true `
        --region $Region | Out-Null
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: Failed to create frontend ECR repository" -ForegroundColor Red
        exit 1
    }
} else {
    Write-Host "  Frontend repository already exists" -ForegroundColor Gray
}

# Login to ECR
Write-Host "Logging into ECR..." -ForegroundColor Yellow
$ecrPassword = aws ecr get-login-password --region $Region
if ($LASTEXITCODE -ne 0) {
    Write-Host "Error: Failed to get ECR login password" -ForegroundColor Red
    exit 1
}

$ecrPassword | docker login --username AWS --password-stdin "$AccountId.dkr.ecr.$Region.amazonaws.com" 2>&1 | Out-Null
if ($LASTEXITCODE -ne 0) {
    Write-Host "Error: Failed to login to ECR" -ForegroundColor Red
    exit 1
}

# Get script directory and navigate to project root
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent (Split-Path -Parent $ScriptDir)

# Build and push backend
Write-Host "Building and pushing backend..." -ForegroundColor Yellow
Push-Location "$ProjectRoot\backend"
try {
    docker build --platform linux/amd64 -t "${EcrBackend}:latest" .
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: Backend Docker build failed" -ForegroundColor Red
        exit 1
    }
    
    docker push "${EcrBackend}:latest"
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: Backend Docker push failed" -ForegroundColor Red
        exit 1
    }
}
finally {
    Pop-Location
}

# Build and push frontend
Write-Host "Building and pushing frontend..." -ForegroundColor Yellow
Push-Location "$ProjectRoot\frontend"
try {
    docker build --platform linux/amd64 -t "${EcrFrontend}:latest" .
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: Frontend Docker build failed" -ForegroundColor Red
        exit 1
    }
    
    docker push "${EcrFrontend}:latest"
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: Frontend Docker push failed" -ForegroundColor Red
        exit 1
    }
}
finally {
    Pop-Location
}

# Deploy CloudFormation stack
Write-Host "Deploying CloudFormation stack..." -ForegroundColor Yellow
Push-Location "$ProjectRoot\aws\cloudformation"
try {
    aws cloudformation deploy `
        --template-file infrastructure.yaml `
        --stack-name $StackName `
        --parameter-overrides `
            "EnvironmentName=$Environment" `
            "DBPassword=$env:DB_PASSWORD" `
            "OpenAIApiKey=$env:OPENAI_API_KEY" `
            "BackendImageUri=${EcrBackend}:latest" `
            "FrontendImageUri=${EcrFrontend}:latest" `
        --capabilities CAPABILITY_NAMED_IAM `
        --region $Region
    
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: CloudFormation deployment failed" -ForegroundColor Red
        exit 1
    }
}
finally {
    Pop-Location
}

# Wait for stack completion
Write-Host "Waiting for stack to complete..." -ForegroundColor Yellow
$null = aws cloudformation wait stack-create-complete --stack-name $StackName --region $Region 2>&1
if ($LASTEXITCODE -ne 0) {
    $null = aws cloudformation wait stack-update-complete --stack-name $StackName --region $Region 2>&1
}

# Get outputs
Write-Host "Getting stack outputs..." -ForegroundColor Yellow
$AlbDns = aws cloudformation describe-stacks `
    --stack-name $StackName `
    --query "Stacks[0].Outputs[?OutputKey=='LoadBalancerDNS'].OutputValue" `
    --output text `
    --region $Region

$DbEndpoint = aws cloudformation describe-stacks `
    --stack-name $StackName `
    --query "Stacks[0].Outputs[?OutputKey=='DatabaseEndpoint'].OutputValue" `
    --output text `
    --region $Region

Write-Host ""
Write-Host "==========================================" -ForegroundColor Green
Write-Host "Infrastructure deployed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Application URL: http://$AlbDns" -ForegroundColor White
Write-Host "Database Endpoint: $DbEndpoint" -ForegroundColor White
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. Run database migrations:" -ForegroundColor White
Write-Host "   .\migrate.ps1 $Environment" -ForegroundColor Gray
Write-Host ""
Write-Host "2. Access the application at:" -ForegroundColor White
Write-Host "   http://$AlbDns" -ForegroundColor Gray
Write-Host "==========================================" -ForegroundColor Green