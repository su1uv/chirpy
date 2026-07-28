# Chirpy

A small Twitter-like backend API written in Go.

> **Disclaimer:** This project was built by following a guided course on [Boot.dev](https://www.boot.dev) (Learn HTTP Servers in Go). It's for learning purposes only.

## What it does

- Create users and log in (JWT access tokens + refresh tokens)
- Post, list, get, and delete "chirps" (short posts, with a profanity filter)
- Update user credentials
- Upgrade users to "Chirpy Red" via a Polka webhook
- Basic admin endpoints (metrics, reset)

## Tech stack

- Go (standard `net/http`)
- PostgreSQL with [sqlc](https://sqlc.dev) and [goose](https://github.com/pressly/goose)
- Argon2id for password hashing
- JWT for authentication

## Getting started

### Requirements

- Go installed
- A running PostgreSQL database

### Setup

1. Clone the repo and install dependencies:

   ```bash
   go mod download
   ```

2. Create a `.env` file in the project root:

   ```env
   DB_URL="postgres://user:password@localhost:5432/chirpy?sslmode=disable"
   PLATFORM="dev"
   TOKEN_STRING="your-jwt-secret"
   POLKA_KEY="your-polka-api-key"
   ```

3. Run the database migrations:

   ```bash
   goose -dir sql/schema postgres "$DB_URL" up
   ```

4. Start the server:

   ```bash
   go run .
   ```

The server listens on `:8080`. Try `GET /api/healthz` to check it's up.
