#!/bin/bash
# deploy.sh - Build and deploy RAG application to AWS
set -e

# Configuration
ENVIRONMENT=${1:-rag-app}
REGION=${AWS_REGION:-us-east-1}
ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)

ECR_BACKEND="${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com/${ENVIRONMENT}-backend"
ECR_FRONTEND="${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com/${ENVIRONMENT}-frontend"

echo "=========================================="
echo "Deploying RAG Application to AWS"
echo "Environment: $ENVIRONMENT"
echo "Region: $REGION"
echo "Account: $ACCOUNT_ID"
echo "=========================================="

# Login to ECR
echo "Logging into ECR..."
aws ecr get-login-password --region "$REGION" | \
    docker login --username AWS --password-stdin "${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com"

# Create ECR repositories if they don't exist
echo "Creating ECR repositories..."
aws ecr describe-repositories --repository-names "${ENVIRONMENT}-backend" 2>/dev/null || \
    aws ecr create-repository --repository-name "${ENVIRONMENT}-backend" --image-scanning-configuration scanOnPush=true

aws ecr describe-repositories --repository-names "${ENVIRONMENT}-frontend" 2>/dev/null || \
    aws ecr create-repository --repository-name "${ENVIRONMENT}-frontend" --image-scanning-configuration scanOnPush=true

# Build and push backend
echo "Building backend..."
cd ../backend
docker build --platform linux/amd64 -t "${ECR_BACKEND}:latest" .
docker push "${ECR_BACKEND}:latest"

# Build and push frontend
echo "Building frontend..."
cd ../frontend
docker build --platform linux/amd64 -t "${ECR_FRONTEND}:latest" .
docker push "${ECR_FRONTEND}:latest"

# Get image digests
BACKEND_DIGEST=$(docker inspect --format='{{index .RepoDigests 0}}' "${ECR_BACKEND}:latest")
FRONTEND_DIGEST=$(docker inspect --format='{{index .RepoDigests 0}}' "${ECR_FRONTEND}:latest")

echo "Backend image: $BACKEND_DIGEST"
echo "Frontend image: $FRONTEND_DIGEST"

# Update ECS services
echo "Updating ECS services..."
cd ../aws/scripts

CLUSTER="${ENVIRONMENT}-cluster"

# Force new deployment
aws ecs update-service \
    --cluster "$CLUSTER" \
    --service "${ENVIRONMENT}-backend" \
    --force-new-deployment \
    --region "$REGION"

aws ecs update-service \
    --cluster "$CLUSTER" \
    --service "${ENVIRONMENT}-frontend" \
    --force-new-deployment \
    --region "$REGION"

echo "=========================================="
echo "Deployment initiated!"
echo "Monitor progress in ECS console or with:"
echo "  aws ecs describe-services --cluster $CLUSTER --services ${ENVIRONMENT}-backend ${ENVIRONMENT}-frontend"
echo "=========================================="
