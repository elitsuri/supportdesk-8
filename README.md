# SupportDesk 8

> A customer support platform with ticketing, live chat, and knowledge base

## ✨ Features
- User authentication with JWT tokens
- Complete CRUD operations for resources
- RESTful API with proper HTTP status codes
- Database migrations and schema management
- Docker containerization with docker-compose
- Professional error handling and validation
- API documentation and testing

## 🧰 Tech Stack
Go, Gin, React, PostgreSQL, Stripe

## 🏗️ Architecture
Modern Go Gin backend with React frontend, RESTful API, and database persistence

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- SQLite / PostgreSQL

### Setup

```bash
# Clone the repository
git clone https://github.com/elitsuri/supportdesk-8
cd supportdesk-8

# Copy environment variables
cp .env.example .env
```

### Run

```bash
docker compose up --build
```
