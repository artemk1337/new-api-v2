package types

import (
	"strings"

	"github.com/tidwall/gjson"
)

const (
	ProviderUnavailableCode    = "service_unavailable"
	ProviderUnavailableMessage = "The service is temporarily unavailable. Please try again later."
)

// IsProviderQuotaError recognizes billing rejections in a provider's error fields.
// Callers must establish that the error came from a provider before using it.
func IsProviderQuotaError(code, typ, message string) bool {
	for _, field := range []string{code, typ, message} {
		switch strings.TrimPrefix(strings.ToLower(strings.TrimSpace(field)), "local:") {
		case "insufficient_quota", "insufficient_user_quota", "quota_not_enough", "insufficient_balance", "insufficientbalance",
			"insufficient_credits", "billing_hard_limit_reached", "credit_balance_too_low":
			return true
		}
	}
	message = strings.ToLower(message)
	for _, phrase := range []string{
		"user quota is not enough", "insufficient quota", "insufficient user quota",
		"insufficient credits", "insufficient balance", "credit balance is too low",
		"you exceeded your current quota", "billing hard limit has been reached",
		"requires more credits", "user quota is insufficient",
		"余额不足", "用户额度不足", "недостаточно средств",
	} {
		if strings.Contains(message, phrase) {
			return true
		}
	}
	return false
}

// ProviderQuotaErrorFromBody reads error fields only. A provider can echo
// user prompts and generated text elsewhere in the same response.
func ProviderQuotaErrorFromBody(body []byte) *OpenAIError {
	value := gjson.ParseBytes(body)
	for _, path := range []string{"error", "response.error", "data.error", "output", ""} {
		obj := value
		if path != "" {
			obj = value.Get(path)
		}
		if obj.Type == gjson.String {
			if path != "output" && IsProviderQuotaError("", "", obj.Str) {
				return &OpenAIError{Message: obj.Str}
			}
			continue
		}
		if !obj.IsObject() {
			continue
		}
		code, typ := obj.Get("code").String(), obj.Get("type").String()
		if code == "" {
			code = obj.Get("error_code").String()
		}
		if code == "" {
			code = obj.Get("err_code").String()
		}
		for _, key := range []string{"message", "msg", "reason", "detail", "description"} {
			message := obj.Get(key)
			if message.Type == gjson.String && IsProviderQuotaError(code, typ, message.Str) {
				return &OpenAIError{Code: code, Type: typ, Message: message.Str}
			}
		}
		if IsProviderQuotaError(code, typ, "") {
			return &OpenAIError{Code: code, Type: typ, Message: strings.TrimSpace(code + " " + typ)}
		}
	}
	if !gjson.ValidBytes(body) {
		message := strings.TrimSpace(string(body))
		if IsProviderQuotaError(message, "", message) {
			return &OpenAIError{Message: message}
		}
	}
	return nil
}

func IsProviderQuotaErrorBody(body []byte) bool {
	return ProviderQuotaErrorFromBody(body) != nil
}

func (e *NewAPIError) IsProviderQuotaError() bool {
	// Local wallet and token rejections have ErrorTypeNewAPIError, even when
	// their wire format and code are identical to a provider's rejection.
	switch e.GetErrorType() {
	case ErrorTypeOpenAIError:
		oai, _ := e.RelayError.(OpenAIError)
		return IsProviderQuotaError(string(e.errorCode), oai.Type, oai.Message)
	case ErrorTypeClaudeError:
		return IsProviderQuotaError(string(e.errorCode), "", e.Error())
	}
	return false
}
