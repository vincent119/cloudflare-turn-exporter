package domain

// TurnAdaptiveGroupsResponse 代表 callsTurnUsageAdaptiveGroups GraphQL 查詢的回應結構
type TurnAdaptiveGroupsResponse struct {
	Data struct {
		Viewer struct {
			Accounts []struct {
				TurnAdaptiveGroups []TurnGroup `json:"callsTurnUsageAdaptiveGroups"`
			} `json:"accounts"`
		} `json:"viewer"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// TurnGroup 代表單個時間區間的 TURN 使用資料（含維度）
type TurnGroup struct {
	Dimensions struct {
		DatetimeFiveMinutes string `json:"datetimeFiveMinutes"`
		KeyID               string `json:"keyId"`
		DatacenterCountry   string `json:"datacenterCountry"`
		DatacenterCity      string `json:"datacenterCity"`
	} `json:"dimensions"`
	Sum struct {
		EgressBytes  float64 `json:"egressBytes"`
		IngressBytes float64 `json:"ingressBytes"`
	} `json:"sum"`
	Avg struct {
		ConcurrentConnections float64 `json:"concurrentConnectionsFiveMinutes"`
	} `json:"avg"`
}
