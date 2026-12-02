package model

import (
	"net/http"

	"github.com/QuantumNous/new-api/types"
)

func maskUserQuotaDiagnostics(log *Log, other map[string]any) {
	adminInfo, _ := other["admin_info"].(map[string]any)
	marked, _ := adminInfo["provider_quota"].(bool)
	typ := stringValue(other, "error_type")
	charged, _ := other["charged_on_error"].(bool)
	provider := typ == string(types.ErrorTypeOpenAIError) || typ == string(types.ErrorTypeClaudeError) ||
		typ == string(types.ErrorTypeUpstreamError) || (typ == "" && charged)
	raw := stringValue(other, "raw_error")
	if marked || (provider && types.IsProviderQuotaError(stringValue(other, "error_code"), typ, log.Content+" "+raw)) {
		if log.Type == LogTypeError || types.IsProviderQuotaError("", "", log.Content) {
			log.Content = types.ProviderUnavailableMessage
		}
		maskProviderDiagnostic(other)
	}

	groups, _ := other["auto_failed_groups"].([]any)
	for _, item := range groups {
		group, _ := item.(map[string]any)
		if types.IsProviderQuotaError(stringValue(group, "error_code"), "", stringValue(group, "message")) {
			maskProviderDiagnostic(group)
		}
	}

	if stringValue(other, "task_id") != "" {
		reason := stringValue(other, "reason")
		if reason != "" && types.IsProviderQuotaErrorBody([]byte(reason)) {
			other["reason"] = types.ProviderUnavailableMessage
		}
	}
}

func stringValue(fields map[string]any, key string) string {
	value, _ := fields[key].(string)
	return value
}

func maskProviderDiagnostic(fields map[string]any) {
	fields["error_code"] = types.ProviderUnavailableCode
	fields["status_code"] = http.StatusServiceUnavailable
	if _, ok := fields["error_type"]; ok {
		fields["error_type"] = "server_error"
	}
	delete(fields, "raw_error")
	delete(fields, "message")
}
