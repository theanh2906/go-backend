# Plan: Migration từ NestJS sang Go (Gin Framework)

Dự án này là một backend enterprise phức tạp với nhiều tích hợp: Firebase, MongoDB, Kafka, RabbitMQ, Jenkins, Azure AD, WebSocket/SSE real-time, gRPC, và webhook handlers. Migration yêu cầu tái cấu trúc kiến trúc từ dependency injection của NestJS sang Go patterns, đồng thời duy trì tất cả tính năng hiện tại.

## Steps

### 1. Thiết lập kiến trúc Go/Gin cơ bản

Tạo project structure với Gin router, middleware pipeline (CORS, rate limiting, logging), health checks, và configuration management cho local/prod environments tương tự `src/environments/local.env` và `src/environments/prod.env`.

**Chi tiết:**
- Khởi tạo Go module với dependency management (go.mod)
- Cấu trúc thư mục: `cmd/`, `internal/`, `pkg/`, `config/`, `proto/`
- Setup Gin router với middleware chain
- CORS configuration (wildcard origin như NestJS)
- Rate limiting middleware (10 requests/minute IP-based)
- Structured logging (zerolog hoặc zap)
- Environment-based configuration (viper hoặc godotenv)
- Health check endpoint tương tự `src/health/health.controller.ts`

### 2. Migrate core services và integrations

Implement Go clients cho Firebase Admin SDK, MongoDB (mongo-go-driver), Kafka (sarama/confluent-kafka-go), RabbitMQ (streadway/amqp), Azure AD OAuth (oauth2), Jenkins API, và gRPC (proto definitions) - thay thế các services trong `src/services/`.

**Chi tiết:**

**Firebase Service** (`src/services/firebase.service.ts`):
- Firebase Admin SDK for Go
- Realtime Database operations (CRUD)
- Firebase Storage operations (upload, download, delete, public URLs)
- Authentication verification
- Cloud Messaging (FCM) push notifications
- Base64 secret loading từ `secrets/firebaseConfig.b64` và `secrets/serviceAccountKey.b64`

**MongoDB Service** (`src/services/mongodb.service.ts`):
- mongo-go-driver client
- Connection pooling
- CRUD operations với context timeout
- Query builder với filters, pagination, sorting
- Aggregation pipeline support
- Index management
- Collection statistics
- Bulk operations
- Export/Import JSON functionality

**Kafka Service** (`src/services/kafka.service.ts`):
- Producer client (sarama hoặc confluent-kafka-go)
- Consumer groups
- Topic management (create, delete, list)
- Offset management
- Message serialization/deserialization
- Error handling và retry logic

**Kafka Monitor Service** (`src/services/kafka-monitor.service.ts`):
- Cluster metadata queries (brokers, topics, partitions)
- Consumer group lag monitoring
- Performance metrics (latency, throughput, error rate)
- Alert generation với configurable thresholds
- Real-time SSE event emission (Go channels)

**RabbitMQ Service** (`src/services/rabbitmq-client.service.ts`):
- AMQP client (streadway/amqp)
- Stream queue support với persistence
- Exchange và queue declaration
- Message publishing với acknowledgment
- Consumer prefetch control
- STOMP over WebSocket support (optional - có thể dùng WebSocket proxy)

**Azure Service** (`src/services/azure.service.ts`):
- MSAL equivalent: golang.org/x/oauth2
- PKCE flow implementation
- Microsoft Graph API client
- Calendar operations (read/write)
- Token caching và silent refresh
- Base64 config loading từ `secrets/azureConfig.b64`

**Jenkins Service** (`src/services/jenkins.service.ts`):
- HTTP client cho Jenkins REST API
- Authentication (username/token hoặc API key)
- CSRF crumb handling
- Job listing và details
- Build triggering với parameters
- Build history retrieval
- Console log streaming
- Queue monitoring
- Build cancellation

**gRPC Service** (`src/services/grpc.service.ts`):
- Protocol buffer compilation (protoc)
- gRPC server implementation
- GreeterService và MonitorService từ `proto/` directory
- Service registration

**System Service** (`src/services/system.service.ts`):
- OS information (gopsutil library)
- CPU, memory, disk metrics
- Process execution
- Public IP retrieval
- Uptime tracking

**Migration Service** (`src/services/migration.service.ts`):
- Firebase to MongoDB migration logic
- Batch processing với configurable size
- Progress tracking
- Verification functions
- Rollback capability
- Status reporting

### 3. Implement REST API endpoints

Port tất cả controllers (`src/controllers/`) sang Gin handlers - bao gồm 13 controller groups với ~60+ endpoints (MongoDB CRUD, Jenkins CI/CD, file operations, webhooks, notifications, live-share rooms).

**Chi tiết:**

**Azure Controller** (`src/controllers/azure.controller.ts`):
- `GET /azure/login` - OAuth authorization URL generation
- `GET /azure/callback` - OAuth callback handler
- `POST /azure/silent-login` - Token refresh

**Files Controller** (`src/controllers/files.controller.ts`):
- `POST /files/upload` - Multipart file upload (max 20 files)
- `GET /files/download/:filename` - File download với streaming
- `GET /files/info/:filename` - File metadata
- `POST /files/firebase/upload` - Upload to Firebase Storage
- `POST /files/firebase/folder` - Create folder với .keep placeholder
- `GET /files/firebase/download` - Download từ Firebase Storage
- `DELETE /files/firebase/delete` - Batch file deletion
- MIME type mapping cho 30+ file types

**gRPC Controller** (`src/controllers/grpc.controller.ts`):
- Expose gRPC methods qua HTTP/REST (optional wrapper)
- `POST /grpc/say-hello` - GreeterService.SayHello
- `GET /grpc/system-info` - MonitorService.GetSystemInfo

**Jenkins Controller** (`src/controllers/jenkins.controller.ts`):
- `GET /jenkins/jobs` - List all jobs với status
- `GET /jenkins/jobs/:jobName` - Job details
- `GET /jenkins/jobs/:jobName/history` - Build history
- `POST /jenkins/jobs/:jobName/build` - Trigger build
- `POST /jenkins/jobs/:jobName/build-with-params` - Trigger với parameters
- `GET /jenkins/system-info` - Server information
- `GET /jenkins/queue` - Build queue
- `GET /jenkins/builds/:jobName/:buildNumber/console` - Console output
- `GET /jenkins/builds/:jobName/:buildNumber/stream` - Streaming logs
- `POST /jenkins/builds/:jobName/:buildNumber/cancel` - Cancel build
- `GET /jenkins/health` - Health check

**Kafka Monitor Controller** (`src/controllers/kafka-monitor.controller.ts`):
- `GET /kafka-monitor/status` - Cluster status
- `GET /kafka-monitor/health` - Health check
- `POST /kafka-monitor/report` - Manual report generation
- `GET /kafka-monitor/events` - SSE stream (implement với Go channels)

**Live Share Controller** (`src/controllers/live-share.controller.ts`):
- `POST /live-share/rooms` - Create room
- `POST /live-share/rooms/admin` - Get/create admin room
- `GET /live-share/rooms/:roomId` - Get room data
- `GET /live-share/rooms/:roomId/data` - Get messages + files
- `POST /live-share/rooms/:roomId/messages` - Add message
- `POST /live-share/rooms/:roomId/files` - Upload file
- `DELETE /live-share/rooms/:roomId` - Delete room
- `POST /live-share/rooms/:roomId/clear-history` - Clear history

**Messages Controller** (`src/controllers/messages.controller.ts`):
- `POST /messages/publish` - Publish to Kafka topic

**MongoDB Controller** (`src/controllers/mongodb.controller.ts`):

Collection Operations:
- `GET /mongodb/collections` - List all collections
- `GET /mongodb/collections/:collectionName` - Get collection data
- `POST /mongodb/collections/:collectionName/query` - Query với filters
- `DELETE /mongodb/collections/:collectionName` - Drop collection

Document Operations:
- `GET /mongodb/collections/:collectionName/:id` - Get document
- `POST /mongodb/collections/:collectionName` - Create/upsert document
- `PUT /mongodb/collections/:collectionName/:id` - Update document
- `DELETE /mongodb/collections/:collectionName/:id` - Delete document
- `DELETE /mongodb/collections/:collectionName/batch` - Batch delete

Migration Operations:
- `GET /mongodb/migration/status` - Migration status
- `POST /mongodb/migration/:collectionName` - Migrate collection
- `POST /mongodb/migration/all` - Migrate all
- `GET /mongodb/migration/verify/:collectionName` - Verify migration
- `DELETE /mongodb/migration/rollback/:collectionName` - Rollback

Advanced Operations:
- `POST /mongodb/collections/:collectionName/count` - Count documents
- `GET /mongodb/collections/:collectionName/stats` - Collection stats
- `GET /mongodb/stats` - Database stats
- `POST /mongodb/collections/:collectionName/index` - Create index
- `POST /mongodb/collections/:collectionName/aggregate` - Aggregation
- `GET /mongodb/export/:collectionName` - Export to JSON
- `POST /mongodb/import/:collectionName` - Import from JSON

**Notifications Controller** (`src/controllers/notifications.controller.ts`):
- `POST /notifications/token` - Save FCM token
- `POST /notifications/send` - Send push notification

**Secrets Controller** (`src/controllers/secrets.controller.ts`):
- `GET /secrets/:name` - Get decoded secret từ base64 files

**SSE Controller** (`src/controllers/sse.controller.ts`):
- `GET /sse/monitor-report` - Device monitoring SSE stream
- `GET /sse/build-log` - Jenkins build log SSE stream
- `GET /sse/jenkins-monitoring` - Jenkins monitoring SSE stream
- Implement với Go channels, goroutines, và `Content-Type: text/event-stream`

**Webhook Controller** (`src/controllers/webhook.controller.ts`):
- `POST /webhook/github` - GitHub webhooks (push, PR)
- `POST /webhook/gitlab` - GitLab webhooks (push, MR)
- `POST /webhook/bitbucket` - Bitbucket webhooks (push, PR)
- HMAC signature verification (SHA-256)
- Token-based authentication cho GitLab

**Health Controller** (`src/health/health.controller.ts`):
- `GET /health` - System health (disk, memory, HTTP ping)
- Terminus equivalent: health check aggregator

### 4. Build real-time communication layer

Implement WebSocket server (gorilla/websocket) thay thế `src/app.gateway.ts` Socket.IO với 10+ event handlers, và SSE streams (Go channels) cho Kafka monitoring, Jenkins logs, và device monitoring tại `src/controllers/sse.controller.ts`.

**Chi tiết:**

**WebSocket Gateway** (`src/app.gateway.ts`):

**Inbound Events** (client → server):
- `sync-data` - Data synchronization
- `execute-command` - Remote command execution
- `offer` / `answer` / `ice-candidate` - WebRTC signaling
- `join-room` / `leave-room` - Room management
- `sync-firebase-file` - Firebase file sync trigger

**Outbound Events** (server → client):
- `ready` - Connection established
- `command-response` - Command execution result
- `live-share-message` - Broadcast message to room
- `live-share-file` - Broadcast file upload to room
- `room-deleted` - Room deletion notification
- `history-cleared` - History clear notification
- `user-joined` / `user-left` - Room presence

**Implementation approach**:
- gorilla/websocket cho WebSocket protocol
- Hub pattern cho connection management
- Room-based message broadcasting
- JSON message encoding/decoding
- Heartbeat/ping-pong để detect disconnections
- Graceful shutdown handling

**SSE Streams** (Server-Sent Events):
- Use Go channels để stream data
- `Content-Type: text/event-stream`
- `Cache-Control: no-cache`
- Keep-alive comments mỗi 30s
- Event format: `data: {...}\n\n`
- Auto-reconnect handling client-side
- Multiple concurrent streams support

### 5. Migrate background jobs và monitoring

Implement cron jobs (robfig/cron) cho Firebase backup (hourly) và Kafka monitoring (30s interval) từ `src/services/cronjobs.service.ts`, plus real-time Kafka cluster monitoring system từ `src/services/kafka-monitor.service.ts`.

**Chi tiết:**

**Cron Jobs** (`src/services/cronjobs.service.ts`):

1. **Firebase Database Backup** (Hourly - `0 */1 * * *`):
   - Export tất cả collections từ Firebase Realtime Database
   - Save to `data/backup.json` (volume mount)
   - JSON serialization
   - Error handling và logging
   - Cleanup old backups (optional retention policy)

2. **Firebase Storage Backup** (Hourly - `0 */1 * * *`):
   - List all files từ Firebase Storage
   - Download files to local volume `data/storage/`
   - Track metadata (MD5 hash, size, modified date)
   - Incremental sync (only changed files)
   - Remove local files không còn trên Firebase
   - Parallel downloads với worker pool

3. **Kafka Monitoring** (Every 30 seconds):
   - Goroutine với ticker (30 * time.Second)
   - Cluster health monitoring
   - Metrics collection (lag, throughput, errors)
   - Alert generation
   - SSE broadcast tới connected clients

**Implementation**:
- robfig/cron v3 cho scheduled jobs
- Graceful shutdown (wait for running jobs)
- Panic recovery trong job handlers
- Job execution logging
- Mutex để prevent concurrent executions

**Kafka Monitoring System** (`src/services/kafka-monitor.service.ts`):

**Metrics Collection**:
- Broker information (count, versions)
- Topic metadata (partitions, replicas, ISR)
- Consumer group lag per partition
- Producer/consumer latency
- Throughput (messages/sec, bytes/sec)
- Error rate tracking
- Replication status

**Alert Generation**:
- Configurable thresholds
- Consumer lag > threshold
- Replication factor < threshold
- Error rate > threshold
- Broker down detection
- Alert severity levels (INFO, WARNING, CRITICAL)

**Real-time Broadcasting**:
- SSE stream `/kafka-monitor/events`
- JSON event format
- Auto-refresh interval
- Connected client tracking
- Graceful client disconnect handling

### 6. Handle file operations và security

Implement multipart file uploads, streaming downloads, ZIP creation, Firebase Storage integration từ `src/services/file.service.ts`, cùng rate limiting middleware, webhook signature verification (HMAC), và base64 secret decoding từ `secrets/`.

**Chi tiết:**

**File Service** (`src/services/file.service.ts`):

**Local File Operations**:
- Multipart upload handler (max 20 files, configurable size limit)
- Save to `uploads/` directory
- File validation (extension, MIME type, size)
- Streaming download với `io.Copy`
- Chunked reading (64KB chunks) cho large files
- File info retrieval (os.Stat)
- File deletion với error handling
- ZIP creation từ folders (archive/zip)

**Firebase Storage Operations**:
- Upload với auto-generated public URL
- Folder creation (upload `.keep` placeholder)
- File download/preview (stream response)
- Batch deletion (goroutines với WaitGroup)
- File listing với metadata (name, size, URL, content-type)
- MIME type detection (30+ types)
- Path sanitization

**Utilities**:
- Capacity conversion (bytes → KB/MB/GB/TB)
- Human-readable size formatting
- File extension extraction
- Async file streaming với channels

**Security Implementations**:

**Rate Limiting Middleware**:
- IP-based tracking (sync.Map hoặc cache)
- Token bucket hoặc sliding window algorithm
- 10 requests/minute default
- Custom limits per endpoint (decorator equivalent)
- Rate limit headers (X-RateLimit-*)
- 429 Too Many Requests response

**Webhook Signature Verification**:
- HMAC-SHA256 computation
- Constant-time comparison (crypto/subtle)
- GitHub: `X-Hub-Signature-256` header
- Bitbucket: `X-Hub-Signature` header
- GitLab: Token-based (`X-Gitlab-Token`)
- Request body buffering để verify
- Replay attack prevention (timestamp validation)

**Secret Management**:
- Base64 decoding từ `secrets/` directory
- Lazy loading on first request
- In-memory caching
- File watching để reload secrets (optional)
- Supported secrets:
  - `azureConfig.b64`
  - `firebaseConfig.b64`
  - `serviceAccountKey.b64`

**CORS Configuration**:
- Wildcard origin (`*`) hoặc allowlist
- All HTTP methods
- Custom headers support
- Credentials support (optional)
- Preflight handling (OPTIONS)

**Error Handling**:
- Centralized error middleware
- Structured error responses
- HTTP status code mapping
- Stack trace logging (development only)
- Panic recovery middleware

## Further Considerations

### 1. WebSocket Protocol Compatibility

**Vấn đề**: Socket.IO client apps hiện tại có cần giữ nguyên protocol không?

**Options**:
- **Pure WebSocket (gorilla/websocket)**: Simple, performant, nhưng clients phải migrate
- **Socket.IO compatibility (go-socket.io)**: Maintain backward compatibility, nhưng library ít maintain
- **Dual support**: WebSocket native + Socket.IO adapter - phức tạp nhưng zero-downtime migration

**Recommendation**: Đánh giá số lượng Socket.IO clients hiện tại. Nếu có nhiều mobile/web apps production, consider dual support với deprecation timeline.

### 2. Firebase Admin SDK Limitations

**Vấn đề**: Go Firebase SDK có ít features hơn Node.js version

**Missing/Limited features**:
- Real-time Database listeners (no server-side onValue equivalent)
- Batch operations (batchSet, batchUpdate)
- Transaction support limitations
- Storage advanced features (resumable uploads, signed URLs complexity)

**Workarounds**:
- HTTP REST API fallback cho missing features
- Firebase REST API authentication (service account tokens)
- Implement custom batch operations với goroutines
- Polling thay vì listeners (với configurable interval)

**Recommendation**: Document tất cả Firebase operations hiện tại, verify Go SDK support từng feature. Build abstraction layer để dễ swap implementation.

### 3. Migration Strategy

**Vấn đề**: Làm sao migrate production system không downtime?

**Options**:

**A. Big Bang Cutover**:
- Stop NestJS, deploy Go, start Go
- Pros: Simple, clean break
- Cons: Downtime, high risk, rollback khó

**B. Strangler Fig Pattern**:
- Deploy Go service song song NestJS
- API Gateway (nginx/traefik) route từng endpoint group tới Go
- Migrate dần dần (e.g., files → webhooks → mongodb → jenkins → kafka)
- Pros: Zero downtime, incremental risk, easy rollback
- Cons: Maintain 2 codebases, shared state complexity

**C. Parallel Run với Shadow Traffic**:
- NestJS primary, Go shadow (receive duplicated requests)
- Compare responses, metrics, errors
- Cutover khi confidence cao
- Pros: Thorough testing, low risk
- Cons: Double resource usage, complex setup

**Recommendation**: **Strangler Fig** cho production. Priority order:
1. Health checks + monitoring
2. Read-only endpoints (GET operations)
3. File operations
4. Webhooks
5. Write operations (MongoDB, Kafka)
6. Real-time features (WebSocket, SSE)
7. Complex integrations (Jenkins, Azure)

### 4. Dependencies chưa có Go Equivalent Trực Tiếp

**Vấn đề**: Một số NestJS patterns không có direct Go equivalent

**Challenges & Solutions**:

**A. Socket.IO Event System**:
- Challenge: Event emitters, namespaces, rooms, acknowledgments
- Solution: Custom hub pattern với channels, map-based room management, callback functions

**B. NestJS Interceptors** (`src/interceptors/data-modification.interceptor.ts`):
- Challenge: Transform response before sending, logging, caching
- Solution: Middleware chain sau handler execution, wrapper functions, defer statements

**C. Decorator-based Guards** (`src/guards/rate-limit.guards.ts`):
- Challenge: No decorators trong Go
- Solution: Middleware functions, higher-order functions, context-based metadata

**D. Dependency Injection Container**:
- Challenge: NestJS automatic DI, circular dependency resolution
- Solution: 
  - Wire library (github.com/google/wire) - compile-time DI
  - Uber's dig/fx - runtime DI
  - Manual constructor injection với interface-based design

**E. Module System**:
- Challenge: @Module decorators, imports, providers, exports
- Solution: Package-based organization, explicit initialization trong main.go, factory functions

**F. Caching Abstraction**:
- Challenge: @nestjs/cache-manager với multiple backends
- Solution: Interface-based cache layer, implementations cho in-memory (go-cache), Redis (go-redis), Memcached

**G. Validation & DTOs**:
- Challenge: class-validator decorators, class-transformer
- Solution: Struct tags với validator library (go-playground/validator), binding trong Gin

**Recommendation**: Build abstraction layers cho common patterns (caching, DI, validation). Use interfaces extensively để maintain testability và flexibility.

## Implementation Timeline Estimate

**Phase 1 - Foundation (2-3 weeks)**:
- Setup Go project structure
- Configuration management
- Core middleware (CORS, rate limiting, logging)
- Health checks
- Base error handling

**Phase 2 - Service Layer (4-6 weeks)**:
- Firebase Admin SDK integration
- MongoDB client setup
- Kafka producer/consumer
- RabbitMQ client
- Azure OAuth
- Jenkins API client
- gRPC services

**Phase 3 - REST API (3-4 weeks)**:
- Files controller
- Webhooks controller
- Notifications controller
- Secrets controller
- MongoDB controller
- Jenkins controller
- Live-share controller

**Phase 4 - Real-time Features (3-4 weeks)**:
- WebSocket gateway implementation
- SSE streams
- Room-based broadcasting
- WebRTC signaling support

**Phase 5 - Background Jobs (1-2 weeks)**:
- Cron job scheduler
- Firebase backup jobs
- Kafka monitoring loop

**Phase 6 - Testing & Migration (2-3 weeks)**:
- Unit tests
- Integration tests
- Load testing
- Parallel deployment setup
- Production migration

**Total: 15-22 weeks (3.5-5 months)**

## Testing Strategy

**Unit Tests**:
- Service layer với mocked dependencies
- Utility functions
- Validation logic
- 80%+ coverage target

**Integration Tests**:
- API endpoint testing với httptest
- Database operations với test containers
- Message queue integration
- External service mocking

**Performance Tests**:
- Load testing với k6/vegeta
- WebSocket concurrent connections
- SSE stream stress testing
- Memory profiling (pprof)
- Benchmark Go vs NestJS throughput

**End-to-End Tests**:
- Full user flows
- Real-time features
- File upload/download
- Migration scenarios

## Monitoring & Observability

**Logging**:
- Structured logging (JSON format)
- Log levels (DEBUG, INFO, WARN, ERROR)
- Request/response logging
- Performance metrics

**Metrics** (Prometheus):
- HTTP request duration
- Request count by endpoint
- Error rates
- WebSocket connections
- Message queue lag
- Database query duration

**Tracing** (optional - OpenTelemetry):
- Distributed tracing
- Service dependencies
- Latency breakdown

**Alerting**:
- Health check failures
- High error rates
- Resource exhaustion
- Message queue lag

## Deployment Considerations

**Docker**:
- Multi-stage builds (builder + runtime)
- Alpine base image cho small size
- Non-root user
- Health check directive
- Volume mounts compatibility với existing setup

**Environment Variables**:
- 12-factor app principles
- Separate configs cho local/staging/prod
- Secret management (không commit secrets)
- Environment validation on startup

**CI/CD**:
- Automated tests trong pipeline
- Docker image building
- Deployment to staging
- Blue-green deployment support
- Rollback procedures

**Resource Requirements**:
- Estimate CPU/memory vs NestJS
- Go thường dùng ít memory hơn Node.js
- Faster startup time
- Lower latency

## Risk Mitigation

**High Risk Areas**:
1. **Real-time features**: WebSocket/SSE compatibility
2. **Firebase operations**: SDK limitations
3. **Data consistency**: Migration process
4. **Performance**: Concurrent goroutines management

**Mitigation Strategies**:
- Extensive testing của real-time features
- Build Firebase abstraction layer
- Database migration dry-runs với verification
- Goroutine pool management, leak detection
- Feature flags để rollback specific features
- Comprehensive logging và monitoring

## Success Criteria

✅ All 60+ REST endpoints working với same behavior  
✅ WebSocket real-time features functional  
✅ SSE streams stable với multiple clients  
✅ Background jobs running reliably  
✅ Migration Firebase → MongoDB complete  
✅ Performance equal or better than NestJS  
✅ Zero data loss during migration  
✅ All external integrations working (Jenkins, Azure, Kafka, RabbitMQ)  
✅ 80%+ test coverage  
✅ Production deployment successful với minimal downtime  

## Next Steps

1. **Architecture Review**: Review plan với team, gather feedback
2. **POC Development**: Build small POC với 1-2 controllers để validate approach
3. **Library Selection**: Finalize Go libraries cho each integration
4. **Project Setup**: Initialize Go project với structure
5. **Begin Phase 1**: Start foundation implementation
