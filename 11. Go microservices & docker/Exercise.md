# Module 11: Go Microservices & Docker — Exercise

## Learning Objectives

By the end of this exercise, you should be able to:

1. Write a minimal RESTful microservice in Go.
2. Build a Docker image for a Go application.
3. Run the container locally and verify its behavior.
4. Use Docker Compose to orchestrate a multi-service setup.
5. Understand basic microservice design principles (health checks, logging, environment config).

---

## Prerequisites

Install the following tools on your machine:

- [Go 1.22+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

Verify your installations:

```bash
go version
docker --version
docker compose version
```

---

## Part 1: Build a Simple Go Microservice

You are provided with a scaffold service in `main.go`. It exposes a basic HTTP server with two endpoints:

- `GET /` — returns a welcome message
- `GET /health` — returns a health check JSON

### Tasks

1. Read and understand `main.go`.
2. Add a new endpoint `GET /time` that returns the current server time in JSON:
   ```json
   {"time": "2024-01-01T12:34:56Z"}
   ```
3. Add an environment variable `APP_PORT` (default: `8080`) so the service port is configurable.
4. Run the service locally:
   ```bash
   go run main.go
   ```
5. Test the endpoints:
   ```bash
   curl http://localhost:8080/
   curl http://localhost:8080/health
   curl http://localhost:8080/time
   ```

---

## Part 2: Containerize with Docker

### Tasks

1. Read the provided `Dockerfile`. It uses a multi-stage build to keep the final image small.
2. Build the Docker image:
   ```bash
   docker build -t go-hello-service:latest .
   ```
3. Run the container:
   ```bash
   docker run -p 8080:8080 go-hello-service:latest
   ```
4. In another terminal, test the endpoints from your host machine.
5. Inspect the image size:
   ```bash
   docker images go-hello-service
   ```

### Bonus

- Modify the `Dockerfile` to run the container as a non-root user.
- Use Docker BuildKit to build the image and observe any improvements in build speed or size.

---

## Part 3: Docker Compose

The file `docker-compose.yml` defines two services:

- `app` — your Go microservice
- `redis` — a Redis cache container

### Tasks

1. Finish the TODO in `main.go` to connect to Redis (optional: implement a `GET /counter` endpoint that increments a Redis counter).
2. Start the stack:
   ```bash
   docker compose up --build
   ```
3. Verify both containers are running:
   ```bash
   docker compose ps
   ```
4. Test the `/counter` endpoint if implemented, or simply verify `/health` works through the composed network.
5. Stop the stack:
   ```bash
   docker compose down
   ```

---

## Part 4: Conceptual Questions

Answer the following in a short paragraph each:

1. Why are multi-stage Docker builds useful for compiled languages like Go?
2. What is the difference between an image and a container?
3. When would you choose Docker Compose over a single `docker run` command?
4. What are the trade-offs of microservices compared to a monolithic application?

---

## Deliverables

Submit the following:

1. Updated `main.go` with new endpoints and env-based port configuration.
2. Updated `Dockerfile` (if you completed the bonus).
3. Updated `docker-compose.yml` (if you modified it).
4. A short `ANSWERS.md` file with your responses to the conceptual questions.

---

## References

- [Go by Example](https://gobyexample.com/)
- [A Tour of Go](https://go.dev/tour/)
- [Dockerfile Reference](https://docs.docker.com/reference/dockerfile/)
- [Docker Compose Overview](https://docs.docker.com/compose/)
- [Building Minimal Docker Images for Go Apps](https://www.docker.com/blog/containerize-your-go-developer-environment-part-1/)
