#!/bin/bash
# Verification script for Ambient Orb API project

echo "=== Ambient Orb API Project Verification ==="
echo ""

echo "1. Checking Go files..."
go_files=$(find . -name "*.go" -type f | wc -l)
echo "   Found $go_files Go source files"

echo ""
echo "2. Checking LSL scripts..."
lsl_files=$(find lsl/ambient-orb -name "*.lsl" -type f | wc -l)
echo "   Found $lsl_files LSL scripts (expected: 20)"

echo ""
echo "3. Checking configuration files..."
[ -f "Dockerfile" ] && echo "   ✓ Dockerfile"
[ -f "docker-compose.yml" ] && echo "   ✓ docker-compose.yml"
[ -f "Makefile" ] && echo "   ✓ Makefile"
[ -f ".env.example" ] && echo "   ✓ .env.example"
[ -f "go.mod" ] && echo "   ✓ go.mod"
[ -f ".gitignore" ] && echo "   ✓ .gitignore"

echo ""
echo "4. Checking documentation..."
[ -f "README.md" ] && echo "   ✓ README.md"
[ -f "QUICKSTART.md" ] && echo "   ✓ QUICKSTART.md"
[ -f "PROJECT_SUMMARY.md" ] && echo "   ✓ PROJECT_SUMMARY.md"
[ -f "lsl/ambient-orb/README.md" ] && echo "   ✓ lsl/ambient-orb/README.md"

echo ""
echo "5. Checking project structure..."
[ -d "cmd/server" ] && echo "   ✓ cmd/server/"
[ -d "internal/handlers" ] && echo "   ✓ internal/handlers/"
[ -d "internal/models" ] && echo "   ✓ internal/models/"
[ -d "internal/newsapi" ] && echo "   ✓ internal/newsapi/"
[ -d "internal/redis" ] && echo "   ✓ internal/redis/"
[ -d "internal/thresholds" ] && echo "   ✓ internal/thresholds/"
[ -d "pkg/middleware" ] && echo "   ✓ pkg/middleware/"

echo ""
echo "6. Verifying Go module..."
go mod verify && echo "   ✓ All dependencies verified"

echo ""
echo "=== Verification Complete ==="
