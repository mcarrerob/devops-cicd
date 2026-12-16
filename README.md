# 🚀 CI/CD Pipeline with GitHub Actions and Docker

![CI/CD Pipeline](https://github.com/mcarrerob/devops-cicd/actions/workflows/ci-cd.yml/badge.svg)

## 📌 Project Overview

This project demonstrates the implementation of a CI/CD
pipeline using GitHub Actions, Docker, Go, and Render.

The application is a simple REST API developed in Go,
containerized with Docker, and deployed to the cloud.

The project automates the following processes:

- Automated testing using GitHub Actions.
- Docker image building.
- Image publishing to GitHub Container Registry (GHCR).
- Automated container verification.
- Cloud deployment using Render.

The application is publicly accessible through a live URL.

This project was developed as a hands-on DevOps learning
exercise to gain practical experience with CI/CD pipelines,
containerization, and cloud deployment.

## 🌐 Live Demo

The application is deployed on Render and publicly accessible.

**Live Application:**

[View Live API](https://devops-cicd-l7hq.onrender.com/)

### API Endpoint

GET /

### Example Response

```json
{
  "message": "My first DevOps application deployed successfully!",
  "status": "OK"
}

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
| Render | Cloud hosting and automated deployment |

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

## ☁️ Cloud Deployment

The application is deployed to Render using Docker.

Render is connected directly to the GitHub repository
and automatically deploys new versions when changes
are pushed to the main branch.

### Deployment Process

1. Changes are pushed to the GitHub repository.
2. GitHub Actions executes automated tests.
3. Docker images are built and published to GHCR.
4. Render detects changes in the main branch.
5. Render builds the application using the Dockerfile.
6. The updated application becomes available through
   its public URL.

### Deployment Configuration

- Platform: Render
- Runtime: Docker
- Branch: main
- Deployment: Automatic
- Application: Go REST API
- Port: Configured using the PORT environment variable

### Important Note

GitHub Actions and Render operate as independent workflows.

GitHub Actions handles testing, image publishing,
and container verification.

Render builds and deploys the application directly
from the GitHub repository.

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
- Deployed a containerized Go application to Render.
- Configured automatic cloud deployments.
- Exposed the REST API through a public HTTPS endpoint.
- Implemented environment-based port configuration.
- Successfully tested the application in a cloud environment.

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