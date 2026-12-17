# Orderly Platform — Event-Driven Microservices on Amazon EKS

An event-driven order management platform built to demonstrate cloud-native application deployment, container orchestration, GitOps, asynchronous communication, database integration, and observability on AWS.

---

## Table of Contents

- [Overview](#overview)
- [Project Objectives](#project-objectives)
- [Architecture](#architecture)
- [Technology Stack](#technology-stack)
- [Microservices](#microservices)
- [Order Processing Workflow](#order-processing-workflow)
- [Infrastructure and Deployment](#infrastructure-and-deployment)
- [Repository Structure](#repository-structure)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Deploying to Amazon EKS](#deploying-to-amazon-eks)
- [Database and Secrets Management](#database-and-secrets-management)
- [Ingress and Application Load Balancer (ALB)](#ingress-and-application-load-balancer-alb)
- [Observability](#observability)
- [Testing the Application](#testing-the-application)
- [ArgoCD Dashboards](#argocd-dashboards)


---

## Overview

Orderly Platform is a cloud-native order management application designed around an event-driven microservices architecture.

The platform separates order submission, order processing, and notification handling into independent services. Apache Kafka provides asynchronous communication between the services, while PostgreSQL provides relational data storage.

The application is containerized with Docker and deployed to Amazon Elastic Kubernetes Service (Amazon EKS). Helm manages Kubernetes application configuration, and Argo CD reconciles the deployed applications with their Git-managed configuration.

This project demonstrates practical application of AWS cloud infrastructure, Kubernetes, infrastructure as code, continuous integration, GitOps, asynchronous messaging, and operational troubleshooting.

## Project Objectives

The main objectives are to:

- Build and deploy independently containerized microservices.
- Implement asynchronous communication using Apache Kafka.
- Run workloads on Amazon EKS.
- Package applications using Helm charts.
- Implement GitOps-based deployment reconciliation using Argo CD.
- Integrate a PostgreSQL database with the order-processing service.
- Manage database credentials without hardcoding sensitive values into application configuration.
- Implement application logging, metrics, and distributed tracing.
- Test the end-to-end order lifecycle.
- Apply practical troubleshooting techniques to cloud-native workloads.

## Architecture

The application consists of a frontend, an API Gateway, an Order Worker, a Notifier, Kafka, and PostgreSQL.

### High-level architecture

```mermaid
flowchart TD
    U[User] --> F[Frontend]
    U2[CLI / API Client] --> G[API Gateway]
    F --> G

    G --> K1[Kafka: orders.created]
    K1 --> W[Order Worker]
    W --> DB[(PostgreSQL)]
    W --> K2[Kafka: orders.completed]
    K2 --> N[Notifier]

    subgraph Observability
        O[OpenTelemetry Collector]
        P[Prometheus]
        GR[Grafana]
        E[Elasticsearch]
        L[Logstash]
        K[Kibana]
        J[Jaeger]
    end

    G -. Telemetry .-> O
    W -. Telemetry .-> O
    N -. Telemetry .-> O

    O -. Metrics export, if configured .-> P
    P --> GR

    G -. Logs .-> L
    W -. Logs .-> L
    N -. Logs .-> L
    L --> E
    E --> K

    O -. Traces, if configured .-> J
  ```

The diagram represents the intended architecture. Individual observability integrations and frontend-to-backend routing should be verified against the current deployment configuration.

## Order processing workflow

1. A user submits an order through the frontend or API.
2. The API Gateway accepts the request and publishes an event to Kafka.
3. The Order Worker consumes the event.
4. The worker processes the order and interacts with PostgreSQL.
5. The worker publishes an order-completion event.
6. The Notifier consumes the completion event and records the notification outcome.

This design separates the request-handling layer from the asynchronous processing and notification layers.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | API Gateway |
| Python | Order Worker |
| Node.js | Notifier |
| React | Frontend |
| Docker | Containerization |
| Amazon EKS | Managed Kubernetes |
| Amazon ECR | Container image registry |
| Apache Kafka | Event streaming and asynchronous messaging |
| PostgreSQL / Amazon RDS | Relational database |
| Helm | Kubernetes application packaging and configuration |
| Argo CD | GitOps-based deployment reconciliation |
| Terraform | Infrastructure as code |
| GitHub Actions | CI/CD automation |
| OpenTelemetry | Distributed tracing instrumentation and export |
| Prometheus | Metrics collection |
| Grafana | Metrics visualization |
| Elasticsearch and Kibana | Log storage and analysis, where configured |

## Microservices

### 1. API Gateway

**Language:** Go

The API Gateway provides the entry point for order submission. It accepts incoming requests, generates or returns an order identifier, and publishes order events to Kafka.

The gateway uses the `orders.created` topic to communicate with the Order Worker.

### 2. Order Worker

**Language:** Python

The Order Worker consumes order events from Kafka and performs the order-processing workflow.

Its responsibilities include:

- Consuming events from `orders.created`.
- Processing incoming orders.
- Interacting with the PostgreSQL database.
- Publishing completion events to `orders.completed`.
- Recording processing outcomes and failures.
- Producing telemetry for observability.

The worker is configured to use the Kafka broker at `kafka-kafka:9092` within the Kubernetes environment.

### 3. Notifier

**Language:** Node.js

The Notifier consumes events from `orders.completed` and records the notification outcome.

Its logs include the order ID, order status, and whether the notification operation succeeded.

The current implementation's logged notification outcome should not be interpreted as proof of delivery through an external email, SMS, or other customer-facing provider unless that integration is configured and verified.

### 4. Frontend

**Technology:** React

The frontend provides a user interface for interacting with the order management application.

It includes product-related functionality and order-related screens. The frontend uses a shared API module for network and browser-storage operations.

The browser can display order status information, but real status tracking depends on the backend status endpoint being available and correctly routed.

## Kafka Topics

The application uses the following topics:

| Topic | Purpose |
|---|---|
| `orders.created` | Carries newly submitted orders to the Order Worker |
| `orders.completed` | Carries order-processing outcomes to the Notifier |

The application services use the in-cluster Kafka bootstrap address:

```text
kafka-kafka:9092
```

Both topics must exist before the application can complete its intended event flow. Topic creation should be incorporated into the platform setup process so that a fresh deployment does not depend on manual creation.

## Infrastructure and Deployment
Terraform was used to provision the AWS infrastructure required to run the Orderly Platform.

The platform is deployed to Amazon EKS in the `eu-central-1` AWS region.

The main infrastructure and deployment components are:

- Amazon EKS for Kubernetes orchestration.
- Amazon ECR for storing container images.
- Kubernetes Deployments and Services for running application workloads.
- Helm charts for application configuration.
- Argo CD for reconciling Git-managed application state.
- Kafka for asynchronous messaging.
- PostgreSQL / Amazon RDS for relational persistence.

Application workloads run in the `orderly` namespace, while Argo CD runs in the `argocd` namespace.

### Kubernetes namespaces

| Namespace | Purpose |
|---|---|
| `orderly` | Application services and supporting workloads |
| `argocd` | GitOps controller and application management |



## Repository Structure

The following is a high-level representation of the repository. Confirm the actual filenames against the current Git checkout before adding or changing individual paths.

```text
orderly-platform/
├── .github/
│   └── workflows/
│       ├── ci.yml
|       ├── cd.yml
|       ├── destroy.yml
|       ├── observation.yml
│       └── platform-setup.yaml
|
├── argocd/
│   └── apps/
|   └── observability/
│      
|
├── services/
│   ├── api-gateway/
│   ├── order-worker/
│   ├── notifier/
│   └── frontend/
|
├── docs/
|
├── helm-api-gateway/
├── helm-order-worker/
├── helm-notifier/
|
├── k8s/
|
├── observability/
|
|
├── terraform/
|   ├── modules/    
│   └── prod/
│       
└── README.md
```


## Prerequisites

Before running or deploying the application, install and configure the tools required for your chosen workflow.

- Git
- Docker
- AWS CLI
- `kubectl`
- Helm
- Terraform
- An AWS account with appropriate permissions
- Access to the target EKS cluster
- An Amazon ECR repository for each application image
- An operational Kafka deployment with the required topics
- A PostgreSQL database and the required credentials
- Argo CD, if using the GitOps deployment workflow

Some prerequisites apply only to the cloud deployment rather than local development.

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/Zenitugo/orderly-platform.git
cd orderly-platform
```

Review the service-specific instructions and Dockerfiles before building the application images.

### 2. Build the Docker images

Build each service using its actual Dockerfile location.

For example, if the API Gateway Dockerfile is located at `services/api-gateway/Dockerfile`:

```bash
docker build -t orderly-apigateway:local ./services/api-gateway
```

For the Order Worker:

```bash
docker build -t orderly-order-worker:local ./services/order-worker
```

For the Notifier:

```bash
docker build -t orderly-notifier:local ./services/notifier
```

Build the frontend using its Dockerfile and build context if containerization is configured for that service.

These commands create local images. They do not publish images to ECR or deploy workloads to Kubernetes.

Before building, confirm the Dockerfile paths and build requirements in the current checkout.

## Deploying to Amazon EKS

### 1. Run the infra scrip to create the required infrastructure on aws.

### 2. Configure AWS access

Configure the AWS CLI with an identity that has the required permissions.

```bash
aws eks update-kubeconfig \
  --region eu-central-1 \
  --name <EKS_CLUSTER_NAME>
```

Replace `<EKS_CLUSTER_NAME>` with the actual EKS cluster name.

Verify cluster connectivity:

```bash
kubectl get nodes
kubectl get namespaces
```

### 2. Run the Platform-setup Installation Actions Script
The platform-setup.yaml GitHub Actions workflow automates the initial platform setup required to deploy Orderly to Amazon EKS.

### 3. Retrieve ArgoCD Password and Store in Github Secrets
Argo CD provides the GitOps deployment interface for managing the application's desired state from Git.

After Argo CD has been installed, retrieve its initial administrator password from the Kubernetes secret.

```
kubectl -n argocd get secret argocd-initial-admin-secret \
  -o jsonpath="{.data.password}" | base64 -d
echo
```
Run this command in a terminal configured to access the correct EKS cluster, then store in Github Secrets.

### 4.Run the Observation Actions Script
This script deploys all observation tools required for monitoring, loogging and tracing inside the cluster


### 5. Run the CI Workflow (ci.yml)

The CI workflow validates the application code and builds and publishes the container images required by the platform.

Depending on the workflow configuration, its responsibilities include:

1. Code validation: Run the configured linting, checks, and tests.

2. Docker image builds: Build container images for the relevant services.

3. Image security scanning: Scan images for vulnerabilities using the configured scanning tool.

4. Amazon ECR authentication: Authenticate Docker to the appropriate Amazon ECR registry.

5. Image publishing: Tag and push the built images to their ECR repositories.

The CD script automatically starts to run at the completion of the CI script.



### 6. Verify Deployment Through Argo CD
Once the application images have been published and the Git-managed Helm configuration references the correct images, verify that Argo CD reconciles the application deployments.

**Access the Argo CD dashboard**

Port-forward the Argo CD server service to access the dashboard locally:

`kubectl port-forward svc/argocd-server -n argocd 8081:443`

Keep the terminal session open and access the dashboard at:

`http://localhost:8081`

**Check the Kubernetes workloads:**

```bash
kubectl get pods -n orderly
kubectl get deployments -n orderly
kubectl get services -n orderly
```
Confirm that the relevant Argo CD applications are synchronized and healthy through the Argo CD interface or CLI.

If the application is not healthy, inspect the pod events and application logs before proceeding to end-to-end testing.

Inspect logs for individual services:

```bash
kubectl logs -n orderly deployment/order-worker --since=10m
kubectl logs -n orderly deployment/notifier --since=10m
```

## Database and Secrets Management

The Order Worker uses PostgreSQL for order persistence.

For the AWS deployment, Amazon RDS is used as the managed database option rather than running PostgreSQL as an application container inside the EKS cluster.

The database integration requires:

- A reachable RDS endpoint.
- Correct database and username configuration.
- Securely managed credentials.
- Appropriate network connectivity between EKS and RDS.
- Database initialization and schema readiness.
- Application configuration pointing to the managed database rather than a local Docker Compose hostname.

### Secrets Management Approach

Securely managing application secrets is an important part of the Orderly Platform project. Rather than hardcoding sensitive credentials in application code or configuration files, the project explores integrating AWS services with Kubernetes to manage database credentials securely.

For a detailed explanation of the architecture, configuration, and implementation, read my AWS Builder blog:

📖 **[How I Securely Passed Amazon RDS Credentials to an Application Running on Amazon EKS](https://dhebbydavid.hashnode.dev/how-i-securely-passed-amazon-rds-credentials-to-an-application-running-on-amazon-eks)**

## Ingress and Application Load Balancer (ALB)

The Orderly Platform frontend provides a browser-based interface for interacting with the application. To make the application accessible beyond the Kubernetes cluster, an ingress method can route external HTTP/HTTPS traffic to the appropriate Kubernetes services.


To install aws load balancer controller json

  ```bash
  curl -fL https://raw.githubusercontent.com/kubernetes-sigs/aws-load-balancer-controller/v2.14.1/docs/install/iam_policy.json \
  -o aws-load-balancer-controller-policy.json
  ```

### How ingress works

Amazon EKS supports ingress configurations that use the AWS Load Balancer Controller to provision and manage an Application Load Balancer (ALB).

In an ALB-based deployment, the traffic flow is:

```text
User's Browser
      |
      v
Application Load Balancer (ALB)
      |
      v
Kubernetes Ingress Rules
      |
      v
Frontend / API Gateway Services
      |
      v
Order Processing Services
```

The ALB receives external HTTP/HTTPS requests, while the Ingress rules determine how incoming requests are routed to the configured Kubernetes services.

The frontend communicates with the API Gateway to submit orders. The API Gateway then publishes order events to Kafka for asynchronous processing by the Order Worker and Notifier.

Internal services such as Kafka and the Order Worker do not need to be exposed directly to the public internet.


To inspect the Ingress resources, run:

```bash
kubectl get ingress -A
```

The ALB DNS name can be used to access the application when the Ingress is configured for that route. If a custom domain is configured, use the corresponding domain name instead.



## Observability

Observability is an important part of the platform because a successful HTTP response alone does not prove that downstream processing has completed.

The platform uses monitoring, metrics collection, distributed tracing, and centralized logging to provide visibility into application health, service interactions, and background processing.

For detailed implementation notes, configurations, queries, dashboards, and screenshots, see the [Observability Documentation](docs/).




## Testing the Application


### 1. Port-forward the API Gateway

The API Gateway is exposed as a Kubernetes ClusterIP service in the current deployment.

Use port-forwarding for a temporary local test:

```bash
kubectl port-forward -n orderly svc/api-gateway 8080:8080
```

Keep this terminal open.

### 2. Submit an order

In a second terminal, run:

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "cust-001",
    "item": "Led strip",
    "quantity": 5
  }'
```

The API Gateway returns an order identifier and an initial status. For example:

```json
{
  "order_id": "efe99548-c613-4e12-8a3b-16ee5dc14256",
  "status": "pending"
}
```

The initial `pending` status is expected when the request is accepted before asynchronous processing finishes.

### 3. Verify Order Worker processing

```bash
kubectl logs -n orderly deployment/order-worker --since=5m
```

Find the returned order ID and confirm that the worker reports a completed or failed processing outcome.

### 4. Verify the Notifier

```bash
kubectl logs -n orderly deployment/notifier --since=5m
```

Find the same order ID and inspect the notification outcome.

### 5. Test the end-to-end event flow

The expected sequence is:

```text
Order submitted
    ↓
API Gateway accepts request
    ↓
Kafka: orders.created
    ↓
Order Worker processes order
    ↓
PostgreSQL persistence
    ↓
Kafka: orders.completed
    ↓
Notifier consumes event
```

For a complete integration test, verify the order ID across the logs, independently confirm database persistence, and confirm that the status endpoint returns the actual backend status.

## ArgoCD Dashboards
<img width="1920" height="1137" alt="argocd 2" src="https://github.com/user-attachments/assets/e9300db7-1a61-4ad0-8f17-ff7310e1cf98" />
<img width="1920" height="1133" alt="argocd 1" src="https://github.com/user-attachments/assets/d6b16493-fbdb-4e61-9813-d3676ccdd4d1" />
<img width="1920" height="1082" alt="argocd 3" src="https://github.com/user-attachments/assets/339cd20b-493e-4e68-b939-4c367f67e828" />

**Author:** Ugochi Deborah Ukaegbu  
**Programme:** AWS Builders Community Programme — Containers Track  
