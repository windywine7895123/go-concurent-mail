# Go Concurrent Mail System

A high-performance, distributed, and asynchronous email sending pipeline built with Go. This project demonstrates a robust producer-consumer architecture designed to handle large volumes of email requests with rate limiting, retries, and graceful recovery.

## 🚀 Objective

The primary goal of this project is to decouple email generation from the actual sending process. By using Redis as a message broker and a multi-phase worker system, the application ensures that:
- API responses are fast (email requests are queued immediately).
- Email sending is rate-limited to comply with SMTP server constraints.
- System failures are handled gracefully with automatic retries and "stuck" email recovery.
- The infrastructure is observable via distributed tracing (Jaeger).

---

## 🏗️ Project Structure

```text
.
├── database/           # Database initialization and migration (MariaDB/MySQL)
├── handler/            # HTTP handlers (Fiber)
├── models/             # GORM models (User, MailLog)
├── redis/              # Redis client initialization
├── repository/         # Data access layer (Repository pattern)
├── service/            # Business logic layer
├── utils/              # Helper functions (SMTP, logger, etc.)
├── worker/             # Core worker system logic (The Engine)
├── main.go             # Application entry point
├── routes.go           # API route definitions
├── docker-compose.yml  # Infrastructure setup (MariaDB, Redis, Jaeger, MailHog)
└── .env                # Environment configuration
```

---

## ⚙️ Worker System Architecture

The `worker` package is the heart of the system, implementing a **Producer-Consumer** pattern with 4 distinct phases running as concurrent goroutines:

### 1. Phase 1: DB Fetcher (`runDBFetcher`)
*   **Role**: Producer
*   **Operation**: Queries the `mail_logs` table for `pending` emails.
*   **Safety**: Uses `FOR UPDATE SKIP LOCKED` (MySQL/MariaDB) to ensure multiple worker instances don't process the same emails simultaneously.
*   **Transition**: Updates status to `queued` and pushes the data to the Redis List (`email_queue`).

### 2. Phase 2: Redis Consumer (`runRedisConsumer`)
*   **Role**: Bridge / Buffer
*   **Operation**: Uses `BLPOP` to block and wait for new jobs in Redis.
*   **Efficiency**: Decouples Redis networking from the local worker pool, feeding an internal Go channel.

### 3. Phase 3: Email Sender (`runEmailSender`)
*   **Role**: Consumer / Worker Pool
*   **Concurrency**: Uses a configurable worker pool (default: 5).
*   **Features**:
    *   **Rate Limiting**: Enforces a maximum send rate (per second or per interval).
    *   **SMTP Integration**: Sends actual emails via the configured SMTP server.
    *   **Retry Logic**: Failed sends are retried up to 3 times before being marked as `failed`.

### 4. Phase 4: Stuck Email Cleaner (`runStuckEmailCleaner`)
*   **Role**: Maintenance / Recovery
*   **Operation**: Periodically scans for emails stuck in `queued` status for > 5 minutes (indicating a worker crash) and resets them to `pending`.

---

### Worker Configuration

The worker's behavior is controlled by environment variables in `.env`:

| Variable | Default | Description |
| :--- | :--- | :--- |
| `WORKER_POOL_SIZE` | `5` | Number of concurrent email sender goroutines per instance. |
| `MAIL_RATE_LIMIT_PER_SEC` | `10` | Maximum emails sent per second (per instance). |
| `MAIL_RATE_EVERY_X_SEC` | - | If set, limits sending to 1 email every X seconds (Interval mode). |

---

## 🛠️ Tech Stack

- **Language**: [Go](https://go.dev/)
- **Web Framework**: [Fiber v2](https://gofiber.io/)
- **ORM**: [GORM](https://gorm.io/)
- **Database**: MariaDB / MySQL
- **Message Broker**: Redis
- **SMTP Testing**: [MailHog](https://github.com/mailhog/MailHog)
- **Observability**: OpenTelemetry & Jaeger
- **Logging**: Logrus

---

## 🚦 Getting Started

### 1. Prerequisites
- Docker & Docker Compose
- Go 1.21+

### 2. Setup Infrastructure
```bash
docker-compose up -d
```
This starts MariaDB, Redis, Jaeger, and MailHog.

### 3. Environment Configuration
Copy `.env.example` to `.env` and adjust the database/SMTP credentials if necessary.

### 4. Run the Application
```bash
go run .
```

---

## 🔌 API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/hello` | Basic health check/logger test |
| `POST` | `/api/users` | Create a new user |
| `GET` | `/api/users` | List all users |
| `POST` | `/api/mail/generate` | Generate mock emails (triggers the pipeline) |
| `GET` | `/api/mail/stats` | View email processing statistics |

---

## 🛡️ Graceful Shutdown

The system is designed for high availability. Upon receiving `SIGTERM` or `SIGINT`:
1.  The HTTP server stops accepting new requests.
2.  A cancellation signal is sent to all worker goroutines.
3.  The system waits for active workers to complete their current processing job before exiting.

---

## 📊 Monitoring

- **Jaeger UI**: `http://localhost:16686` (View distributed traces and request latency)
- **MailHog UI**: `http://localhost:8025` (View sent emails in a local sandbox)
