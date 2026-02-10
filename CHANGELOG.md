# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Fixed

- **Grafana Dashboard**: Fix traffic stat queries from `sum(metric)` to `sum(increase(metric[$__range]))` to correctly reflect cumulative traffic over the selected time range instead of showing only the current day's snapshot value

## [0.0.2] - 2026-02-09

### Changed

- **Logging**: Replace `go.uber.org/zap` with `github.com/vincent119/zlogger` across all packages
- **Lifecycle**: Integrate `github.com/vincent119/commons/graceful` for application lifecycle management, replacing manual signal handling
- **Prometheus**: Migrate to `prometheus/client_golang/prometheus/collectors` for process and Go runtime collectors (fix deprecation warnings)
- **Grafana Dashboard**: Clean up datasource and field configurations

## [0.0.1] - 2026-02-09

### Added

- Initial release of Cloudflare TURN Prometheus exporter
- GraphQL-based metrics collection: `egress_bytes_total`, `ingress_bytes_total`, `concurrent_connections`
- Multi-dimensional labels: `account_id`, `key_id`, `datacenter_country`, `datacenter_city`
- Pre-built Grafana dashboard with traffic overview, egress/ingress analysis, and details table
- Kubernetes deployment support via Kustomize and Helm
- Multi-stage Dockerfile for lightweight container image
- Configurable via `config.yaml` or environment variables
- Structured logging with `zap`
- Health check endpoint (`/healthz`)
