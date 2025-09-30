#!/bin/bash

# Love Notes Deployment Script
set -e

# Configuration
NAMESPACE="love-notes"
DOCKER_REGISTRY="gcr.io"
PROJECT_ID="${GOOGLE_CLOUD_PROJECT:-love-notes-prod}"
VERSION="${VERSION:-latest}"

echo "🚀 Starting deployment for Love Notes..."
echo "Project: $PROJECT_ID"
echo "Version: $VERSION"
echo "Namespace: $NAMESPACE"

# Check if required environment variables are set
check_env_vars() {
    local required_vars=("GOOGLE_CLOUD_PROJECT" "GCS_BUCKET_NAME" "JWT_SECRET")
    for var in "${required_vars[@]}"; do
        if [[ -z "${!var}" ]]; then
            echo "❌ Error: Required environment variable $var is not set"
            exit 1
        fi
    done
    echo "✅ Environment variables checked"
}

# Build and push Docker images
build_and_push() {
    echo "🔨 Building Docker images..."
    
    # Build backend
    echo "Building backend..."
    docker build -t "$DOCKER_REGISTRY/$PROJECT_ID/love-notes-backend:$VERSION" ./backend
    docker push "$DOCKER_REGISTRY/$PROJECT_ID/love-notes-backend:$VERSION"
    
    # Build frontend
    echo "Building frontend..."
    docker build -t "$DOCKER_REGISTRY/$PROJECT_ID/love-notes-frontend:$VERSION" ./frontend
    docker push "$DOCKER_REGISTRY/$PROJECT_ID/love-notes-frontend:$VERSION"
    
    echo "✅ Docker images built and pushed"
}

# Apply Kubernetes configurations
apply_k8s_configs() {
    echo "🔧 Applying Kubernetes configurations..."
    
    # Create namespace if it doesn't exist
    kubectl create namespace $NAMESPACE --dry-run=client -o yaml | kubectl apply -f -
    
    # Apply configurations in order
    kubectl apply -f deploy/kubernetes/configmap.yaml
    
    # Create secrets (these should be set up manually for security)
    echo "⚠️  Please ensure secrets are created manually:"
    echo "kubectl create secret generic love-notes-secrets \\"
    echo "  --from-literal=google-cloud-project=$GOOGLE_CLOUD_PROJECT \\"
    echo "  --from-literal=gcs-bucket-name=$GCS_BUCKET_NAME \\"
    echo "  --from-literal=jwt-secret=$JWT_SECRET \\"
    echo "  -n $NAMESPACE"
    
    echo "kubectl create secret generic google-cloud-key \\"
    echo "  --from-file=key.json=path/to/service-account.json \\"
    echo "  -n $NAMESPACE"
    
    # Update image tags in deployment files
    sed -i.bak "s|love-notes/backend:latest|$DOCKER_REGISTRY/$PROJECT_ID/love-notes-backend:$VERSION|g" deploy/kubernetes/backend-deployment.yaml
    sed -i.bak "s|love-notes/frontend:latest|$DOCKER_REGISTRY/$PROJECT_ID/love-notes-frontend:$VERSION|g" deploy/kubernetes/frontend-deployment.yaml
    
    # Apply deployments
    kubectl apply -f deploy/kubernetes/backend-deployment.yaml
    kubectl apply -f deploy/kubernetes/frontend-deployment.yaml
    kubectl apply -f deploy/kubernetes/ingress.yaml
    
    # Restore original files
    mv deploy/kubernetes/backend-deployment.yaml.bak deploy/kubernetes/backend-deployment.yaml
    mv deploy/kubernetes/frontend-deployment.yaml.bak deploy/kubernetes/frontend-deployment.yaml
    
    echo "✅ Kubernetes configurations applied"
}

# Wait for deployments to be ready
wait_for_deployments() {
    echo "⏳ Waiting for deployments to be ready..."
    
    kubectl wait --for=condition=available --timeout=300s deployment/love-notes-backend -n $NAMESPACE
    kubectl wait --for=condition=available --timeout=300s deployment/love-notes-frontend -n $NAMESPACE
    
    echo "✅ Deployments are ready"
}

# Show deployment status
show_status() {
    echo "📊 Deployment Status:"
    kubectl get pods -n $NAMESPACE
    kubectl get services -n $NAMESPACE
    kubectl get ingress -n $NAMESPACE
    
    echo ""
    echo "🌐 Application URLs:"
    echo "Frontend: https://love-notes.app"
    echo "Backend API: https://api.love-notes.app"
    echo "Health Check: https://api.love-notes.app/health"
}

# Setup Google Cloud Storage bucket lifecycle
setup_gcs_lifecycle() {
    echo "🗄️ Setting up GCS bucket lifecycle..."
    
    cat > lifecycle.json << EOF
{
  "rule": [
    {
      "action": {"type": "Delete"},
      "condition": {"age": 35}
    },
    {
      "action": {"type": "Delete"},
      "condition": {
        "matchesPrefix": ["temp/"],
        "age": 1
      }
    }
  ]
}
EOF
    
    gsutil lifecycle set lifecycle.json gs://$GCS_BUCKET_NAME
    rm lifecycle.json
    
    echo "✅ GCS lifecycle rules configured"
}

# Main deployment function
main() {
    echo "Starting deployment process..."
    
    check_env_vars
    
    if [[ "${SKIP_BUILD:-false}" != "true" ]]; then
        build_and_push
    else
        echo "⏭️ Skipping build (SKIP_BUILD=true)"
    fi
    
    apply_k8s_configs
    wait_for_deployments
    
    if [[ "${SETUP_GCS:-true}" == "true" ]]; then
        setup_gcs_lifecycle
    fi
    
    show_status
    
    echo ""
    echo "🎉 Deployment completed successfully!"
    echo "🔍 Monitor logs with: kubectl logs -f deployment/love-notes-backend -n $NAMESPACE"
}

# Handle script arguments
case "${1:-}" in
    "build")
        check_env_vars
        build_and_push
        ;;
    "deploy")
        check_env_vars
        apply_k8s_configs
        wait_for_deployments
        show_status
        ;;
    "status")
        show_status
        ;;
    "logs")
        kubectl logs -f deployment/love-notes-backend -n $NAMESPACE
        ;;
    *)
        main
        ;;
esac




