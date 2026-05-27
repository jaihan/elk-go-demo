# ELK Go Backend Demo

This project is a small, end-to-end ELK logging pipeline for a Go backend service.

It demonstrates this flow:

```text
Go Backend
  ↓ writes structured JSON logs
Filebeat
  ↓ collects log file
Logstash
  ↓ parses, enriches, transforms
Elasticsearch
  ↓ indexes and stores logs
Kibana
  ↓ search, visualize, investigate
```

The goal is to make application logs easier to search, correlate, and explain across environments such as local, staging, and production.

---

## What this project shows

This demo shows how a backend service can produce structured logs and send them through a simple observability pipeline.

You will be able to search logs by:

- `request_id`
- `service`
- `env`
- `level`
- `path`
- `status`
- `user_id`
- `error_type`

Example use case:

> A user reports that checkout failed. Instead of checking log files manually on the server, you search in Kibana by `request_id` or `user_id` and quickly find the related error logs.

---

## Project structure

```text
elk-go-demo/
├── app/
│   ├── main.go
│   ├── go.mod
│   └── logs/
│       └── app.log
├── filebeat/
│   └── filebeat.yml
├── logstash/
│   └── pipeline.conf
├── docker-compose.yml
├── Makefile
└── README.md
```

### `app/main.go`

A small Go HTTP API.

It exposes three endpoints:

```text
/register
/login
/checkout
```

Each endpoint writes one JSON log line into:

```text
app/logs/app.log
```

Example log:

```json
{
  "timestamp": "2026-05-26T14:00:00+07:00",
  "level": "INFO",
  "service": "go-backend",
  "env": "local",
  "request_id": "demo-login-001",
  "user_id": "user-1001",
  "message": "user login successful",
  "method": "GET",
  "path": "/login",
  "status": 200
}
```

### `filebeat/filebeat.yml`

Filebeat reads the Go log file from inside the container:

```text
/var/log/go-app/app.log
```

Then it forwards the log events to Logstash on port `5044`.

### `logstash/pipeline.conf`

Logstash receives logs from Filebeat, parses the JSON message, enriches it, and sends it to Elasticsearch.

This demo adds fields such as:

```text
pipeline = go-elk-demo
pipeline_stage = transform
error_type = none | client_error | server_error
```

### `docker-compose.yml`

Runs the ELK components:

- Elasticsearch
- Kibana
- Logstash
- Filebeat

---

## Requirements

Install these before running the project:

- Docker
- Docker Compose
- Go 1.24 or later
- Make, optional but useful

---

## How to run

### 1. Start ELK

From the project root:

```bash
make up
```

Or without Make:

```bash
docker compose up -d
```

Check running containers:

```bash
docker compose ps
```

You should see:

```text
elasticsearch
kibana
logstash
filebeat
```

---

### 2. Start the Go backend

Open another terminal:

```bash
make app
```

Or manually:

```bash
cd app
go run main.go
```

The app will run on:

```text
http://localhost:8080
```

---

### 3. Generate test logs

Open another terminal and run:

```bash
make test-logs
```

Or manually:

```bash
curl -H "X-Request-ID: demo-register-001" http://localhost:8080/register
curl -H "X-Request-ID: demo-login-001" http://localhost:8080/login
curl -H "X-Request-ID: demo-checkout-001" http://localhost:8080/checkout
```

These requests create logs in:

```text
app/logs/app.log
```

---

### 4. Confirm logs reached Elasticsearch

Run:

```bash
make es-count
```

Or manually:

```bash
curl "http://localhost:9200/go-backend-logs-*/_count?pretty"
```

Expected result:

```json
{
  "count": 3
}
```

The number may be higher if you generated more logs.

---

### 5. Open Kibana

Open:

```text
http://localhost:5601
```

Go to:

```text
Analytics → Discover
```

Create a data view:

```text
go-backend-logs-*
```

Use timestamp field:

```text
@timestamp
```

Now you can search logs.

---

## Useful Kibana searches

Search by request ID:

```text
request_id: "demo-login-001"
```

Search checkout errors:

```text
path: "/checkout" AND level: "ERROR"
```

Search server errors:

```text
error_type: "server_error"
```

Search by user:

```text
user_id: "user-1001"
```

Search by service and environment:

```text
service: "go-backend" AND env: "local"
```

---

## End-to-end flow explanation

### 1. Go backend produces logs

The Go service writes structured JSON logs instead of plain text logs.

This is important because JSON logs are easier to parse and query.

Bad log example:

```text
user login failed
```

Better structured log:

```json
{
  "level": "ERROR",
  "service": "go-backend",
  "env": "local",
  "request_id": "abc-123",
  "user_id": "user-1001",
  "message": "payment provider timeout",
  "path": "/checkout",
  "status": 504
}
```

This makes the log searchable by fields.

---

### 2. Filebeat collects logs

Filebeat acts as the lightweight collector.

It watches the log file:

```text
app/logs/app.log
```

Then it forwards new log lines to Logstash.

In production, Filebeat usually runs on the same server, VM, or Kubernetes node as the application.

---

### 3. Logstash transforms logs

Logstash receives logs from Filebeat.

It performs three main jobs:

```text
Input → Filter → Output
```

In this project:

#### Input

```text
Receive logs from Filebeat on port 5044
```

#### Filter

```text
Parse JSON
Convert status to integer
Add pipeline metadata
Add error_type based on HTTP status
Normalize timestamp
```

#### Output

```text
Send logs to Elasticsearch
Print logs to stdout for debugging
```

---

### 4. Elasticsearch stores and indexes logs

Elasticsearch stores logs in indexes like:

```text
go-backend-logs-2026.05.26
```

This makes logs searchable by fields such as:

```text
request_id
user_id
level
path
status
error_type
```

---

### 5. Kibana visualizes and searches logs

Kibana is the UI layer.

You use it to:

- Search logs
- Filter by request ID
- Create dashboards
- Investigate errors
- Explain system behavior across environments

---

## Why this matters in real backend systems

Without ELK, engineers often need to SSH into servers and manually search log files.

That does not scale well when you have:

- Multiple services
- Multiple environments
- Multiple servers
- High traffic
- Production incidents

With ELK, logs are centralized.

Instead of checking each server, engineers can search from one place.

Example:

```text
request_id: "abc-123"
```

This helps trace one request across the system.

---

## Interview explanation

You can explain this project like this:

> I implemented a simple end-to-end ELK pipeline for a Go backend service. The Go application writes structured JSON logs. Filebeat collects the log file and forwards events to Logstash. Logstash parses and enriches the events, then sends them to Elasticsearch for indexing. Kibana is used to search and visualize logs. This made application logs easier to search, correlate by request ID, and analyze across environments.

A shorter version:

> I built a simple ELK observability pipeline for a Go backend, using Filebeat, Logstash, Elasticsearch, and Kibana to centralize structured logs and improve debugging and production visibility.

---

## Common CTO follow-up questions

### Why use JSON logs?

JSON logs are structured. Each important value becomes a searchable field.

For example:

```text
request_id = abc-123
level = ERROR
status = 504
```

This is better than searching raw text.

---

### Why use Filebeat?

Filebeat is lightweight and designed for log shipping.

The application does not need to know about Elasticsearch or Logstash. It only writes logs.

That keeps the application simple.

---

### Why use Logstash?

Logstash is useful when logs need transformation before indexing.

For example:

- Parse JSON
- Add environment fields
- Normalize timestamps
- Mask sensitive data
- Add derived fields like `error_type`

---

### Why use Elasticsearch?

Elasticsearch indexes logs and makes them searchable quickly.

It is useful when you need to search large volumes of logs by fields.

---

### Why use Kibana?

Kibana provides the UI for searching, filtering, and visualizing logs.

It helps engineers investigate issues without directly querying Elasticsearch.

---

## Production improvements

This demo is intentionally simple. In production, you would improve it with:

- Index lifecycle management
- Log retention policy
- Authentication and TLS
- Sensitive data masking
- Correlation IDs across services
- Kubernetes metadata enrichment
- Separate indexes per environment
- Dashboards for error rate and latency
- Alerts for high error volume

---

## Clean up

Stop containers:

```bash
make down
```

Remove containers and volumes:

```bash
make clean
```

---

## Summary

This project demonstrates a practical ELK pipeline:

```text
Collect → Transform → Store → Visualize
```

Mapped to tools:

```text
Filebeat → Logstash → Elasticsearch → Kibana
```

Mapped to backend value:

```text
Logs become searchable, correlated, explainable, and useful for troubleshooting.
```
