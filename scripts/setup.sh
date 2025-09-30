#!/bin/bash

# Love Notes Setup Script
set -e

echo "🎨 Setting up Love Notes - Gift Card Barcode System"
echo "=================================================="

# Check if required tools are installed
check_dependencies() {
    echo "🔍 Checking dependencies..."
    
    local deps=("node" "npm" "go" "docker" "gcloud")
    local missing_deps=()
    
    for dep in "${deps[@]}"; do
        if ! command -v "$dep" &> /dev/null; then
            missing_deps+=("$dep")
        fi
    done
    
    if [ ${#missing_deps[@]} -ne 0 ]; then
        echo "❌ Missing dependencies: ${missing_deps[*]}"
        echo "Please install the missing dependencies and run this script again."
        exit 1
    fi
    
    echo "✅ All dependencies found"
}

# Setup environment file
setup_env() {
    echo "⚙️ Setting up environment..."
    
    if [ ! -f ".env" ]; then
        if [ -f "env.example" ]; then
            cp env.example .env
            echo "📁 Created .env file from env.example"
            echo "⚠️  Please edit .env file with your actual values"
        else
            echo "❌ env.example not found"
            exit 1
        fi
    else
        echo "📁 .env file already exists"
    fi
}

# Setup frontend
setup_frontend() {
    echo "🎨 Setting up frontend..."
    
    cd frontend
    
    if [ ! -d "node_modules" ]; then
        echo "📦 Installing frontend dependencies..."
        npm install
    else
        echo "📦 Frontend dependencies already installed"
    fi
    
    cd ..
    echo "✅ Frontend setup complete"
}

# Setup backend
setup_backend() {
    echo "⚙️ Setting up backend..."
    
    cd backend
    
    echo "📦 Installing backend dependencies..."
    go mod tidy
    
    cd ..
    echo "✅ Backend setup complete"
}

# Setup Google Cloud
setup_gcloud() {
    echo "☁️ Setting up Google Cloud..."
    
    # Check if user is authenticated
    if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | grep -q .; then
        echo "🔐 Please authenticate with Google Cloud:"
        gcloud auth login
    else
        echo "✅ Already authenticated with Google Cloud"
    fi
    
    # Set project
    echo "📋 Please set your Google Cloud project ID:"
    read -p "Enter your project ID: " PROJECT_ID
    
    if [ -n "$PROJECT_ID" ]; then
        gcloud config set project "$PROJECT_ID"
        echo "✅ Project set to $PROJECT_ID"
        
        # Update .env file
        if [ -f ".env" ]; then
            sed -i.bak "s/GOOGLE_CLOUD_PROJECT=your-project-id/GOOGLE_CLOUD_PROJECT=$PROJECT_ID/g" .env
            rm .env.bak
            echo "📝 Updated .env file with project ID"
        fi
    else
        echo "⚠️  Skipping project setup"
    fi
    
    echo "🔧 Enable required APIs..."
    gcloud services enable firestore.googleapis.com
    gcloud services enable storage.googleapis.com
    gcloud services enable cloudbuild.googleapis.com
    
    echo "✅ Google Cloud setup complete"
}

# Create GCS bucket
create_bucket() {
    echo "🗄️ Setting up Google Cloud Storage..."
    
    read -p "Enter bucket name for media storage (default: love-notes-media): " BUCKET_NAME
    BUCKET_NAME=${BUCKET_NAME:-love-notes-media}
    
    read -p "Enter bucket region (default: us-central1): " BUCKET_REGION
    BUCKET_REGION=${BUCKET_REGION:-us-central1}
    
    # Create bucket if it doesn't exist
    if ! gsutil ls -b gs://"$BUCKET_NAME" &> /dev/null; then
        echo "📦 Creating bucket gs://$BUCKET_NAME..."
        gsutil mb -l "$BUCKET_REGION" gs://"$BUCKET_NAME"
        
        # Set CORS policy
        echo '[{"origin":["*"],"method":["GET","HEAD","PUT","POST","DELETE"],"header":["*"],"maxAgeSeconds":3600}]' > cors.json
        gsutil cors set cors.json gs://"$BUCKET_NAME"
        rm cors.json
        
        echo "✅ Bucket created and configured"
    else
        echo "✅ Bucket gs://$BUCKET_NAME already exists"
    fi
    
    # Update .env file
    if [ -f ".env" ]; then
        sed -i.bak "s/GCS_BUCKET_NAME=love-notes-media/GCS_BUCKET_NAME=$BUCKET_NAME/g" .env
        sed -i.bak "s/GCS_BUCKET_REGION=us-central1/GCS_BUCKET_REGION=$BUCKET_REGION/g" .env
        rm .env.bak
        echo "📝 Updated .env file with bucket configuration"
    fi
}

# Setup Firestore
setup_firestore() {
    echo "🔥 Setting up Firestore..."
    
    echo "📋 Creating Firestore database..."
    echo "Please go to the Firebase Console and create a Firestore database:"
    echo "https://console.firebase.google.com/project/$PROJECT_ID/firestore"
    echo ""
    read -p "Press Enter after creating the Firestore database..."
    
    echo "✅ Firestore setup complete"
}

# Generate service account
create_service_account() {
    echo "🔑 Setting up service account..."
    
    SA_NAME="love-notes-service"
    SA_EMAIL="$SA_NAME@$PROJECT_ID.iam.gserviceaccount.com"
    KEY_FILE="service-account-key.json"
    
    # Create service account
    if ! gcloud iam service-accounts describe "$SA_EMAIL" &> /dev/null; then
        echo "👤 Creating service account..."
        gcloud iam service-accounts create "$SA_NAME" \
            --description="Service account for Love Notes application" \
            --display-name="Love Notes Service Account"
    else
        echo "👤 Service account already exists"
    fi
    
    # Grant necessary roles
    echo "🔐 Granting roles..."
    gcloud projects add-iam-policy-binding "$PROJECT_ID" \
        --member="serviceAccount:$SA_EMAIL" \
        --role="roles/datastore.user"
    
    gcloud projects add-iam-policy-binding "$PROJECT_ID" \
        --member="serviceAccount:$SA_EMAIL" \
        --role="roles/storage.admin"
    
    # Create and download key
    if [ ! -f "$KEY_FILE" ]; then
        echo "🔑 Creating service account key..."
        gcloud iam service-accounts keys create "$KEY_FILE" \
            --iam-account="$SA_EMAIL"
        
        # Update .env file
        if [ -f ".env" ]; then
            sed -i.bak "s|GOOGLE_APPLICATION_CREDENTIALS=path/to/service-account.json|GOOGLE_APPLICATION_CREDENTIALS=$PWD/$KEY_FILE|g" .env
            rm .env.bak
            echo "📝 Updated .env file with service account key path"
        fi
    else
        echo "🔑 Service account key already exists"
    fi
    
    echo "✅ Service account setup complete"
}

# Start development servers
start_dev() {
    echo "🚀 Starting development servers..."
    
    # Start backend
    echo "🔧 Starting backend server..."
    cd backend
    go run main.go &
    BACKEND_PID=$!
    cd ..
    
    # Wait a bit for backend to start
    sleep 3
    
    # Start frontend
    echo "🎨 Starting frontend server..."
    cd frontend
    npm run dev &
    FRONTEND_PID=$!
    cd ..
    
    echo "✅ Development servers started!"
    echo "🌐 Frontend: http://localhost:3000"
    echo "🔧 Backend: http://localhost:8080"
    echo "❤️ Health Check: http://localhost:8080/health"
    echo ""
    echo "Press Ctrl+C to stop both servers"
    
    # Wait for interrupt
    trap "kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; exit" INT
    wait
}

# Main setup function
main() {
    check_dependencies
    setup_env
    setup_frontend
    setup_backend
    
    echo ""
    echo "🤔 Do you want to set up Google Cloud services? (y/n)"
    read -p "This requires a Google Cloud account and project: " setup_cloud
    
    if [[ $setup_cloud =~ ^[Yy]$ ]]; then
        setup_gcloud
        create_bucket
        setup_firestore
        create_service_account
    else
        echo "⚠️  Skipping Google Cloud setup"
        echo "You'll need to manually configure Google Cloud services later"
    fi
    
    echo ""
    echo "🎉 Setup complete!"
    echo ""
    echo "Next steps:"
    echo "1. Edit .env file with your actual configuration values"
    echo "2. Review the README.md for detailed instructions"
    echo "3. Start development with: ./scripts/setup.sh dev"
    echo ""
    echo "🚀 Ready to start development? (y/n)"
    read -p "Start dev servers now? " start_now
    
    if [[ $start_now =~ ^[Yy]$ ]]; then
        start_dev
    fi
}

# Handle script arguments
case "${1:-}" in
    "dev")
        start_dev
        ;;
    "deps")
        check_dependencies
        ;;
    "env")
        setup_env
        ;;
    "frontend")
        setup_frontend
        ;;
    "backend")
        setup_backend
        ;;
    "gcloud")
        setup_gcloud
        create_bucket
        setup_firestore
        create_service_account
        ;;
    *)
        main
        ;;
esac




