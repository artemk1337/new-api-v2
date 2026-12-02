package helper

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// SanitizeProviderQuotaError replaces a confirmed quota error in a provider
// error event while preserving the surrounding protocol payload.
func SanitizeProviderQuotaError(data []byte, eventType, requestID string) ([]byte, string, bool) {
	knownErrorEvent := eventType == "error" || eventType == "response.failed" || eventType == "response.error"
	if !knownErrorEvent && !bytes.Contains(data, []byte(`"error"`)) {
		return nil, "", false
	}
	path := "error"
	if !gjson.GetBytes(data, path).IsObject() {
		streamType := gjson.GetBytes(data, "type").String()
		if eventType == "response.failed" || eventType == "response.error" || streamType == "response.failed" || streamType == "response.error" {
			path = "response.error"
		} else if streamType != "error" && streamType != "upstream_error" && eventType != "error" {
			return nil, "", false
		} else {
			path = ""
		}
	}

	errorPath := path
	if errorPath != "" {
		errorPath += "."
	}
	code := gjson.GetBytes(data, errorPath+"code").String()
	typ := gjson.GetBytes(data, errorPath+"type").String()
	message := gjson.GetBytes(data, errorPath+"message").String()
	if !types.IsProviderQuotaError(code, typ, message) {
		return nil, "", false
	}

	message = types.ProviderUnavailableMessage
	if requestID != "" {
		message = common.MessageWithRequestId(message, requestID)
	}
	diagnostic := "upstream provider quota error: " + common.LocalLogPreview(common.MaskSensitiveInfo(strings.TrimSpace(string(data))))
	publicError, err := common.Marshal(map[string]any{
		"message":     message,
		"type":        "server_error",
		"code":        types.ProviderUnavailableCode,
		"status_code": http.StatusServiceUnavailable,
	})
	if err != nil {
		return nil, "", false
	}
	if path != "" {
		sanitized, err := sjson.SetRawBytes(data, path, publicError)
		if err != nil {
			return nil, "", false
		}
		return sanitized, diagnostic, true
	}

	// Direct image error events have no nested error object. Keep only public
	// event identity and the sanitized error fields.
	publicEvent := map[string]any{
		"error_type":  "server_error",
		"message":     message,
		"code":        types.ProviderUnavailableCode,
		"status_code": http.StatusServiceUnavailable,
	}
	for _, key := range []string{"type", "event_id"} {
		if value := gjson.GetBytes(data, key); value.Exists() {
			publicEvent[key] = value.Value()
		}
	}
	sanitized, err := common.Marshal(publicEvent)
	if err != nil {
		return nil, "", false
	}
	return sanitized, diagnostic, true
}

// SetProviderQuotaStatus sets the HTTP status only while headers are still
// writable. Later SSE errors are represented by their sanitized event.
func SetProviderQuotaStatus(c *gin.Context) {
	if !c.Writer.Written() {
		c.Status(http.StatusServiceUnavailable)
	}
}
