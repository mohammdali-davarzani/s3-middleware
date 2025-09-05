# s3-middleware

A lightweight **Go middleware** that sits between clients and any S3-compatible object storage. Perfect for injecting features like **logging, caching, authentication, or metrics** without touching your S3 backend or client apps.

---

## 🚀 Why s3-middleware?
Sometimes you need extra behavior around your S3 interactions — like caching hot objects, validating requests, logging access, or adding custom auth. Instead of patching clients or hacking S3 buckets, you can run this middleware as a **go-between layer**.

---

## ✨ Features
- ⚡ Written in **Go** (fast & minimal)
- 🧩 Middleware-ready: plug in custom logic
- 📜 **OpenAPI documentation** at [`/docs`](http://localhost:8080/docs)
- 🐳 **Docker + Docker Compose** support
- 🗄️ Redis integration (for caching/session/etc.)
- 🔧 Easy to extend and hack

---

## 🛠️ Tech Stack
- [Go](https://go.dev/) (core implementation)  
- [Redis](https://redis.io/) (included via `redis.conf`)  
- [Docker](https://www.docker.com/) + [Docker Compose](https://docs.docker.com/compose/)  
- [OpenAPI](https://swagger.io/specification/) for API spec  

---

## 📦 Getting Started

### Clone
```bash
git clone https://github.com/mohammdali-davarzani/s3-middleware.git
cd s3-middleware
```

### Run with Docker
```bash
docker-compose up --build -d
```
This will start:
- `s3-middleware` service at [http://localhost:8081](http://localhost:8081)  
- A Redis instance (configured via `redis.conf`)  

### Run Locally (without Docker)
1. Configure `.env` (set Redis host, S3 endpoint, etc.)
2. Start Redis (e.g. `redis-server redis.conf`)
3. Run:
   ```bash
   go run main.go
   ```
---

## 📖 API Documentation
The middleware exposes **OpenAPI docs**:

- **Spec file**: `openapi.yaml`  
- **Endpoint**: [`/docs`](http://localhost:8081/docs)  


This file Powered by AI