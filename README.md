# Service for guaranted delivery of WebHooks

## Services List
### Ingestor
- Accepts request with WH data
- Validates request data
- Stores event in DB with **Transactional Outbox** pattern
- Background worker reads data from outbox and sends it to RabbitMQ
- Service returns "202 Accepted"

### Dispatcher
- Consumes messages from RabbitMQ
- Checks **Inbox** for deduplication and idempotentacy realisation
- Delivers message to target URL with exponential backoff and retry limit
- Updates message status and writes data to **Inbox** after successful delivery or finite error
- Supports **Graceful Shutdown** 

## Concurrency patterns and highload support
|Pattern                        | Usage   |
|:------------------------------|:--------|
|**Worker Pool**                |Outbox-workers, Dispatcher's handler workers                   |
|**Semaphore / Rate Limiter**   |Limiting simultaneous Requests                                 |
|**Fan-out**                    ||
|**Pipeline**                   |Outbox -> Rabbit -> Inbox                                      |
|**Context & Timeout**          |Message lifetime                                               |
|**Graceful Shutdown**          |Stops handling new HTTP Requests                               |
|**Transactional Outbox**       |Guarantee for message not to be lost between DB and RabbitMQ   |
|**Inbox + De-duplication**     |Prevents handling one message several times                    |
|**Idempotentacy**              |Prevents handling one message several times                    |
|**Prometheus Metrics**         |Observability of service                                       |

## Stack
- Go 1.26
- Go-kit 
- PostreSQL
- RabbitMQ
- Prometheus
- Docker / Docker compose
- Goose


## New ideas
- Several queues with different priority
- **Dead Letter Queue**
- Caching statuses in **Redis** fastens Inbox checking
- Integration tests with **testcontainers**
- Distributed tracing via **OpenTelemetry**

