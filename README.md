# Artifact Cache

A lightweight content-addressable artifact cache written in Go. The project explores content-addressable storage (CAS), HTTP APIs, containerization, and Kubernetes deployment with persistent storage.

## Overview

The cache provides an HTTP interface for storing and retrieving artifacts using logical keys.

Internally, artifacts are stored by their SHA-256 hash. A metadata mapping associates each logical key with the hash of its corresponding artifact.

This separates the identity of an artifact's contents from the name used to retrieve it.

### Architecture

The application consists of three main components:

- **HTTP API:** Provides endpoints for storing and retrieving artifacts.
- **Cache:** Maintains the mapping between logical keys and content hashes.
- **CAS:** Stores and retrieves artifact data using SHA-256 hashes.

The storage layout is:

```text
data/
├── objects/
│   ├── <sha256-hash>
│   └── ...
└── metadata/
    └── mappings.json
```

The `objects` directory contains the actual artifact data, identified by its SHA-256 hash. The metadata directory contains the logical key-to-hash mappings.

### API

| Method | Endpoint       | Description                           |
| ------ | -------------- | ------------------------------------- |
| PUT    | `/cache/{key}` | Store an artifact under a logical key |
| GET    | `/cache/{key}` | Retrieve an artifact                  |
| GET    | `/health`      | Check application health              |

A successful PUT returns `201 Created`. Retrieving a nonexistent key returns `404 Not Found`.

## Technologies

- **Go:** Application implementation and HTTP server.
- **SHA-256:** Content addressing and artifact identification.
- **Docker:** Application containerization and image building.
- **Kubernetes:** Application deployment and orchestration.
- **kind:** Local Kubernetes cluster running using Docker containers.

Kubernetes features explored:

- Deployments and ReplicaSets
- Pods and Services
- PersistentVolumeClaims
- Liveness and readiness probes
- Deployment rollouts

## Running Locally

Build and run the application:

```bash
go run ./cmd/server
```

The server listens on port `8080` by default.

Store an artifact:

```bash
curl -X PUT http://localhost:8080/cache/example \
  --data-binary "Hello, world!"
```

Retrieve it:

```bash
curl http://localhost:8080/cache/example
```

The application uses `DATA_DIR` to determine where storage files are kept. If unset, it defaults to `./data`.

## Docker

Build the image:

```bash
sudo docker build -t artifact-cache:v2 .
```

Run the container:

```bash
sudo docker run -d \
  --name artifact-cache \
  -p 8080:8080 \
  -v artifact-cache-data:/app/data \
  artifact-cache:v2
```

The Docker volume keeps application data independent of the container's lifecycle.

## Kubernetes Deployment

The Kubernetes configuration is located in `k8s/`.

The deployment consists of:

- A **Deployment** managing the application Pod.
- A **ClusterIP Service** providing stable internal networking.
- A **PersistentVolumeClaim** requesting persistent storage.
- Liveness and readiness probes using the `/health` endpoint.

### Prerequisites

- Docker
- kubectl
- kind

### Create a Cluster

```bash
kind create cluster --name artifact-cache
```

### Build and Load the Image

Build the application image:

```bash
sudo docker build -t artifact-cache:v2 .
```

Load it into the kind cluster:

```bash
sudo kind load docker-image artifact-cache:v2 --name artifact-cache
```

### Deploy the Application

Apply the Kubernetes manifests:

```bash
kubectl apply -f k8s/pvc.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
```

Check deployment status:

```bash
kubectl get pods
kubectl get services
kubectl get pvc
```

### Access the Application

Forward a local port to the Kubernetes Service:

```bash
kubectl port-forward service/artifact-cache <local-port>:8080
```

Replace `<local-port>` with an available port on your machine. For example:

```bash
kubectl port-forward service/artifact-cache 8081:8080
```

The application is then accessible at `http://localhost:<local-port>`.

Test the health endpoint:

```bash
curl http://localhost:<local-port>/health
```

### Persistent Storage

The application stores its objects and metadata under `/app/data` inside the container.

The Kubernetes Deployment mounts a PersistentVolumeClaim at this location. This allows data to survive Pod deletion and recreation.

The project was tested by:

1. Storing an artifact.
2. Deleting the application Pod.
3. Allowing the Deployment to create a replacement.
4. Retrieving the original artifact from the replacement Pod.

Persistence was also verified across a deployment update.

### Updating the Application

After modifying the application, build a new image:

```bash
sudo docker build -t artifact-cache:v3 .
```

Load the image into kind:

```bash
sudo kind load docker-image artifact-cache:v3 --name artifact-cache
```

Update the image tag in `k8s/deployment.yaml`, then apply the change:

```bash
kubectl apply -f k8s/deployment.yaml
```

Monitor the rollout:

```bash
kubectl rollout status deployment/artifact-cache
```

## Project Scope

This project focuses on exploring the fundamentals of content-addressable storage, containerization, and Kubernetes.

The current deployment uses a single application replica. It does not implement distributed cache coordination, eviction policies, authentication, or multi-node storage.
