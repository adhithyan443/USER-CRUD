# User CRUD API

A simple and clean **RESTful User Management API** built with **Go**, **Gin** (HTTP Framework), and **GORM** (ORM) using **PostgreSQL**.

This project was built step-by-step as a learning project to understand Gin routing, GORM database operations, and clean Go project structure.

---

## ✨ Features

- ✅ Create User
- ✅ Get All Users
- ✅ Get User by ID
- ✅ Update User (Partial Update)
- ✅ Delete User (Soft Delete)
- ✅ PostgreSQL Database with GORM
- ✅ Proper Error Handling
- ✅ RESTful API Design

---

## 🛠️ Technologies Used

| Technology     | Purpose                        |
|----------------|--------------------------------|
| **Go**         | Programming Language           |
| **Gin**        | HTTP Web Framework             |
| **GORM**       | ORM Library                    |
| **PostgreSQL** | Database                       |
| **EchoAPI**    | API Testing                    |

---

```bash
user-crud/
├── main.go
├── database/
│   └── database.go          # Database connection & Auto Migration
├── models/
│   └── user.go              # User data model
├── handlers/
│   └── user_handler.go      # All CRUD handler functions
├── routes/
│   └── routes.go            # API route definitions
├── go.mod
└── go.sum
```
📡 API Endpoints
```bash
Method    Endpoint        Description
POST      /api/users      Create a new user
GET       /api/users      Get all users
GET       /api/users/:id  Get user by ID
PUT       /api/users/:id  Update user
DELETE    /api/users/:id  Delete user
```
Example Requests
1. Create User
```bash
POST http://localhost:8080/api/users
Content-Type: application/json

{
  "name": "Adhithyan R",
  "email": "adhithyan@example.com",
  "age": 25
}
```
2. Get All Users
```bash
GET http://localhost:8080/api/users
```
3. Update User
```bash
PUT http://localhost:8080/api/users/1
Content-Type: application/json

{
  "name": "Adhithyan Updated",
  "age": 26
}
```
