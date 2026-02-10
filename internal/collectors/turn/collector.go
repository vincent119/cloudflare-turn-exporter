package turn

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/vincent119/zlogger"

	"github.com/vincent119/cloudflare-turn-exporter/internal/collectors/turn/domain"
	"github.com/vincent119/cloudflare-turn-exporter/internal/infra/cloudflare"
)

const (
	Namespace = "cloudflare_turn"
)

// 維度標籤名稱
var dimensionLabels = []string{"account_id", "key_id", "datacenter_country", "datacenter_city"}

type Collector struct {
	client    *cloudflare.Client
	logger    *zlogger.Logger
	accountID string

	egressBytes  *prometheus.Desc
	ingressBytes *prometheus.Desc
	connections  *prometheus.Desc
}

func NewCollector(client *cloudflare.Client, logger *zlogger.Logger, accountID string) *Collector {
	return &Collector{
		client:    client,
		logger:    logger,
		accountID: accountID,
		egressBytes: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "", "egress_bytes_total"),
			"Total bytes sent from TURN servers to clients",
			dimensionLabels, nil,
		),
		ingressBytes: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "", "ingress_bytes_total"),
			"Total bytes received by TURN servers from clients",
			dimensionLabels, nil,
		),
		connections: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "", "concurrent_connections"),
			"Average number of concurrent connections (5-minute interval)",
			dimensionLabels, nil,
		),
	}
}

func (c *Collector) Name() string {
	return "turn"
}

func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.egressBytes
	ch <- c.ingressBytes
	ch <- c.connections
}

func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 查詢過去 24 小時的資料，以日期為單位聚合
	// 使用當天日期以獲取累積資料
	now := time.Now().UTC()
	today := now.Format("2006-01-02")

	c.logger.Debug("collecting turn metrics",
		zlogger.String("date", today),
	)

	// GraphQL 查詢：包含維度欄位
	query := `
		query ($accountTag: string, $date: string) {
		  viewer {
			accounts(filter: {accountTag: $accountTag}) {
			  callsTurnUsageAdaptiveGroups(
				filter: {
				  date_geq: $date,
				  date_leq: $date
				},
				limit: 100
				orderBy: [sum_egressBytes_DESC]
			  ) {
				dimensions {
				  keyId
				  datacenterCountry
				  datacenterCity
				}
				sum {
				  egressBytes
				  ingressBytes
				}
				avg {
				  concurrentConnectionsFiveMinutes
				}
			  }
			}
		  }
		}
	`

	variables := map[string]interface{}{
		"accountTag": c.accountID,
		"date":       today,
	}

	var resp domain.TurnAdaptiveGroupsResponse
	if err := c.client.Query(ctx, query, variables, &resp); err != nil {
		c.logger.Error("failed to query cloudflare turn metrics", zlogger.Err(err))
		return
	}

	if len(resp.Errors) > 0 {
		c.logger.Error("cloudflare api returned errors", zlogger.String("error", resp.Errors[0].Message))
		return
	}

	if len(resp.Data.Viewer.Accounts) == 0 {
		c.logger.Debug("no account data found in response")
		return
	}

	groups := resp.Data.Viewer.Accounts[0].TurnAdaptiveGroups
	if len(groups) == 0 {
		c.logger.Debug("no turn groups found", zlogger.String("account", c.accountID))
		return
	}

	c.logger.Debug("metrics found", zlogger.Int("groups", len(groups)))

	// 為每個維度組合發出指標
	for _, group := range groups {
		labels := []string{
			c.accountID,
			defaultIfEmpty(group.Dimensions.KeyID, "unknown"),
			defaultIfEmpty(group.Dimensions.DatacenterCountry, "unknown"),
			defaultIfEmpty(group.Dimensions.DatacenterCity, "unknown"),
		}

		// 使用 CounterValue 表示累積值
		ch <- prometheus.MustNewConstMetric(
			c.egressBytes, prometheus.CounterValue,
			group.Sum.EgressBytes, labels...,
		)
		ch <- prometheus.MustNewConstMetric(
			c.ingressBytes, prometheus.CounterValue,
			group.Sum.IngressBytes, labels...,
		)
		// 連線數維持 GaugeValue（平均值，非累積）
		ch <- prometheus.MustNewConstMetric(
			c.connections, prometheus.GaugeValue,
			group.Avg.ConcurrentConnections, labels...,
		)
	}
}

func defaultIfEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
