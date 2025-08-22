# Go OTP Authentication Service

<p align="center">
  A backend service built in Go that provides a complete OTP authentication flow and a RESTful API for user management.
</p>

## Overview

This project is a backend that handles OTP-based user registration and login. It implements  JWT-based security, and rate limiting using Redis. The entire application stack is containerized for easy setup and deployment.

## Tech Stack

-   **Language**: Go
-   **Framework**: Gin
-   **Database**: MongoDB
-   **In Memory DB/Cache(ifneeded)**: Redis
-   **Containerization**: Docker & Docker Compose
-   **API Docs**: Swag (Swagger)

---

## How to Run

### Prerequisites
-   **Go** (v1.24.5 or later)
-   **Docker** & **Docker Compose**
-   **Swag CLI**: `go install github.com/swaggo/swag/cmd/swag@latest`

### Running with Docker Compose (Recommended)

1.  **Clone the repository**:
    ```sh
    git clone [https://github.com/lou2013/go-otp.git](https://github.com/lou2013/go-otp.git)
    cd go-otp
    ```

2.  **Create `configs/config.yaml` file**:
    ```sh
    cp configs/config.example.docker.yaml configs/config.yaml
    ```

3.  **Start the services**: This command builds the Go app and starts the entire stack.
    ```sh
    docker-compose up --build -d
    ```

The API will be available at `http://localhost:8080`.
The Swagger will be available at `http://localhost:8080/swagger/index.html`.

### Running Locally

1.  **Start databases**:
    ```sh
    docker-compose up -d mongo redis
    ```

2.  **Install dependencies**:
    ```sh
    go mod tidy
    ```
3.  **Create `configs/config.yaml` file**:
    ```sh
    cp configs/config.example.docker.yaml configs/config.yaml
    ```
4.  **Generate docs**:
    ```sh
    swag init
    ```

5.  **Run the app**:
    ```sh
    go run main.go run
    ```

---

## API Documentation

The interactive Swagger UI is available at:

`http://localhost:8080/swagger/index.html`

---

## API Endpoints

| Method | Path | Description | Access |
|---|---|---|---|
| `POST` | `/api/v1/auth/register/request` | Requests an OTP for a new user. | Public |
| `POST` | `/api/v1/auth/register/verify` | Verifies OTP and creates a new user. | Public |
| `POST` | `/api/v1/auth/login/request` | Requests an OTP for an existing user. | Public |
| `POST` | `/api/v1/auth/login/verify` | Verifies OTP and returns a JWT. | Public |
| `GET` | `/api/v1/users` | Gets a paginated list of users. | **Protected** |
| `GET` | `/api/v1/users/{id}` | Gets a single user by ID. | **Protected** |

---

## Database Justification

-   **MongoDB**: Chosen because project was simple and i was more comfortable using it.
also the schemaless design of this database helps use during development.
mongodb being document based can handle complicated types of schema which can be good for user which can have complicated schemas
-   **Redis**: Used as an in-memory store for its speed and built-in TTL (Time-To-Live) feature, which is usefull for managing temporary OTPs and ratelimitting.


## P.S
    since the project is simple there was not much requirements to make me choose a special database so the justifications are not that precise. 