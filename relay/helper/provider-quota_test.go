package helper

import (
	"testing"

	"github.com/QuantumNous/new-api/types"
	"github.com/stretchr/testify/require"
)

func TestSanitizeProviderQuotaErrorChatEvent(t *testing.T) {
	input := []byte(`{"error":{"message":"user quota is not enough (request id: upstream-1)","type":"insufficient_quota","code":"local:insufficient_quota"}}`)

	got, diagnostic, ok := SanitizeProviderQuotaError(input, "", "req-1")

	require.True(t, ok)
	require.Contains(t, diagnostic, "local:insufficient_quota")
	require.JSONEq(t, `{"error":{"message":"`+types.ProviderUnavailableMessage+` (request id: req-1)","type":"server_error","code":"service_unavailable","status_code":503}}`, string(got))
}

func TestSanitizeProviderQuotaErrorResponsesFailed(t *testing.T) {
	input := []byte(`{"type":"response.failed","response":{"id":"resp_1","status":"failed","error":{"code":"insufficient_quota","message":"user quota is not enough","type":"server_error"}}}`)

	got, _, ok := SanitizeProviderQuotaError(input, "response.failed", "")

	require.True(t, ok)
	require.JSONEq(t, `{"type":"response.failed","response":{"id":"resp_1","status":"failed","error":{"code":"service_unavailable","message":"`+types.ProviderUnavailableMessage+`","type":"server_error","status_code":503}}}`, string(got))
}

func TestSanitizeProviderQuotaErrorDropsProviderDebugFieldsAndKeepsEventID(t *testing.T) {
	input := []byte(`{"message":"user quota is not enough","event_id":"evt_1","code":"local:insufficient_quota","type":"error","param":"secret","metadata":{"raw":"secret"},"debug":"secret"}`)

	got, _, ok := SanitizeProviderQuotaError(input, "error", "")

	require.True(t, ok)
	require.JSONEq(t, `{"type":"error","event_id":"evt_1","error_type":"server_error","message":"`+types.ProviderUnavailableMessage+`","code":"service_unavailable","status_code":503}`, string(got))
}

func TestSanitizeProviderQuotaErrorDoesNotInspectSuccessfulContent(t *testing.T) {
	input := []byte(`{"choices":[{"delta":{"content":"user quota is not enough"}}]}`)

	got, diagnostic, ok := SanitizeProviderQuotaError(input, "", "")

	require.False(t, ok)
	require.Empty(t, diagnostic)
	require.Nil(t, got)
}

func TestSanitizeProviderQuotaErrorIgnoresNonQuotaErrors(t *testing.T) {
	input := []byte(`{"error":{"message":"invalid request","type":"invalid_request_error","code":"bad_request"}}`)

	got, diagnostic, ok := SanitizeProviderQuotaError(input, "", "")

	require.False(t, ok)
	require.Empty(t, diagnostic)
	require.Nil(t, got)
}
