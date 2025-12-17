# Go User Management API (DOB & Dynamic Age Calculation)

## 📌 Objective

This project is a RESTful backend API built using **Go** to manage users with their **name** and **date of birth (dob)**.
The API **does not store age in the database** — instead, it **calculates age dynamically** using Go’s `time` package whenever user data is fetched.

This project was built as part of a backend development task to demonstrate:

* Clean backend architecture
* Proper database handling
* Dynamic business logic
* Correct REST API design

---

## 🧰 Tech Stack

* **Go**
* **GoFiber** — HTTP framework
* **PostgreSQL** — relational database
* **SQLC** — type-safe SQL query generation
* **pgx** — PostgreSQL driver
* **go-playground/validator** — request validation

---

## 📂 Project Structure

```
go-user-api/
├── cmd/server/main.go        # Application entry point
├── config/                  # Environment & config loading
├── db/
│   ├── migrations/          # Database schema
│   └── sqlc/                # SQLC queries & generated code
├── internal/
│   ├── handler/             # HTTP handlers
│   ├── routes/              # Route definitions
│   ├── service/             # Business logic (age calculation)
│   ├── repository/          # Database access layer
│   ├── middleware/          # (optional extensions)
│   └── logger/              # (optional extensions)
├── go.mod
├── go.sum
└── sqlc.yaml
```

The architecture follows a **layered approach**:

```
Handler → Service → Repository → Database
```

---

## 🗄️ Database Schema

```sql
CREATE TABLE users (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  dob DATE NOT NULL
);
```

* `dob` is stored as a `DATE`
* `age` is **never stored** in the database

---

## 🔄 API Endpoints

### Create User

**POST /users**

Request:

```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Response:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

---

### Get User by ID

**GET /users/:id**

Response:

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

---

### Update User

**PUT /users/:id**

Request:

```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

Response:

```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15",
  "age": 34
}
```

---

### Delete User

**DELETE /users/:id**

Response:

```
HTTP 204 No Content
```

* Returns `404 Not Found` if user does not exist
* Returns `400 Bad Request` for invalid IDs

---

### List All Users

**GET /users**

Response:

```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 35
  }
]
```

---

## 🧠 Age Calculation Logic

Age is calculated dynamically using Go’s `time` package:

* Age = current year − birth year
* If birthday has not occurred yet this year → subtract 1

This ensures:

* Correct age across leap years
* No redundant data storage
* Always up-to-date age values

---

## ✅ Validation & Error Handling

* Request validation using `go-playground/validator`
* Invalid IDs → `400 Bad Request`
* Non-existent users → `404 Not Found`
* Clean HTTP status codes used consistently

---

## 🛠️ Setup & Run Instructions

### 1️⃣ Clone the repository

```bash
git clone https://github.com/<your-username>/go-user-api.git
cd go-user-api
```

### 2️⃣ Set environment variable

```bash
export DATABASE_URL="postgres://appuser:password123@localhost:5432/userdb?sslmode=disable"
```

### 3️⃣ Run database (PostgreSQL must be running)

Ensure the `users` table exists (migration provided).

### 4️⃣ Generate SQLC code

```bash
sqlc generate
```

### 5️⃣ Run the server

```bash
go run cmd/server/main.go
```

Server runs at:

```
http://localhost:3000
```

---

## 🧪 Testing

APIs were tested using:

* `curl`
* Direct PostgreSQL queries (`psql`)

All CRUD operations were verified both via API responses and database state.

---

## 📌 Notes

* Age is intentionally **not stored** in the database
* SQLC ensures compile-time safety for all database operations
* Code is structured for maintainability and scalability

---

## ✅ Submission

* Code pushed to GitHub
* README included
* Fully functional API matching task requirements
