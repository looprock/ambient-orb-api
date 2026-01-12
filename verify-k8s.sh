#!/bin/bash
# Verify Kubernetes configuration completeness

echo "=== Kubernetes Configuration Verification ==="
echo ""

echo "1. Base Manifests:"
for file in namespace secrets configmap redis-statefulset redis-service api-deployment api-service ingress hpa pdb networkpolicy; do
  if [ -f "k8s/base/${file}.yaml" ]; then
    echo "   ✓ ${file}.yaml"
  else
    echo "   ✗ ${file}.yaml MISSING"
  fi
done

echo ""
echo "2. Kustomize Files:"
[ -f "k8s/base/kustomization.yaml" ] && echo "   ✓ base/kustomization.yaml"
[ -f "k8s/overlays/dev/kustomization.yaml" ] && echo "   ✓ overlays/dev/kustomization.yaml"
[ -f "k8s/overlays/prod/kustomization.yaml" ] && echo "   ✓ overlays/prod/kustomization.yaml"

echo ""
echo "3. Documentation:"
[ -f "k8s/README.md" ] && echo "   ✓ k8s/README.md"
[ -f "KUBERNETES.md" ] && echo "   ✓ KUBERNETES.md"

echo ""
echo "4. Deployment Script:"
[ -f "k8s/deploy.sh" ] && [ -x "k8s/deploy.sh" ] && echo "   ✓ k8s/deploy.sh (executable)"

echo ""
echo "5. Validate Kustomize Build:"
if command -v kubectl &> /dev/null; then
  echo "   Testing kustomize build..."
  kubectl kustomize k8s/base/ > /dev/null 2>&1 && echo "   ✓ Base configuration valid"
  kubectl kustomize k8s/overlays/dev/ > /dev/null 2>&1 && echo "   ✓ Dev overlay valid"
  kubectl kustomize k8s/overlays/prod/ > /dev/null 2>&1 && echo "   ✓ Prod overlay valid"
else
  echo "   ⚠ kubectl not installed, skipping validation"
fi

echo ""
echo "=== Verification Complete ==="
