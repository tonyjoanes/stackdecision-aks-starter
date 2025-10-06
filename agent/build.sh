#!/bin/bash

# Health Reporter Operator Build Script

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
IMAGE_NAME="health-reporter"
TAG="latest"
REGISTRY=""
PUSH=false

# Parse command line arguments
while [[ $# -gt 0 ]]; do
  case $1 in
    -t|--tag)
      TAG="$2"
      shift 2
      ;;
    -r|--registry)
      REGISTRY="$2"
      shift 2
      ;;
    -p|--push)
      PUSH=true
      shift
      ;;
    -h|--help)
      echo "Usage: $0 [OPTIONS]"
      echo "Options:"
      echo "  -t, --tag TAG        Docker image tag (default: latest)"
      echo "  -r, --registry REG   Docker registry (optional)"
      echo "  -p, --push           Push image to registry"
      echo "  -h, --help           Show this help message"
      exit 0
      ;;
    *)
      echo "Unknown option $1"
      exit 1
      ;;
  esac
done

# Build full image name
if [[ -n "$REGISTRY" ]]; then
  FULL_IMAGE_NAME="${REGISTRY}/${IMAGE_NAME}:${TAG}"
else
  FULL_IMAGE_NAME="${IMAGE_NAME}:${TAG}"
fi

echo -e "${YELLOW}Building Health Reporter Operator...${NC}"
echo "Image: $FULL_IMAGE_NAME"

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
  echo -e "${RED}Error: Docker is not running${NC}"
  exit 1
fi

# Generate manifests
echo -e "${YELLOW}Generating manifests...${NC}"
make manifests

# Build the Go binary
echo -e "${YELLOW}Building Go binary...${NC}"
make build

# Build Docker image
echo -e "${YELLOW}Building Docker image...${NC}"
docker build -t "$FULL_IMAGE_NAME" .

echo -e "${GREEN}Build completed successfully!${NC}"
echo "Image: $FULL_IMAGE_NAME"

# Push image if requested
if [[ "$PUSH" == true ]]; then
  if [[ -z "$REGISTRY" ]]; then
    echo -e "${RED}Error: Registry must be specified when pushing image${NC}"
    exit 1
  fi
  
  echo -e "${YELLOW}Pushing image to registry...${NC}"
  docker push "$FULL_IMAGE_NAME"
  echo -e "${GREEN}Image pushed successfully!${NC}"
fi

echo -e "${GREEN}Health Reporter Operator build complete!${NC}"
echo ""
echo "To deploy:"
echo "  make install"
echo "  make deploy IMG=$FULL_IMAGE_NAME"
echo ""
echo "To create a health report:"
echo "  kubectl apply -f config/samples/health_v1_healthreport.yaml"
