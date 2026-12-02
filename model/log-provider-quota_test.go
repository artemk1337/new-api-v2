package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProviderQuotaUserLogReadMasksDiagnosticsAndKeepsAdminRecord(t *testing.T) {
	truncateTables(t)
	stored := Log{
		UserId:  1,
		Type:    LogTypeError,
		Content: "status_code=429, account has insufficient quota",
		Quota:   0,
		Other: common.MapToJsonStr(map[string]interface{}{
			"error_type":       "upstream_error",
			"error_code":       "insufficient_quota",
			"status_code":      429,
			"raw_error":        "account has insufficient quota",
			"charged_on_error": true,
			"admin_info": map[string]interface{}{
				"provider_quota": true,
			},
			"auto_failed_groups": []interface{}{
				map[string]interface{}{"group": "default", "error_code": "insufficient_quota", "status_code": 429},
				map[string]interface{}{"group": "fallback", "error_code": "rate_limited", "status_code": 429},
			},
		}),
	}
	require.NoError(t, LOG_DB.Create(&stored).Error)

	userLogs, total, err := GetUserLogs(1, LogTypeUnknown, 0, 0, "", "", 0, 10, "", "", "")
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, userLogs, 1)
	assert.Equal(t, types.ProviderUnavailableMessage, userLogs[0].Content)
	assert.Equal(t, stored.Quota, userLogs[0].Quota)
	var publicOther map[string]interface{}
	require.NoError(t, common.Unmarshal([]byte(userLogs[0].Other), &publicOther))
	assert.Equal(t, types.ProviderUnavailableCode, publicOther["error_code"])
	assert.Equal(t, "server_error", publicOther["error_type"])
	assert.Equal(t, float64(503), publicOther["status_code"])
	assert.NotContains(t, publicOther, "raw_error")
	assert.NotContains(t, publicOther, "admin_info")
	assert.NotContains(t, userLogs[0].Other, "insufficient_quota")
	assert.NotContains(t, userLogs[0].Other, "account has insufficient quota")
	assert.Contains(t, userLogs[0].Other, "charged_on_error")
	assert.Contains(t, userLogs[0].Other, "auto_failed_groups")
	assert.Contains(t, userLogs[0].Other, "fallback")
	assert.Contains(t, userLogs[0].Other, "rate_limited")
	assert.Contains(t, userLogs[0].Other, `"status_code":429`)

	adminLogs, _, err := GetAllLogs(LogTypeUnknown, 0, 0, "", "", "", 0, 10, 0, "", "", "")
	require.NoError(t, err)
	require.Len(t, adminLogs, 1)
	assert.Equal(t, stored.Content, adminLogs[0].Content)
	assert.Equal(t, stored.Other, adminLogs[0].Other)
}

func TestProviderQuotaHistoricalAndAutoFailedGroupLogsAreMasked(t *testing.T) {
	tests := []struct {
		name   string
		log    Log
		masked bool
		quota  int
	}{
		{
			name: "historical gateway relay rejection",
			log: Log{
				Type:    LogTypeError,
				Content: "status_code=403, user quota is not enough (request id: supplier-id)",
				Other:   `{"error_type":"openai_error","error_code":"local:insufficient_quota","status_code":403}`,
			},
			masked: true,
		},
		{
			name: "historical raw provider diagnostic",
			log: Log{
				Type:    LogTypeError,
				Content: "provider error",
				Other: common.MapToJsonStr(map[string]interface{}{
					"error_type": "openai_error",
					"raw_error":  "You exceeded your current quota.",
				}),
			},
			masked: true,
			quota:  0,
		},
		{
			name: "charged on error",
			log: Log{
				Type:    LogTypeConsume,
				Content: "request failed after dispatch",
				Quota:   125,
				Other: common.MapToJsonStr(map[string]interface{}{
					"charged_on_error": true,
					"error_code":       "insufficient_quota",
					"status_code":      429,
				}),
			},
			masked: true,
			quota:  125,
		},
		{
			name: "auto failed group",
			log: Log{
				Type:    LogTypeConsume,
				Content: "request completed using fallback group",
				Quota:   80,
				Other: common.MapToJsonStr(map[string]interface{}{
					"auto_failed_groups": []interface{}{
						map[string]interface{}{"group": "first", "error_code": "insufficient_quota", "status_code": 429},
					},
				}),
			},
			masked: true,
			quota:  80,
		},
		{
			name: "task refund reason",
			log: Log{
				Type:    LogTypeRefund,
				Content: "Task failed; refunded 80 quota",
				Quota:   -80,
				Other: common.MapToJsonStr(map[string]interface{}{
					"task_id": "task_123",
					"reason":  "Provider error: insufficient quota",
				}),
			},
			quota: -80,
		},
		{
			name: "local wallet quota",
			log: Log{
				Type:    LogTypeError,
				Content: "insufficient quota",
				Other: common.MapToJsonStr(map[string]interface{}{
					"error_type":       "new_api_error",
					"error_code":       "insufficient_quota",
					"charged_on_error": true,
				}),
			},
			masked: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			originalContent := test.log.Content
			originalOther := test.log.Other
			formatUserLogs([]*Log{&test.log}, 0)
			if test.masked {
				if test.name == "auto failed group" || test.name == "charged on error" {
					assert.Equal(t, originalContent, test.log.Content)
					assert.NotContains(t, test.log.Other, "insufficient_quota")
					assert.Contains(t, test.log.Other, "service_unavailable")
					assert.Contains(t, test.log.Other, `"status_code":503`)
				} else {
					assert.Equal(t, types.ProviderUnavailableMessage, test.log.Content)
					assert.NotContains(t, test.log.Other, "insufficient_quota")
					assert.NotContains(t, test.log.Other, "You exceeded your current quota")
				}
			} else {
				assert.Equal(t, originalContent, test.log.Content)
				if test.name == "task refund reason" {
					assert.NotContains(t, test.log.Other, "Provider error: insufficient quota")
					assert.Contains(t, test.log.Other, types.ProviderUnavailableMessage)
				} else {
					assert.JSONEq(t, originalOther, test.log.Other)
				}
			}
			assert.Equal(t, test.quota, test.log.Quota)
		})
	}
}
