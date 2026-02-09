package main

import (
	"context"
	"fmt"
	"os"

	"github.com/vincent119/cloudflare-turn-exporter/internal/infra/cloudflare"
)

func main() {
	token := os.Getenv("CF_EXPORTER_CLOUDFLARE_API_TOKEN")
	accountID := os.Getenv("CF_EXPORTER_CLOUDFLARE_ACCOUNT_ID")

	if token == "" || accountID == "" {
		fmt.Println("Missing credentials")
		return
	}

	client := cloudflare.NewClient(token, accountID)
	ctx := context.Background()

	// 1. Get the type name of callsTurnUsageAdaptiveGroups field in Account
	query1 := `
		query {
		  __type(name: "Account") {
			fields {
			  name
			  type {
				name
				ofType {
				  name
				  ofType {
					name
				  }
				}
			  }
			}
		  }
		}
	`

	type TypeResp struct {
		Name   string `json:"name"`
		OfType *struct {
			Name   string `json:"name"`
			OfType *struct {
				Name string `json:"name"`
			} `json:"ofType"`
		} `json:"ofType"`
	}

	var resp1 struct {
		Data struct {
			Type struct {
				Fields []struct {
					Name string   `json:"name"`
					Type TypeResp `json:"type"`
				} `json:"fields"`
			} `json:"__type"`
		} `json:"data"`
	}

	if err := client.Query(ctx, query1, nil, &resp1); err != nil {
		panic(err)
	}

	var targetTypeName string
	targetField := "callsTurnUsageAdaptiveGroups"

	for _, f := range resp1.Data.Type.Fields {
		if f.Name == targetField {
			// Unwind type wrapper (List -> NonNull -> Type or similar)
			t := f.Type
			if t.Name != "" {
				targetTypeName = t.Name
			} else if t.OfType != nil && t.OfType.Name != "" {
				targetTypeName = t.OfType.Name
			} else if t.OfType != nil && t.OfType.OfType != nil && t.OfType.OfType.Name != "" {
				targetTypeName = t.OfType.OfType.Name
			}
			break
		}
	}

	if targetTypeName == "" {
		fmt.Println("Could not find type for field", targetField)
		return
	}

	fmt.Printf("Type for %s is %s. Querying fields...\n", targetField, targetTypeName)

	// 2. Query fields of that type
	query2 := fmt.Sprintf(`
		query {
		  __type(name: "%s") {
			fields {
			  name
			  type {
				name
				ofType {
				  name
				}
			  }
			}
		  }
		}
	`, targetTypeName)

	var resp2 struct {
		Data struct {
			Type struct {
				Fields []struct {
					Name string `json:"name"`
					Type struct {
						Name   string `json:"name"`
						OfType *struct {
							Name string `json:"name"`
						} `json:"ofType"`
					} `json:"type"`
				} `json:"fields"`
			} `json:"__type"`
		} `json:"data"`
	}

	if err := client.Query(ctx, query2, nil, &resp2); err != nil {
		panic(err)
	}

	for _, f := range resp2.Data.Type.Fields {
		fmt.Printf("- %s (Type: %s)\n", f.Name, getTypeName(f.Type.Name, f.Type.OfType))
		// If it is sum or avg, query their fields too (simplified nested check)
		if f.Name == "sum" || f.Name == "avg" {
			subTypeName := getTypeName(f.Type.Name, f.Type.OfType)
			printSubFields(ctx, client, subTypeName, f.Name)
		}
	}
}

func getTypeName(name string, ofType *struct{ Name string `json:"name"` }) string {
	if name != "" {
		return name
	}
	if ofType != nil {
		return ofType.Name
	}
	return "unknown"
}

func printSubFields(ctx context.Context, client *cloudflare.Client, typeName, prefix string) {
	query := fmt.Sprintf(`
		query {
		  __type(name: "%s") {
			fields {
			  name
			}
		  }
		}
	`, typeName)

	var resp struct {
		Data struct {
			Type struct {
				Fields []struct {
					Name string `json:"name"`
				} `json:"fields"`
			} `json:"__type"`
		} `json:"data"`
	}

	if err := client.Query(ctx, query, nil, &resp); err != nil {
		fmt.Printf("  Failed to query subfields for %s: %v\n", typeName, err)
		return
	}

	for _, f := range resp.Data.Type.Fields {
		fmt.Printf("  %s.%s\n", prefix, f.Name)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && search(s, substr)
}

func search(s, substr string) bool {
	// Simple containment check (case sensitive as per keywords list)
	// In real impl we might want strings.Contains but I'll strict to standard lib imported
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
