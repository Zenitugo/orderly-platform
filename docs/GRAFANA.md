# Orderly Observability: Grafana Dashboards

Grafana sits on top of Prometheus and turns the collected metrics into something you can actually read and act on.

Prometheus gathers and stores the data. Grafana is where you look at it for cluster health, namespace resource usage, frontend traffic, and the custom application metrics from the Orderly services.

## How It Fits Together
```
Orderly Microservices

        |
        v
   Prometheus
        |
        v

     Grafana
        |
        v
   Dashboards
        |
        v

Infrastructure and
Application Insights
```


Grafana queries Prometheus using PromQL and displays the results in dashboards.

## Deployment

Grafana is deployed as part of the `kube-prometheus-stack` Helm chart in the `monitoring` namespace. Everything is managed through Argo CD (GitOps).

| Item              | Value                          |
|-------------------|--------------------------------|
| Platform          | Amazon EKS                     |
| Namespace         | `monitoring`                   |
| Chart             | kube-prometheus-stack          |
| Chart version     | 92.14.0                        |
| Data source       | Prometheus                     |
| Access            | Port-forward (for now)         |

### Resource settings

| Resource       | Request | Limit  |
|----------------|---------|--------|
| CPU            | 100m    | —      |
| Memory         | 128Mi   | 512Mi  |

The memory limit was raised from 256Mi to 512Mi after Grafana was getting OOMKilled. That change stopped the repeated restarts.

## Accessing Grafana

**Port-forward the service**:

```bash
kubectl port-forward -n monitoring svc/kube-prometheus-stack-grafana 3000:80
```

Then open:

```
http://localhost:3000

```

Login credentials
- Username: admin
- Password: Retrieve it with:
```bash
kubectl get secret -n monitoring kube-prometheus-stack-grafana \
  -o jsonpath="{.data.admin-password}" | base64 --decode
```

## Connecting Prometheus as a Data Source
If the Prometheus data source is not already configured (or you need to re-add it):
1. In Grafana, go to **Connections → Data sources**.
2. Click **Add data source**.
3. Select **Prometheus**.
4. Under **Prometheus server URL**, enter:
```
http://kube-prometheus-stack-prometheus.monitoring.svc.cluster.local:9090
```
5. Scroll down and click **Save & test**.

If the connection is successful, Grafana will report that the data source is working.

**Prometheus Data Source**:

Grafana is already configured to talk to the in-cluster Prometheus service:
```
http://kube-prometheus-stack-prometheus.monitoring.svc.cluster.local:9090
```
No public exposure of Prometheus is needed.

## Dashboards Currently in Use

### Kubernetes Cluster Overview
Shows overall CPU and memory usage across the cluster, plus resource trends. Useful for spotting cluster-wide pressure.

**In Grafana:**
1. Open Dashboards.
2. Find Kubernetes / Compute Resources / Cluster.
3. Open it.
4. Set the time range to Last 1 hour.
5. Set refresh to 30 seconds, if available.
   
**Screenshots**
<img width="1920" height="1147" alt="observ-graf1" src="https://github.com/user-attachments/assets/5f84daea-f264-4721-bace-b85a7d9022ab" />

<img width="1920" height="1027" alt="observ-graf2" src="https://github.com/user-attachments/assets/057bab06-617b-4739-93b3-050ec809c0ec" />

The Kubernetes Cluster dashboard provides a consolidated view of cluster resource consumption, including CPU and memory utilisation, resource requests and limits, namespace-level memory consumption, and network traffic. These metrics help assess infrastructure capacity and identify workloads that may require resource optimisation.

### Orderly Namespace (Pods)

### Orderly Namespace Dashboard

This dashboard focuses on the pods running in the `orderly` namespace. It shows CPU and memory usage for each service separately, so you can quickly see which workloads are consuming more resources than others.

It also includes network metrics — receive/transmit bandwidth, packet rates, and dropped packets — which helps when you need to understand communication patterns between services.

The views cover:

- API Gateway
- Frontend
- Kafka
- Notifier
- Order Worker

**Screenshots:**
CPU Utilisation by Pod
<img width="1920" height="799" alt="observ-graf3" src="https://github.com/user-attachments/assets/e77c17eb-18ea-45d5-9995-a121361d58f8" />


Memory Utilisation by Pod
<img width="1920" height="811" alt="observ-graf4" src="https://github.com/user-attachments/assets/d4347d65-bdee-4206-8783-7d41cdac7276" />

Network Activity by Pod
<img width="1920" height="1047" alt="observ-graf5" src="https://github.com/user-attachments/assets/cd54f2e6-ac02-4092-ae3c-6a3eebe34e15" />


4. Frontend (Nginx)
Uses metrics from the Nginx Prometheus Exporter:

    | Metric | What it shows |
    | --- | --- |
    | nginx_connections_active | Current active connections |
    | nginx_http_requests_total | Cumulative HTTP requests |
    | rate(nginx_http_requests_total[5m]) | Request rate over 5 minutes |
Gives a clear picture of frontend traffic and connection activity.



5. Application Metrics
Custom metrics exposed by the Orderly services:

    | Metric | Meaning |
    | --- | --- |
    | orders_created_total | Total orders created |
    | orders_rejected_total | Total rejected orders |
    | order_processing_seconds_count | Order processing observations |
    | notification_send_seconds_count | Notification send observations |
    | kafka_consume_errors_total | Kafka consumption errors |
These give insight into business activity and potential issues in the order/notification flow.






## What This Gives Us
- Clear view of cluster and namespace resource usage
- Visibility into frontend traffic patterns
- Tracking of key application metrics (orders, notifications, Kafka errors)
- A single place to look when investigating performance or capacity questions
