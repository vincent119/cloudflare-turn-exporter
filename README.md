# Cloudflare TURN Exporter

[![Go Report Card](https://goreportcard.com/badge/github.com/vincent119/cloudflare-turn-exporter)](https://goreportcard.com/report/github.com/vincent119/cloudflare-turn-exporter)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A Prometheus exporter for Cloudflare TURN (Calls/Realtime) service metrics. extracting `egressBytes`, `ingressBytes`, and `concurrentConnections` via GraphQL API.

Cloudflare TURN 服務監控指標匯出器，透過 GraphQL API 擷取 `egressBytes`、`ingressBytes` 與 `concurrentConnections` 等即時監控數據。

## Features | 功能特性

- 📡 **Real-time Monitoring**: Scrapes metrics from Cloudflare GraphQL API.
- ⚡ **High Performance**: Built with Go, lightweight and fast.
- 🐳 **Docker Ready**: Includes multi-stage Dockerfile.
- ☸️ **Kubernetes Ready**: Ships with Kustomize and Helm charts.
- 📊 **Prometheus Exporter**: Standard `/metrics` endpoint.
- 📝 **Structured Logging**: Powered by `zlogger`.

## Usage | 使用方式

### Prerequisites | 前置需求

You need a Cloudflare API Token with **Account Analytics: Read** permission.
您需要一組具備 **Account Analytics: Read** 權限的 Cloudflare API Token。

#### Token Configuration Steps | Token 設定步驟

1. Go to [User Profile > API Tokens](https://dash.cloudflare.com/profile/api-tokens).
2. Click **Create Token** and select **Custom Token**.
3. **Permissions (權限設定)**:

| Category (類別) | Permission (權限) | Access Level (存取層級) |
|---|---|---|
| Account (帳戶) | Account Analytics (帳戶分析) | Read (讀取) |

4. **Account Resources (帳戶資源)**:
   - Include: **Your Cloudflare Account** (包含：您的 Cloudflare 帳戶)


### Quick Start | 快速開始

Running locally with Go:
使用 Go 本地執行：

```bash
export CF_EXPORTER_CLOUDFLARE_API_TOKEN="your-api-token"
export CF_EXPORTER_CLOUDFLARE_ACCOUNT_ID="your-account-id"

make run
```

Or using Docker:
使用 Docker：

```bash
docker run -d \
  -p 9091:9091 \
  -e CF_EXPORTER_CLOUDFLARE_API_TOKEN="your-api-token" \
  -e CF_EXPORTER_CLOUDFLARE_ACCOUNT_ID="your-account-id" \
  vincent119/cloudflare-turn-exporter
```

The metrics will be available at `http://localhost:9091/metrics`.
監控指標將於 `http://localhost:9091/metrics` 提供。

### Configuration | 設定參數

Configuration can be set via `configs/config.yaml` or environment variables (Priority: Env > Config File > Defaults).
設定可透 `configs/config.yaml` 或環境變數配置（優先級：環境變數 > 設定檔 > 預設值）。

| Env Variable | Default | Description |
|--------------|---------|-------------|
| `CF_EXPORTER_EXPORTER_PORT` | `9091` | Port to listen on. |
| `CF_EXPORTER_EXPORTER_SCRAPE_INTERVAL` | `60s` | Interval to scrape Cloudflare. |
| `CF_EXPORTER_CLOUDFLARE_API_TOKEN` | - | **Required**. Cloudflare API Token. |
| `CF_EXPORTER_CLOUDFLARE_ACCOUNT_ID` | - | **Required**. Cloudflare Account ID. |
| `CF_EXPORTER_LOG_LEVEL` | `info` | Log level (`debug`, `info`, `warn`, `error`). |
| `CF_EXPORTER_LOG_FORMAT` | `json` | Log format (`json` or `console`). |

## Deployment | 部署指南

### Kubernetes (Kustomize)

```bash
# Deploy to Dev
kubectl apply -k deployments/kustomize/overlays/dev

# Deploy to Prod
kubectl apply -k deployments/kustomize/overlays/prod
```

### Kubernetes (Helm)

```bash
helm install cloudflare-turn-exporter deployments/helm/cloudflare-turn-exporter \
  --set cloudflare.apiToken="your-token" \
  --set cloudflare.accountId="your-account-id"
```

## Metrics | 監控指標

| Metric Name | Type | Description |
|-------------|------|-------------|
| `cloudflare_turn_egress_bytes_total` | Gauge | Total bytes sent from TURN servers to clients (last 1m). |
| `cloudflare_turn_ingress_bytes_total` | Gauge | Total bytes received by TURN servers from clients (last 1m). |
| `cloudflare_turn_concurrent_connections` | Gauge | Average number of concurrent connections (last 1m). |

## Development | 開發指南

```bash
# Install dependencies
make init

# Run tests
make test

# Lint code
make lint

# Build binary
make build
```

## License | 授權

MIT License
