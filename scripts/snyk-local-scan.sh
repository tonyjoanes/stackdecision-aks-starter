#!/bin/bash
# Local Snyk security scanning script
# Prerequisites: Install Snyk CLI (https://docs.snyk.io/snyk-cli/install-the-snyk-cli)

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "🔍 Snyk Local Security Scan"
echo "============================"

# Check if Snyk is installed
if ! command -v snyk &> /dev/null; then
    echo -e "${RED}Error: Snyk CLI is not installed${NC}"
    echo "Install it with: npm install -g snyk"
    echo "Or visit: https://docs.snyk.io/snyk-cli/install-the-snyk-cli"
    exit 1
fi

# Check if authenticated
if ! snyk auth &> /dev/null; then
    echo -e "${YELLOW}Warning: Not authenticated with Snyk${NC}"
    echo "Run: snyk auth"
    exit 1
fi

echo ""
echo -e "${GREEN}✓ Snyk CLI found and authenticated${NC}"
echo ""

# Function to run scan with error handling
run_scan() {
    local scan_type=$1
    local scan_command=$2
    
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo -e "${YELLOW}Running $scan_type scan...${NC}"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    
    if eval "$scan_command"; then
        echo -e "${GREEN}✓ $scan_type scan completed successfully${NC}"
    else
        echo -e "${RED}✗ $scan_type scan found vulnerabilities${NC}"
    fi
    echo ""
}

# 1. Code Analysis (SAST)
run_scan "Code" "snyk code test --severity-threshold=high"

# 2. Open Source Dependencies (Go modules)
if [ -d "agent" ]; then
    cd agent
    run_scan "Open Source Dependencies" "snyk test --severity-threshold=medium"
    cd ..
else
    echo -e "${YELLOW}Skipping Go dependencies scan - agent directory not found${NC}"
fi

# 3. Infrastructure as Code (Bicep)
if [ -d "templates/bicep" ]; then
    run_scan "Infrastructure as Code" "snyk iac test templates/bicep/ --severity-threshold=medium"
else
    echo -e "${YELLOW}Skipping IaC scan - bicep templates not found${NC}"
fi

# 4. Container scanning (if Docker is available and image built)
if command -v docker &> /dev/null && [ -f "agent/Dockerfile" ]; then
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo -e "${YELLOW}Building Docker image for container scan...${NC}"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    
    cd agent
    if docker build -t health-reporter-agent:local-scan .; then
        cd ..
        run_scan "Container" "snyk container test health-reporter-agent:local-scan --severity-threshold=high"
        
        # Clean up the test image
        docker rmi health-reporter-agent:local-scan > /dev/null 2>&1 || true
    else
        echo -e "${RED}✗ Docker build failed${NC}"
        cd ..
    fi
else
    echo -e "${YELLOW}Skipping container scan - Docker not available or Dockerfile not found${NC}"
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${GREEN}Scan Complete!${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "💡 Tips:"
echo "  • View detailed results at https://app.snyk.io"
echo "  • Run 'snyk monitor' to track this project in Snyk"
echo "  • Use --json flag for machine-readable output"
echo "  • Use --all-projects to scan all Go modules"
echo ""

