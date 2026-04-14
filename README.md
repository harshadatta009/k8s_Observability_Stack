# Kubernetes Observability Stack

This repository contains a complete Infrastructure-as-Code (IaC) setup for deploying a full-stack observability solution within a Kubernetes cluster. 

It was built to demonstrate best practices in site reliability engineering (SRE), utilizing the industry-standard `kube-prometheus-stack` (Prometheus, Grafana, Alertmanager) to monitor cluster resources and application-level SLIs.

## Features

- **Helm-based Deployment**: Leverages the official `kube-prometheus-stack` Helm chart.
- **Dynamic Scrape Configuration**: Uses `ServiceMonitor` to automatically discover and scrape application metrics.
- **Sample Application**: A built-in Go microservice mimicking a production workload by intentionally introducing random latencies (up to 600ms) and an occasional 5% error rate to visualize the RED method (Rate, Errors, Duration).
- **Proactive Alerting**: Custom PromQL rules to trigger Critical and Warning alerts in Alertmanager when Service Level Objectives (e.g., P95 Latency > 500ms, Error Rate > 5%) are breached.
- **Grafana Dashboards as Code**: Pre-configured JSON dashboards injected dynamically into Grafana using Kubernetes `ConfigMaps` and sidecar labeling. Track Pod CPU/Memory metrics and specific Application Latency/SLO metrics instantly.

## Tech Stack

- **Prometheus** (Metrics Storage and Querying via PromQL)
- **Grafana** (Data Visualization)
- **Alertmanager** (Routing and Alerting for breaches)
- **Kubernetes** (Container Orchestration)
- **Helm & Kustomize** (Infrastructure Deployment)
- **Go** (Sample Application)

## How to Setup

### Prerequisites

- A running Kubernetes Cluster (e.g., Minikube, Docker Desktop, k3s, EKS, etc.)
- `kubectl` installed and configured.
- `helm` installed.
- `docker` installed (to build the sample app).

### Installation

To spin up the entire stack, run the deployment script for your operating system:

**For Windows (PowerShell):**
```powershell
.\deploy.ps1
```

**For Linux / macOS (Bash):**
```bash
chmod +x deploy.sh
./deploy.sh
```

This script will:
1. Build the sample application Docker image locally.
2. Install the `kube-prometheus-stack` via Helm to the `monitoring` namespace.
3. Deploy the Sample Application and its `ServiceMonitor`.
4. Deploy the Prometheus Alerts Rules and provision Grafana dashboards using Kustomize.

## Viewing Metrics

### 1. Grafana Dashboards
Expose the Grafana service to your local machine:
```shell
kubectl port-forward svc/monitoring-grafana 8080:80 -n monitoring
```
Then visit `http://localhost:8080` in your browser. (Default login is `admin` / `prom-operator` unless generated otherwise by the Helm chart). Wait up to 2 minutes for Prometheus to start scraping metrics. 

Navigate to `Dashboards -> General` in Grafana. You will see two pre-provisioned dashboards:
* **Sample App - RED Metrics**
* **Pod Level Metrics**

### 2. Prometheus
Expose the Prometheus dashboard:
```shell
kubectl port-forward svc/monitoring-kube-prometheus-prometheus 9090:9090 -n monitoring
```
Visit `http://localhost:9090`. Navigate to `Status -> Targets` to ensure the `observability-sample-app` target is `UP`.

### 3. Alertmanager
Expose Alertmanager:
```shell
kubectl port-forward svc/monitoring-kube-prometheus-alertmanager 9093:9093 -n monitoring
```
Visit `http://localhost:9093` to see if your custom alerts (`HighErrorRate` or `HighLatencyP95`) are firing.

## Simulating Traffic for Alerting

You can generate traffic locally to the sample service to trigger the `HighErrorRate` and `HighLatencyP95` alerts. 

```shell
kubectl port-forward svc/observability-sample-app-svc 8081:80
```

Now, repeatedly hit the endpoint:
```shell
curl http://localhost:8081
```

The sample app has hardcoded logic to return occasional 500 errors and simulate slow network latency. After about 5 minutes, these alerts will fire in Alertmanager!
