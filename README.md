# 🚀 CI/CD Pipeline with GitHub Actions and Docker

![CI/CD Pipeline](https://github.com/mcarrerob/devops-cicd/actions/workflows/ci-cd.yml/badge.svg)

## 📌 Project Overview

This project demonstrates the implementation of a CI/CD pipeline
using GitHub Actions, Docker, and Go (Golang).

The main objective is to automate the software development lifecycle,
from code testing to Docker image creation, publishing, and verification.

The pipeline automatically runs whenever changes are pushed to
the main branch.

This project was developed as a hands-on DevOps learning exercise.

## 🛠️ Technologies Used

| Technology | Purpose |
|------------|---------|
| Go (Golang) | REST API development |
| Git | Version control |
| GitHub | Source code repository |
| GitHub Actions | CI/CD automation |
| Docker | Application containerization |
| GitHub Container Registry | Docker image storage |
| YAML | Pipeline configuration |

## 🏗️ Project Architecture

The CI/CD workflow follows these steps:

1. A developer pushes code to GitHub.
2. GitHub Actions automatically triggers the pipeline.
3. Automated Go tests validate the application.
4. Docker builds a container image.
5. The image is published to GitHub Container Registry.
6. A verification job downloads and runs the container.
7. An HTTP request checks that the API responds successfully.

The pipeline ensures that testing and image verification are
performed automatically.

## 📂 Project Structure

```text
devops-cicd/
│
├── .github/
│   └── workflows/
│       └── ci-cd.yml
│
├── main.go
├── main_test.go
├── go.mod
├── Dockerfile
├── .dockerignore
├── .gitignore
└── README.md
```

## ⚙️ Application

The project contains a simple REST API developed in Go.

The application runs on port 8080 and returns a JSON response.

### Example Request

```http
GET http://localhost:8080/
```

### Example Response

```json
{
  "message": "Hola desde mi primera API DevOps!",
  "status": "OK"
}
```

## 🧪 Automated Testing

The application includes automated tests written using
Go's built-in testing framework.

Tests verify that:

- The API returns HTTP status code 200.
- The response contains the expected content.
- The application handler behaves correctly.

Run the tests locally:

```bash
go test -v ./...
```

GitHub Actions automatically executes these tests
whenever the pipeline is triggered.

## 🐳 Docker Containerization

The application is containerized using Docker.

The Dockerfile uses a multi-stage build to compile
the Go application and create a lightweight runtime image.

### Build the Docker Image

```bash
docker build -t devops-api .
```

### Run the Container

```bash
docker run -d -p 8080:8080 --name mi-api devops-api
```

### Test the Application

```bash
curl http://localhost:8080
```

Docker must be available to execute these commands locally.

## 🔄 CI/CD Pipeline

The GitHub Actions workflow is defined in:

`.github/workflows/ci-cd.yml`

The pipeline consists of three jobs.

### Job 1: Automated Testing

- Checks out the repository.
- Configures the Go environment.
- Executes automated tests.
- Stops the pipeline if the tests fail.

### Job 2: Docker Build and Publishing

- Runs after successful tests.
- Builds the Docker image.
- Authenticates with GitHub Container Registry.
- Publishes the image when changes are pushed to main.

### Job 3: Container Verification

- Downloads the published Docker image.
- Starts a Docker container.
- Sends an HTTP request to the API.
- Verifies that the application responds successfully.

This final step validates that the published container
can run correctly.

## 📦 GitHub Container Registry

The Docker image is published to GitHub Container Registry.

Image:

```text
ghcr.io/mcarrerob/devops-cicd:latest
```

For public packages, the image can be downloaded using:

```bash
docker pull ghcr.io/mcarrerob/devops-cicd:latest
```

Private packages require authentication.

## 💻 Development Environment

This project was developed using Visual Studio Code
and Git.

Docker images are built tHub-hosted
runners, eliminating the need for a local Docker installation.

This approach demonstrates how cloud-based CI/CD
pipelines can be used in environments with restricted
local installation permissions.

## ✅ Project Achievements

- Implemented a REST API using Go.
- Created automated unit tests.
- Containerized the application with Docker.
- Configured GitHub Actions workflows.
- Automated Docker image creation.
- Published Docker images to GitHub Container Registry.
- Implemented automated container verification.
- Successfully executed the complete CI/CD pipeline.

## 🔮 Future Improvements

Potential improvements include:

- Automated deployment to a cloud environment.
- Docker image versioning.
- Security vulnerability scanning.
- Additional unit and integration tests.
- Monitoring and logging.
- Infrastructure as Code using Terraform.

## 👩‍💻 Author

**María Carrero**

DevOps Learning Project

GitHub: https://github.com/mcarrerob