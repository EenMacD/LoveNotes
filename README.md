<<<<<<< HEAD
# Love Notes - Gift Card Barcode System MVP

A modern gift card system with barcode scanning, Canva-like card designer, and secure minting process built with Vue.js, Go, and Google Cloud.

## 🎯 Overview

Love Notes is a comprehensive gift card system that allows users to:
1. **Scan barcodes** to access unique card creation sessions
2. **Design beautiful cards** using an intuitive Canva-like editor
3. **Mint finalized cards** that recipients can view and download
4. **Share cards securely** with one-time download functionality
5. **Auto-cleanup** expired content after 30 days

## 🏗️ Architecture

- **Frontend**: Vue.js 3 + Vite + TailwindCSS + Fabric.js
- **Backend**: Go + Gin Framework + Google Cloud SDK
- **Database**: Google Cloud Firestore (NoSQL)
- **Storage**: Google Cloud Storage with lifecycle management
- **Infrastructure**: Docker + Kubernetes + Cloud Endpoints

## 📁 Project Structure

```
love-notes/
├── frontend/              # Vue.js application
│   ├── src/
│   │   ├── components/    # Reusable Vue components
│   │   ├── views/         # Page components
│   │   ├── stores/        # Pinia state management
│   │   ├── utils/         # API client & utilities
│   │   └── style.css      # Global styles
│   ├── Dockerfile
│   └── package.json
├── backend/               # Go microservices
│   ├── internal/
│   │   ├── handlers/      # HTTP handlers
│   │   ├── services/      # Business logic
│   │   ├── database/      # Firestore operations
│   │   ├── storage/       # GCS operations
│   │   ├── middleware/    # HTTP middleware
│   │   ├── models/        # Data models
│   │   └── config/        # Configuration
│   ├── Dockerfile
│   ├── go.mod
│   └── main.go
├── deploy/                # Deployment configurations
│   ├── kubernetes/        # K8s manifests
│   ├── scripts/           # Deployment scripts
│   └── docker-compose.prod.yml
├── scripts/               # Setup and utility scripts
├── docker-compose.yml     # Local development
├── API.md                 # API documentation
└── README.md
```

## 🚀 Quick Start

### Option 1: Automated Setup (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd love-notes

# Run the setup script
./scripts/setup.sh

# Follow the interactive prompts to:
# - Install dependencies
# - Configure Google Cloud
# - Set up environment variables
# - Start development servers
```

### Option 2: Manual Setup

#### Prerequisites

- **Node.js** 18+ and npm
- **Go** 1.21+
- **Docker** and Docker Compose
- **Google Cloud SDK**
- **Google Cloud Project** with billing enabled

#### 1. Environment Setup

```bash
# Copy environment template
cp env.example .env

# Edit .env with your actual values
vim .env
```

#### 2. Google Cloud Setup

```bash
# Authenticate with Google Cloud
gcloud auth login

# Set your project
gcloud config set project YOUR_PROJECT_ID

# Enable required APIs
gcloud services enable firestore.googleapis.com storage.googleapis.com

# Create a service account
gcloud iam service-accounts create love-notes-service
gcloud iam service-accounts keys create service-account-key.json \
  --iam-account=love-notes-service@YOUR_PROJECT_ID.iam.gserviceaccount.com

# Grant permissions
gcloud projects add-iam-policy-binding YOUR_PROJECT_ID \
  --member="serviceAccount:love-notes-service@YOUR_PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/datastore.user"
gcloud projects add-iam-policy-binding YOUR_PROJECT_ID \
  --member="serviceAccount:love-notes-service@YOUR_PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/storage.admin"
```

#### 3. Create Storage Bucket

```bash
# Create GCS bucket for media storage
gsutil mb gs://your-bucket-name

# Set CORS policy
echo '[{"origin":["*"],"method":["GET","HEAD","PUT","POST","DELETE"],"header":["*"],"maxAgeSeconds":3600}]' > cors.json
gsutil cors set cors.json gs://your-bucket-name
```

#### 4. Development Servers

```bash
# Terminal 1: Backend
cd backend
go mod tidy
go run main.go

# Terminal 2: Frontend  
cd frontend
npm install
npm run dev
```

### Option 3: Docker Development

```bash
# Start all services with Docker Compose
docker-compose up --build

# Access the application
# Frontend: http://localhost:3000
# Backend: http://localhost:8080
```

## ✨ Features

### 🎨 Card Designer
- **Drag & drop interface** powered by Fabric.js
- **Text elements** with custom fonts, colors, and styles
- **Image uploads** with automatic cloud storage
- **Shape elements** (rectangles, circles)
- **Background customization** (colors, gradients)
- **Layer management** with visibility controls
- **Undo/Redo** functionality
- **Real-time preview** and auto-save

### 🔒 Security Features
- **Barcode validation** prevents unauthorized access
- **One-time downloads** limit card distribution
- **Signed URLs** for secure media access
- **JWT authentication** for admin endpoints
- **Rate limiting** prevents API abuse
- **CORS protection** for web security

### 🔄 Lifecycle Management
- **30-day card expiry** with automatic cleanup
- **Media file cleanup** removes unused uploads
- **Database optimization** removes expired records
- **Storage lifecycle rules** manage cloud costs
- **Health monitoring** tracks system status

### 📱 User Experience
- **Mobile-responsive** design works on all devices
- **Progressive loading** for optimal performance
- **Error handling** with user-friendly messages
- **Real-time feedback** during operations
- **Accessibility** features for inclusive design

## 🛠️ API Endpoints

| Category | Method | Endpoint | Description |
|----------|--------|----------|-------------|
| **Health** | GET | `/health` | System health check |
| **Barcode** | GET | `/api/barcode/validate/:code` | Validate barcode |
| **Barcode** | POST | `/api/barcode/mark-used/:code` | Mark barcode as used |
| **Design** | POST | `/api/design` | Create new design |
| **Design** | GET | `/api/design/:id` | Get design by ID |
| **Design** | PUT | `/api/design/:id` | Update design |
| **Design** | DELETE | `/api/design/:id` | Delete design |
| **Media** | POST | `/api/media/upload` | Upload image file |
| **Media** | GET | `/api/media/:id` | Get media info |
| **Media** | DELETE | `/api/media/:id` | Delete media file |
| **Mint** | POST | `/api/mint/:designId` | Mint final card |
| **Mint** | GET | `/api/mint/preview/:designId` | Generate preview |
| **Card** | GET | `/api/card/:barcode` | View minted card |
| **Card** | POST | `/api/card/:barcode/download` | Download card |
| **Card** | GET | `/api/card/:barcode/download-status` | Check download status |

See [API.md](API.md) for complete API documentation.

## 🎯 User Flows

### Creator Journey (Gift Giver)
```
1. Scan barcode → 2. Design card → 3. Add elements → 4. Mint card → 5. Share barcode
```

### Recipient Journey (Gift Receiver)  
```
1. Scan barcode → 2. View card → 3. Download (once) → 4. Keep forever
```

### System Lifecycle
```
1. Card created → 2. 30-day hosting → 3. Auto-cleanup → 4. Barcode preserved
```

## 🔧 Configuration

### Environment Variables

```bash
# Google Cloud Configuration
GOOGLE_CLOUD_PROJECT=your-project-id
GOOGLE_APPLICATION_CREDENTIALS=path/to/service-account.json
GCS_BUCKET_NAME=love-notes-media
GCS_BUCKET_REGION=us-central1

# Application Configuration  
PORT=8080
ENVIRONMENT=development
JWT_SECRET=your-super-secret-jwt-key

# Card Configuration
CARD_EXPIRY_DAYS=30
MAX_DOWNLOADS_PER_CARD=1
MAX_FILE_SIZE=10485760  # 10MB

# Cleanup Configuration
AUTO_CLEANUP_ENABLED=true
CLEANUP_INTERVAL=24  # hours

# Frontend Configuration
VITE_API_BASE_URL=http://localhost:8080
```

### Google Cloud Permissions

Your service account needs these IAM roles:
- `roles/datastore.user` - Firestore database access
- `roles/storage.admin` - Cloud Storage bucket management

## 🚢 Deployment

### Development Deployment

```bash
# Docker Compose
docker-compose -f deploy/docker-compose.prod.yml up -d
```

### Production Deployment (Kubernetes)

```bash
# Use the deployment script
cd deploy/scripts
./deploy.sh

# Or manually apply manifests
kubectl apply -f deploy/kubernetes/
```

### Google Cloud Run (Alternative)

```bash
# Build and deploy backend
gcloud run deploy love-notes-backend \
  --source=./backend \
  --platform=managed \
  --region=us-central1 \
  --allow-unauthenticated

# Build and deploy frontend  
gcloud run deploy love-notes-frontend \
  --source=./frontend \
  --platform=managed \
  --region=us-central1 \
  --allow-unauthenticated
```

## 📊 Monitoring & Observability

### Health Checks
- **Backend Health**: `GET /health`
- **Database**: Firestore connection status
- **Storage**: GCS bucket accessibility
- **Memory Usage**: Go runtime metrics
- **Response Times**: Request duration tracking

### Logging
- **Structured logging** with request IDs
- **Error tracking** with stack traces
- **Performance metrics** for slow queries
- **Security events** for failed authentications

### Metrics (Future)
- Card creation rates
- Download success rates  
- Storage usage trends
- User engagement analytics

## 🧪 Testing

### Backend Tests
```bash
cd backend
go test ./...
go test -race ./...
go test -cover ./...
```

### Frontend Tests
```bash
cd frontend
npm run test
npm run test:e2e
npm run test:coverage
```

### Integration Tests
```bash
# Start test environment
docker-compose -f docker-compose.test.yml up -d

# Run integration tests
./scripts/integration-test.sh
```

## 🔍 Troubleshooting

### Common Issues

**"Barcode not found"**
- Ensure barcodes are pre-generated using admin endpoint
- Check barcode format (XXX-XXX-XXX-XXX)

**"Failed to upload image"**
- Verify GCS bucket exists and is accessible
- Check service account permissions
- Ensure image is under 10MB

**"Design validation failed"**
- Ensure design has at least one element
- Check element structure matches API specification

**"Card has expired"**
- Cards automatically expire after 30 days
- Admin can extend expiry if needed

### Debug Mode

```bash
# Enable debug logging
export ENVIRONMENT=development
export DEBUG=true

# Start with verbose logging
go run main.go --debug
```

### Health Checks

```bash
# Check backend health
curl http://localhost:8080/health

# Check frontend build
curl http://localhost:3000/health

# Check Google Cloud connectivity
gcloud auth list
gsutil ls gs://your-bucket-name
```

## 🤝 Contributing

1. **Fork** the repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Commit** your changes (`git commit -m 'Add amazing feature'`)
4. **Push** to the branch (`git push origin feature/amazing-feature`)
5. **Open** a Pull Request

### Development Guidelines
- Follow Go and Vue.js best practices
- Write tests for new features
- Update documentation for API changes
- Use semantic commit messages

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- **Fabric.js** for the powerful canvas library
- **Vue.js** community for excellent ecosystem
- **Google Cloud** for reliable infrastructure
- **TailwindCSS** for beautiful styling system

---

## 🆘 Support

- **Documentation**: [API.md](API.md)
- **Issues**: [GitHub Issues](https://github.com/your-org/love-notes/issues)
- **Email**: support@love-notes.app
- **Discord**: [Join our community](https://discord.gg/love-notes)

---

**Made with ❤️ for creating beautiful moments**

=======
# LoveNotes
This app will be the future
>>>>>>> a598be3f9beaa466a13904e0a1bb402612417365
