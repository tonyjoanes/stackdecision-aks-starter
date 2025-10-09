#!/bin/bash
# Install Snyk pre-commit hook for local development
# This will run Snyk scans before allowing commits

set -e

HOOK_DIR=".git/hooks"
HOOK_FILE="$HOOK_DIR/pre-commit"

echo "🔧 Installing Snyk pre-commit hook..."

# Check if git directory exists
if [ ! -d ".git" ]; then
    echo "❌ Error: Not in a git repository root"
    exit 1
fi

# Check if Snyk is installed
if ! command -v snyk &> /dev/null; then
    echo "❌ Error: Snyk CLI is not installed"
    echo "Install it with: npm install -g snyk"
    exit 1
fi

# Create hooks directory if it doesn't exist
mkdir -p "$HOOK_DIR"

# Backup existing hook if it exists
if [ -f "$HOOK_FILE" ]; then
    echo "⚠️  Existing pre-commit hook found. Creating backup..."
    cp "$HOOK_FILE" "$HOOK_FILE.backup.$(date +%Y%m%d_%H%M%S)"
fi

# Create the pre-commit hook
cat > "$HOOK_FILE" << 'EOF'
#!/bin/bash
# Snyk pre-commit hook
# Runs Snyk security scans before allowing commits

echo "🔍 Running Snyk security checks..."

# Flag to track if any scan fails
FAILED=0

# Function to run scan and track failures
run_scan() {
    local scan_name=$1
    local scan_command=$2
    
    echo "→ Running $scan_name..."
    if ! eval "$scan_command" > /dev/null 2>&1; then
        echo "  ✗ $scan_name found issues"
        FAILED=1
    else
        echo "  ✓ $scan_name passed"
    fi
}

# Run code scan (only on staged files)
run_scan "Code scan" "snyk code test --severity-threshold=high"

# Run dependency scan if in agent directory or go.mod changed
if git diff --cached --name-only | grep -q "agent/go.mod\|agent/go.sum"; then
    cd agent 2>/dev/null && run_scan "Dependency scan" "snyk test --severity-threshold=high" && cd .. || true
fi

# Run IaC scan if bicep files changed
if git diff --cached --name-only | grep -q "\.bicep$"; then
    run_scan "IaC scan" "snyk iac test templates/bicep/ --severity-threshold=high"
fi

# Check if any scan failed
if [ $FAILED -eq 1 ]; then
    echo ""
    echo "❌ Snyk scans found security issues!"
    echo "   Please fix the issues or use 'git commit --no-verify' to skip checks."
    echo "   Run './scripts/snyk-local-scan.sh' for detailed results."
    exit 1
fi

echo "✅ All Snyk security checks passed!"
exit 0
EOF

# Make the hook executable
chmod +x "$HOOK_FILE"

echo "✅ Pre-commit hook installed successfully!"
echo ""
echo "The hook will run Snyk scans on:"
echo "  • All code (SAST)"
echo "  • Go dependencies (if go.mod/go.sum changed)"
echo "  • Bicep files (if .bicep files changed)"
echo ""
echo "To skip the hook temporarily: git commit --no-verify"
echo "To uninstall: rm .git/hooks/pre-commit"

# Offer to restore backup if it exists
if [ -f "$HOOK_FILE.backup."* ]; then
    echo ""
    echo "Previous hook backed up to: $(ls -t $HOOK_FILE.backup.* | head -1)"
fi

