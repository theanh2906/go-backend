# Go Backend - NestJS to Gin Migration

Enterprise-grade Go backend built with Gin framework, migrated from NestJS. Includes comprehensive integrations with Firebase, MongoDB, Kafka, RabbitMQ, Azure AD, Jenkins, WebSocket/SSE real-time communication, and more.

## Features

### Core Services
- ✅ **Firebase Admin SDK** - Authentication, Realtime Database, Cloud Messaging, Storage
- ✅ **MongoDB** - Full CRUD operations, aggregations, migration tools
- ✅ **Kafka** - Message publishing, topic management, cluster monitoring
- ✅ **RabbitMQ** - AMQP messaging, queue management
- ✅ **Azure AD OAuth** - PKCE flow, Microsoft Graph API integration
- ✅ **Jenkins CI/CD** - Job management, build triggering, console streaming
- ✅ **System Monitoring** - CPU, memory, disk usage, uptime tracking

### API Endpoints
- 🔐 **Azure OAuth** - Login, callback, silent refresh
- 📁 **File Management** - Upload/download, Firebase Storage integration
- 🔧 **Jenkins Integration** - 11 endpoints for complete CI/CD control
- 📊 **Kafka Monitoring** - Real-time cluster health with SSE streams
- 💬 **Live Share** - Real-time collaboration rooms with WebSocket
- 📨 **Messaging** - Kafka message publishing
- 🗄️ **MongoDB CRUD** - 20+ endpoints including migration tools
- 🔔 **Push Notifications** - FCM token management and sending
- 🔒 **Secrets Management** - Base64-encoded secret retrieval
- 📡 **SSE Streams** - Real-time monitoring and log streaming
- 🪝 **Webhooks** - GitHub, GitLab, Bitbucket with HMAC verification

### Real-time Communication
- 🌐 **WebSocket Gateway** - Room-based messaging, WebRTC signaling support
- 📺 **Server-Sent Events** - Kafka monitoring, Jenkins builds, device monitoring

### Background Jobs
- ⏰ **Cron Jobs** - Hourly Firebase backups, Kafka monitoring (30s interval)
- 🔄 **Migration Service** - Firebase → MongoDB data migration with verification

## Architecture

```
go-backend/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go               # Configuration management
│   ├── controllers/                # HTTP request handlers
│   │   ├── azure.go
│   │   ├── files.go
│   │   ├── health.go
│   │   ├── jenkins.go
│   │   ├── kafka_monitor.go
│   │   ├── liveshare.go
│   │   ├── messages.go
│   │   ├── mongodb.go
│   │   ├── notifications.go
│   │   ├── secrets.go
│   │   ├── sse.go
│   │   └── webhook.go
│   ├── middleware/                 # HTTP middleware
│   │   ├── cors.go
│   │   ├── logger.go
│   │   ├── ratelimit.go
│   │   └── recovery.go
│   ├── router/
│   │   └── router.go               # Route definitions
│   ├── services/                   # Business logic layer
│   │   ├── azure.go
│   │   ├── container.go
│   │   ├── cronjobs.go
│   │   ├── file.go
│   │   ├── firebase.go
│   │   ├── jenkins.go
│   │   ├── kafka.go
│   │   ├── kafka_monitor.go
│   │   ├── migration.go
│   │   ├── mongodb.go
│   │   ├── rabbitmq.go
│   │   ├── secrets.go
│   │   └── system.go
│   └── websocket/                  # WebSocket infrastructure
│       ├── client.go
│       ├── hub.go
│       └── websocket.go
├── pkg/
│   └── logger/                     # Structured logging
│       └── logger.go
├── config/                         # Configuration files
├── proto/                          # gRPC protocol buffers
├── secrets/                        # Base64-encoded secrets (gitignored)
├── uploads/                        # File upload directory
├── data/                           # Backup and data storage
├── .env.local                      # Local environment variables
├── .env.production                 # Production environment variables
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Prerequisites

- Go 1.21+
- MongoDB 6.0+
- Kafka 3.0+ (optional)
- RabbitMQ 3.12+ (optional)
- Redis 7.0+ (optional, for caching)

## Installation

### 1. Clone the repository
```bash
git clone <repository-url>
cd go-backend
```

### 2. Install dependencies
```bash
go mod download
```

### 3. Setup environment
```bash
cp .env.local .env
# Edit .env with your configuration
```

### 4. Create secrets directory
```bash
mkdir -p secrets uploads data/storage
```

### 5. Add Firebase credentials
```bash
# Base64 encode your Firebase credentials
base64 -i serviceAccountKey.json > secrets/serviceAccountKey.b64
base64 -i firebaseConfig.json > secrets/firebaseConfig.b64
base64 -i azureConfig.json > secrets/azureConfig.b64
```

## Running

### Development
```bash
go run cmd/server/main.go
```

### Production Build
```bash
go build -o bin/server cmd/server/main.go
./bin/server
```

### Docker
```bash
docker build -t go-backend .
docker run -p 3000:3000 --env-file .env go-backend
```

### Docker Compose
```bash
docker-compose up
```

## API Documentation

### Health Check
```http
GET /health
```

### Azure OAuth
```http
GET  /azure/login
GET  /azure/callback?code={code}&state={state}
POST /azure/silent-login
```

### File Operations
```http
POST   /files/upload
GET    /files/download/:filename
GET    /files/info/:filename
POST   /files/firebase/upload
POST   /files/firebase/folder
GET    /files/firebase/download
DELETE /files/firebase/delete
```

### Jenkins
```http
GET  /jenkins/jobs
GET  /jenkins/jobs/:jobName
POST /jenkins/jobs/:jobName/build
GET  /jenkins/builds/:jobName/:buildNumber/console
POST /jenkins/builds/:jobName/:buildNumber/cancel
```

### MongoDB
```http
GET    /mongodb/collections
GET    /mongodb/collections/:collectionName
POST   /mongodb/collections/:collectionName/query
POST   /mongodb/collections/:collectionName
PUT    /mongodb/collections/:collectionName/:id
DELETE /mongodb/collections/:collectionName/:id
POST   /mongodb/migration/:collectionName
GET    /mongodb/migration/status
```

### WebSocket
```javascript
const ws = new WebSocket('ws://localhost:3000/ws?userId=user123');

// Join room
ws.send(JSON.stringify({
  type: 'join-room',
  data: 'room-id'
}));

// Send message
ws.send(JSON.stringify({
  type: 'sync-data',
  data: { key: 'value' }
}));
```

### SSE Streams
```javascript
const eventSource = new EventSource('http://localhost:3000/sse/monitor-report');

eventSource.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Received:', data);
};
```

## Configuration

### Environment Variables

See `.env.local` and `.env.production` for all available configuration options.

Key variables:
- `MONGODB_URI` - MongoDB connection string
- `KAFKA_BROKERS` - Kafka broker addresses
- `FIREBASE_PROJECT_ID` - Firebase project ID
- `JENKINS_URL` - Jenkins server URL
- `RATE_LIMIT_REQUESTS_PER_MINUTE` - API rate limiting

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/services/...

# Benchmark tests
go test -bench=. ./...
```

## Migration from NestJS

This project maintains feature parity with the original NestJS backend. Key differences:

| Feature | NestJS | Go/Gin |
|---------|--------|---------|
| DI Container | @Injectable | Manual/Wire |
| Decorators | @Controller, @Get | Gin routes |
| Middleware | @UseGuards | Gin middleware |
| WebSocket | Socket.IO | gorilla/websocket |
| Async/Await | Promises | Goroutines/Channels |
| Config | @nestjs/config | Viper |

## Performance

Expected improvements over NestJS:
- 🚀 3-5x lower latency
- 💾 50-70% lower memory usage
- ⚡ 2-3x higher throughput
- 🏃 Faster startup time

## Monitoring

Built-in monitoring endpoints:
- `/health` - Service health check
- `/jenkins/health` - Jenkins connectivity
- `/kafka-monitor/health` - Kafka cluster health
- `/sse/monitor-report` - Real-time device monitoring

## Security

- ✅ HMAC webhook signature verification
- ✅ Rate limiting (IP-based)
- ✅ CORS configuration
- ✅ Base64 secret management
- ✅ OAuth 2.0 PKCE flow
- ✅ Panic recovery middleware
- ✅ Request validation

## Deployment

### Docker
```dockerfile
# Provided Dockerfile uses multi-stage builds
docker build -t go-backend .
docker push your-registry/go-backend:latest
```

### Kubernetes
```bash
# Create ConfigMap from .env
kubectl create configmap go-backend-config --from-env-file=.env.production

# Create Secret for sensitive data
kubectl create secret generic go-backend-secrets \
  --from-file=serviceAccountKey.b64=secrets/serviceAccountKey.b64

# Apply deployment
kubectl apply -f k8s/deployment.yaml
```

## Troubleshooting

### MongoDB connection issues
```bash
# Check MongoDB is running
docker ps | grep mongo

# Test connection
mongosh mongodb://localhost:27017
```

### Kafka connection issues
```bash
# Check Kafka is running
docker ps | grep kafka

# List topics
kafka-topics.sh --list --bootstrap-server localhost:9092
```

### WebSocket not connecting
- Check firewall allows WebSocket connections
- Verify CORS settings in config
- Ensure reverse proxy (nginx/traefik) passes WebSocket upgrade headers

## Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## License

MIT License - see LICENSE file for details

## Support

For issues and questions:
- 🐛 Bug reports: GitHub Issues
- 💬 Discussions: GitHub Discussions
- 📧 Email: support@example.com

## Roadmap

- [ ] gRPC service implementation
- [ ] Redis caching layer
- [ ] GraphQL API support
- [ ] OpenTelemetry distributed tracing
- [ ] Prometheus metrics exporter
- [ ] Kubernetes Helm charts
- [ ] API documentation with Swagger/OpenAPI
- [ ] End-to-end tests with Testcontainers
- [ ] Performance benchmarks vs NestJS
