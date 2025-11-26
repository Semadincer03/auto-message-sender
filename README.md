# Auto Message Sender System

Automatic message sending system built with Go. This system automatically processes and sends messages from a database at scheduled intervals.(2 messages in every 2 minutes)

## Features

- **Automatic Message Scheduling**: Sends 2 messages every 2 minutes automatically
- **RESTful API**: Complete API for controlling the scheduler and retrieving messages
- **Redis Caching**: Feature for caching sent message metadata
- **Swagger Documentation**: Interactive API documentation
- **PostgreSQL Database**: Reliable message storage
- **Docker Support**: Easy deployment with Docker Compose
- **Graceful Shutdown**: Handles interrupts cleanly
- **Character Limit Validation**: Enforces message content limits
- **Pagination Support**: Efficient retrieval of sent messages

## Architecture

The project follows clean architecture principles with clear separation of concerns:

```
auto-message-sender/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── config/
│   └── config.go                # Configuration management
├── internal/
│   ├── api/
│   │   └── handler.go           # HTTP handlers
│   ├── models/
│   │   └── message.go           # Data models
│   ├── repository/
│   │   └── message_repository.go # Database layer
│   ├── scheduler/
│   │   └── scheduler.go         # Custom scheduler implementation
│   └── service/
│       └── message_service.go   # Business logic
├── docs/                        # Swagger documentation
├── docker-compose.yml
├── Dockerfile
├── .env.example
├── go.mod
└── README.md
```

## Requirements

- Go 1.21 or higher
- PostgreSQL 15+
- Redis 7+
- Docker & Docker Compose (for containerized deployment)

## Quick Start

### Option 1: Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/auto-message-sender.git
   cd auto-message-sender
   ```

2. **Configure environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your webhook URL
   ```

3. **Start all services**
   ```bash
   docker-compose up -d
   ```

4. **Access the application**
   - API: http://localhost:8080
   - Swagger Documentation: http://localhost:8080/swagger/index.html

### Option 2: Local Development

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Setup PostgreSQL and Redis**
   ```bash
   # Using Docker
   docker run -d --name postgres -p 5432:5432 \
     -e POSTGRES_USER=user \
     -e POSTGRES_PASSWORD=password \
     -e POSTGRES_DB=message_db \
     postgres:15-alpine

   docker run -d --name redis -p 6379:6379 redis:7-alpine
   ```

3. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your settings
   ```

4. **Generate Swagger docs**
   ```bash
   swag init -g cmd/api/main.go
   ```

5. **Run the application**
   ```bash
   go run cmd/api/main.go
   ```

## Database Schema

```sql
CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    phone_number VARCHAR(20) NOT NULL,
    content VARCHAR(1000) NOT NULL,
    is_sent BOOLEAN DEFAULT FALSE,
    sent_at TIMESTAMP,
    message_id VARCHAR(100),
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP
);

CREATE INDEX idx_messages_is_sent ON messages(is_sent);
```

## API Endpoints

### Scheduler Control

#### Start Scheduler
```http
POST /api/v1/scheduler/start
```

**Response:**
```json
{
  "message": "Scheduler started successfully",
  "success": true
}
```

#### Stop Scheduler
```http
POST /api/v1/scheduler/stop
```

**Response:**
```json
{
  "message": "Scheduler stopped successfully",
  "success": true
}
```

#### Get Scheduler Status
```http
GET /api/v1/scheduler/status
```

**Response:**
```json
{
  "is_running": true,
  "last_run_time": "2025-01-15T10:30:00Z",
  "messages_sent": 42,
  "next_run_in": "1m30s"
}
```

### Messages

#### Get Sent Messages
```http
GET /api/v1/messages/sent?page=1&page_size=10
```

**Response:**
```json
{
  "messages": [
    {
      "id": 1,
      "phone_number": "+905551111111",
      "content": "Test Message",
      "is_sent": true,
      "sent_at": "2025-01-15T10:28:00Z",
      "message_id": "67f2f8a8-ea58-4ed0-a6f9-ff217df4d849",
      "created_at": "2025-01-15T10:25:00Z",
      "updated_at": "2025-01-15T10:28:00Z"
    }
  ],
  "total": 42,
  "page": 1,
  "page_size": 10
}
```

## Webhook Integration

The system sends messages to the configured webhook with the following format:

**Request:**
```bash
curl --location 'https://webhook.site/c3f13233-1ed4-429e-9649-8133b3b9c9cd' \
--header 'Content-Type: application/json' \
--header 'x-ins-auth-key: INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo' \
--data '{
  "to": "+905551111111",
  "content": "Test Message"
}'
```

**Expected Response (Status Code: 202):**
```json
{
  "message": "Accepted",
  "messageId": "67f2f8a8-ea58-4ed0-a6f9-ff217df4d849"
}
```

### Setting Up Your Own Webhook

1. Go to https://webhook.site
2. Copy your unique URL
3. Configure the response:
   - Status Code: `202`
   - Response Body:
   ```json
   {
     "message": "Accepted",
     "messageId": "{{$randomUUID}}"
   }
   ```
4. Update `WEBHOOK_URL` in your `.env` file

## Adding Messages to Database

You can add messages directly to the database for testing:

```sql
INSERT INTO messages (phone_number, content, is_sent, created_at, updated_at)
VALUES 
  ('+905551111111', 'Test Message 1', false, NOW(), NOW()),
  ('+905552222222', 'Test Message 2', false, NOW(), NOW()),
  ('+905553333333', 'Test Message 3', false, NOW(), NOW()),
  ('+905554444444', 'Test Message 4', false, NOW(), NOW());
```

## Configuration

All configuration is done through environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | `postgres://user:password@localhost:5432/message_db?sslmode=disable` |
| `REDIS_URL` | Redis connection string | `localhost:6379` |
| `REDIS_PASSWORD` | Redis password | `` |
| `SERVER_PORT` | HTTP server port | `8080` |
| `WEBHOOK_URL` | Webhook endpoint for messages | `https://webhook.site/c3f13233-1ed4-429e-9649-8133b3b9c9cd` |
| `AUTH_KEY` | Authentication key for webhook | `INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo` |

## Docker Commands

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f app

# Stop all services
docker-compose down

# Rebuild after code changes
docker-compose up -d --build

# Access PostgreSQL
docker exec -it message_db psql -U user -d message_db

# Access Redis CLI
docker exec -it message_redis redis-cli
```

## Testing the System

1. **Insert test messages**:
   ```bash
   docker exec -it message_db psql -U user -d message_db -c \
     "INSERT INTO messages (phone_number, content, is_sent, created_at, updated_at) \
      VALUES ('+1234567890', 'Test message', false, NOW(), NOW());"
   ```

2. **Check scheduler status**:
   ```bash
   curl http://localhost:8080/api/v1/scheduler/status
   ```

3. **View sent messages**:
   ```bash
   curl http://localhost:8080/api/v1/messages/sent
   ```

4. **Monitor logs**:
   ```bash
   docker-compose logs -f app
   ```

### Redis Caching

When Redis is configured, the system automatically caches:
- Message ID
- Sent timestamp

Cache key format: `sent_message:{message_id}`
Cache TTL: 24 hours

To verify Redis caching:
```bash
docker exec -it message_redis redis-cli
> KEYS sent_message:*
> GET sent_message:msg_1_1705315680
```

## API Documentation

Interactive Swagger documentation is available at:
```
http://localhost:8080/swagger/index.html
```

To regenerate Swagger docs after API changes:
```bash
swag init -g cmd/api/main.go
```

### Database migration issues
- The application auto-migrates on startup
- To manually reset: `docker-compose down -v && docker-compose up -d`

## 👤 Author

[Sema Alparslan]

## 🙏 Acknowledgments

Built with:
- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [go-redis](https://github.com/go-redis/redis)
- [Swagger](https://swagger.io/)