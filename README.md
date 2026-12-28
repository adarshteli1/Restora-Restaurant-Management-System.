# 🍽️ Restora — Restaurant Management API

![Go](https://img.shields.io/badge/Go-1.26.2-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Chi](https://img.shields.io/badge/Router-Chi%20v5-00A86B?style=for-the-badge)
![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL%2018-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![JWT](https://img.shields.io/badge/Auth-JWT-orange?style=for-the-badge)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![Status](https://img.shields.io/badge/Status-In%20Development-yellow?style=for-the-badge)

A **Restaurant Management REST API** built with **Go**, **Chi v5**, and **PostgreSQL**. Restora provides backend functionality for user authentication, role-based authorization, menu management, and food item management.

## ✨ Implemented Features

- User registration and login
- JWT authentication and middleware
- Password hashing using bcrypt
- Role-Based Access Control (RBAC)
- Menu CRUD operations
- Food item CRUD operations
- Menu–Food relationship using PostgreSQL foreign keys
- Database migrations
- Docker-based development environment
- Air live reload

## 🛠️ Tech Stack

| Technology | Purpose |
|---|---|
| Go 1.26.2 | Backend development |
| Chi v5 | HTTP routing |
| PostgreSQL 18.3 | Relational database |
| JWT | Authentication |
| bcrypt | Password hashing |
| Docker Compose | Development environment |
| Air | Live reload |
| golang-migrate | Database migrations |

## 🏗️ Architecture

```text
Client
  │
  ▼
Chi Router
  │
  ▼
Middleware
(Authentication / RBAC)
  │
  ▼
Handler
  │
  ▼
Service (where required)
  │
  ▼
Store
  │
  ▼
PostgreSQL
```

## 🌐 API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | `/v1/users/register` | Register user |
| POST | `/v1/users/login` | User login |
| GET | `/v1/users/me` | Get authenticated user |
| POST | `/v1/menu/` | Create menu |
| GET | `/v1/menu/{menuID}` | Get menu by ID |
| GET | `/v1/menu/` | Get all menus |
| PATCH | `/v1/menu/{menuID}` | Update menu |
| DELETE | `/v1/menu/{menuID}` | Delete menu |
| POST | `/v1/food/` | Create food item |
| GET | `/v1/food/{foodID}` | Get food item |
| GET | `/v1/food/` | Get all food items |
| PATCH | `/v1/food/{foodID}` | Update food item |
| DELETE | `/v1/food/{foodID}` | Delete food item |

## ⚙️ Running the Project

### Prerequisites

- Go 1.26+
- Docker and Docker Compose
- golang-migrate CLI

### 1. Clone the Repository

```bash
git clone <repository-url>
cd Restora
```

### 2. Configure Environment

Create a `.env` file with your database connection and application configuration.

### 3. Start PostgreSQL

```bash
docker compose up -d
```

### 4. Run Database Migrations

```bash
make migrate-up
```

### 5. Start the API

```bash
go run ./cmd/api
```

## 🚧 Project Status

**In Development**

Authentication, Menu Management, and Food Management workflows are implemented. Additional restaurant management workflows are planned.

## 👨‍💻 Author

**Adarsh Teli**  
[GitHub](https://github.com/adarshteli1)