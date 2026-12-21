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


### Frontend Monitoring

The frontend is monitored through the Nginx Prometheus exporter. Prometheus scrapes the metrics, and Grafana displays them so you can see connection activity and request traffic over time.

**Metrics in use:**

| Metric | What it shows |
|--------|---------------|
| `nginx_connections_active` | Current number of active client connections |
| `nginx_http_requests_total` | Total HTTP requests handled by Nginx (cumulative) |
| `rate(nginx_http_requests_total[5m])` | Average requests per second over the last 5 minutes |

**Active Nginx Connections**  
Shows how many connections Nginx is currently handling. Useful for spotting sudden spikes or drops in client traffic.

<img width="1920" height="1035" alt="observ-graf6" src="https://github.com/user-attachments/assets/5c0b8169-1fa1-4af9-9771-02e8a5286114" />


**Total HTTP Requests**  
A running counter of every request the frontend has processed. It only goes up, so it gives a clear sense of overall traffic volume.


<img width="1920" height="992" alt="observ-graf7" src="https://github.com/user-attachments/assets/36909b66-793f-4f32-b08a-5fd41b828c1e" />


**HTTP Request Rate**  
Uses the 5-minute rate to show how busy the frontend is right now. This is more useful than the raw counter when you want to see traffic patterns change over time.

<img width="1920" height="1051" alt="observ-graf8" src="https://github.com/user-attachments/assets/188b0f86-4816-418f-8c4b-30cdd4e1ef21" />


Together these panels give a practical view of frontend load and activity, sitting alongside the Kubernetes resource metrics.

### Application Metrics

In addition to infrastructure and frontend metrics, the Orderly services expose a few custom application metrics. These give visibility into actual business activity; orders, notifications, and Kafka errors.

**Metrics currently exposed:**

| Service       | Metric                          | Type      | What it tracks                          |
|---------------|---------------------------------|-----------|-----------------------------------------|
| API Gateway   | `orders_created_total`          | Counter   | Total orders created                    |
| API Gateway   | `orders_rejected_total`         | Counter   | Total orders rejected                   |
| Order Worker  | `order_processing_seconds`      | Histogram | Duration of order processing            |
| Notifier      | `notification_send_seconds`     | Histogram | Duration of notification sending        |
| Kafka         | `kafka_consume_errors_total`    | Counter   | Errors while consuming Kafka messages   |

**Useful queries in Grafana**

```promql
orders_created_total
orders_rejected_total
order_processing_seconds_count
notification_send_seconds_count
kafka_consume_errors_total
```

## What This Gives Us
- Clear view of cluster and namespace resource usage
- Visibility into frontend traffic patterns
- Tracking of key application metrics (orders, notifications, Kafka errors)
- A single place to look when investigating performance or capacity questions
