# Orderly Observability: Prometheus Setup

This document records how Prometheus was set up and validated for the Orderly platform on Amazon EKS.

The goal was straightforward: collect useful metrics from the application services and the Kubernetes infrastructure so we can see service health, request activity, and resource usage over time.

## What’s Being Monitored

Prometheus scrapes metrics from these Orderly services (all running in the `orderly` namespace):

| Service       | Language / Runtime      | Metrics Source                  |
|---------------|-------------------------|---------------------------------|
| Frontend      | Nginx                   | Nginx Prometheus Exporter (sidecar) |
| API Gateway   | Go                      | Application metrics             |
| Notifier      | Node.js                 | Application + runtime metrics   |
| Order Worker  | Python                  | Application + runtime metrics   |

Infrastructure targets (Kubernetes API, CoreDNS, kubelet, cAdvisor, etc.) are also scraped automatically by the kube-prometheus-stack.

All four application targets currently show **UP** in the Prometheus Targets page.

## Metrics We’re Collecting

- **Frontend**: Active Nginx connections, total HTTP requests
- **Backend services**: Orders created, notification send duration, order processing duration, Kafka consumption errors
- **Runtime**: Memory usage, garbage collection (Go, Node.js, Python)
- **Infrastructure**: Pod CPU usage, scrape target availability

### Checking the Targets

To inspect what Prometheus is currently scraping, port-forward the service:

```bash
kubectl port-forward -n monitoring svc/kube-prometheus-stack-prometheus 9090:9090
```

Then open
```
http://localhost:9090/targets
```

### Useful PromQL queries

**Active Nginx connections**
```promql
nginx_connections_active
```

**Total HTTP requests handled by the frontend**
```promql
nginx_http_requests_total
```

**Request rate over the last 5 minutes**
```promql
rate(nginx_http_requests_total[5m])
```

**Whether a scrape target is up**
```promql
up
```

**CPU usage by pod**
```promql
sum(rate(container_cpu_usage_seconds_total{container!="", container!="POD"}[5m])) by (pod)
```


## How It Was Deployed
- Cluster: Amazon EKS
- Namespace: monitoring
- Tooling: kube-prometheus-stack (deployed via GitOps with Argo CD)
- Prometheus version: v3.15.1-distroless

Prometheus itself was healthy from the start (1/1 ready, reconciled, available). Infrastructure targets were scraping correctly almost immediately. Application metrics took a bit more work.

## Frontend Monitoring (Nginx Prometheus Exporter)
The backend services already exposed metrics. The frontend was different; it only served static content through Nginx, so it had no application-level /metrics endpoint.

**Solution**: `Added the Nginx Prometheus Exporter as a sidecar container within the frontend deployment.`

### How it works
1. Nginx exposes basic stats via the stub_status module on port 8080.
2. The exporter sidecar (v1.5.4) scrapes http://127.0.0.1:8080/stub_status.
3. The exporter serves Prometheus-formatted metrics on port 9113.
4. A ServiceMonitor tells Prometheus to scrape the metrics port every 30 seconds.

## Kubernetes changes
The frontend Service was updated to expose both ports:
| Port name | Port | Purpose |
| --- | --- | --- |
| http | 8080 | Normal web traffic |
| metrics | 9113 | Nginx exporter metrics |

ServiceMonitor key settings:
- **Namespace**: orderly
- **Selector**: app.kubernetes.io/name: frontend
- **Port**: metrics
- **Path**: /metrics
- **Interval**: 30s


## Outcome
The Nginx Prometheus Exporter was successfully integrated into the Orderly frontend deployment.

Prometheus now collects frontend Nginx metrics alongside metrics from the backend services. This extends the platform's observability coverage and provides visibility into frontend connection activity and HTTP request traffic.

### Testing with Prometheus
**Screenshot 1:  Prometheus Target Health**

<img width="1920" height="1134" alt="observ-prom1" src="https://github.com/user-attachments/assets/272a407f-8a9c-4f9d-887a-96a79219b976" />

Prometheus successfully discovers and scrapes all four Orderly application services: API Gateway, Frontend, Notifier, and Order Worker. Each target displays `1/1 up`, confirming successful metric collection from all four endpoints.



**Screenshot 2: Nginx Active Connections**
<img width="1920" height="1129" alt="observ-prom2" src="https://github.com/user-attachments/assets/9bfe7ddd-4236-4c30-b533-046c221c8df7" />

The `nginx_connections_active` metric displays the number of active connections handled by the Nginx frontend. The graph shows changes in active connections over the selected one-hour period, demonstrating that frontend connection activity is being monitored.


**Screenshot 3: Total HTTP Requests**
<img width="1920" height="1200" alt="observ-prom3" src="https://github.com/user-attachments/assets/0a7159d9-4f16-4b00-b5e6-95228040df25" />

The `nginx_http_requests_total` counter increases over time, recording the cumulative number of HTTP requests handled by the frontend. This confirms that request activity is being collected by the Nginx Prometheus Exporter.




**Screenshot 4: HTTP Request Rate**
<img width="1920" height="1200" alt="observ-prom4" src="https://github.com/user-attachments/assets/e4ab8eba-87a0-4a65-bea8-928cb539a94c" />

The query `rate(nginx_http_requests_total[5m])` calculates the average HTTP requests per second over a five-minute window. The graph shows fluctuations in request traffic, making it useful for observing frontend traffic patterns.








