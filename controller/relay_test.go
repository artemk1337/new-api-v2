package controller

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/claude"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRespondTaskErrorUsesEnglishGroupSaturationMessage(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	respondTaskError(ctx, &dto.TaskError{
		Code:       "429",
		Message:    "upstream overloaded",
		StatusCode: http.StatusTooManyRequests,
	})

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	assert.JSONEq(t, `{
		"code": "429",
		"message": "The upstream load for the current group is saturated. Please try again later or switch to another group.",
		"data": null
	}`, recorder.Body.String())
}

func TestRelayDisplayErrorMessageNormalizesKnownUpstreamErrors(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		message    string
		expected   string
	}{
		{
			name:       "group upstream saturated",
			statusCode: http.StatusTooManyRequests,
			message:    "当前分组上游负载已饱和，请稍后再试 (request id: upstream)",
			expected:   relayGroupUpstreamSaturatedMessage,
		},
		{
			name:       "model upstream saturated",
			statusCode: http.StatusTooManyRequests,
			message:    "当前模型gpt-image-1.5上游已饱和, 请稍后再试! (request id: upstream)",
			expected:   relayGroupUpstreamSaturatedMessage,
		},
		{
			name:       "credentials concurrency",
			statusCode: http.StatusTooManyRequests,
			message:    "所有可用凭据均已达到并发上限，请稍后重试。 [up_rate_limit]",
			expected:   relayCredentialsConcurrencyMessage,
		},
		{
			name:       "empty upstream response",
			statusCode: http.StatusBadRequest,
			message:    "未接收到上游响应内容（traceid: abc）",
			expected:   relayNoUpstreamContentMessage,
		},
		{
			name:       "no upstream token",
			statusCode: http.StatusBadRequest,
			message:    "没有可用token（traceid: abc）",
			expected:   relayNoUpstreamTokenMessage,
		},
		{
			name:       "empty model content",
			statusCode: http.StatusInternalServerError,
			message:    "模型返回内容为空",
			expected:   relayEmptyModelContentMessage,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := types.NewErrorWithStatusCode(errors.New(test.message), types.ErrorCodeBadResponse, test.statusCode)

			message, normalized := relayDisplayErrorMessage(err)

			require.True(t, normalized)
			assert.Equal(t, test.expected, message)
		})
	}
}

func TestRelayErrorLogContentNormalizesAndKeepsRawDiagnostic(t *testing.T) {
	err := types.NewErrorWithStatusCode(
		errors.New("当前分组上游负载已饱和，请稍后再试 (request id: upstream)"),
		types.ErrorCodeBadResponseStatusCode,
		http.StatusTooManyRequests,
	)

	content, rawDiagnostic, normalized := relayErrorLogContent(err)

	require.True(t, normalized)
	assert.Equal(t, "status_code=429, "+relayGroupUpstreamSaturatedMessage, content)
	assert.Equal(t, "status_code=429, 当前分组上游负载已饱和，请稍后再试 (request id: upstream)", rawDiagnostic)
}

func TestPrepareRelayResponseErrorUpdatesOpenAIRelayMessage(t *testing.T) {
	err := types.WithOpenAIError(types.OpenAIError{
		Message: "当前分组上游负载已饱和，请稍后再试",
		Type:    "upstream_error",
		Code:    "429",
	}, http.StatusTooManyRequests)

	err = prepareRelayResponseError(err, "req-1")

	openAIError := err.ToOpenAIError()
	assert.Equal(t, relayGroupUpstreamSaturatedMessage+" (request id: req-1)", openAIError.Message)
	assert.False(t, strings.Contains(openAIError.Message, "当前分组"))
}

func TestPrepareRelayResponseErrorKeepsEnglishChannelUnavailableMessage(t *testing.T) {
	err := types.NewErrorWithStatusCode(
		errors.New("No available channel for model gpt-5.2 under group 限时特价"),
		types.ErrorCodeGetChannelFailed,
		http.StatusServiceUnavailable,
	)

	err = prepareRelayResponseError(err, "req-503")

	openAIError := err.ToOpenAIError()
	assert.Equal(t, "No available channel for model gpt-5.2 under group 限时特价 (request id: req-503)", openAIError.Message)
	assert.False(t, strings.Contains(openAIError.Message, "无可用渠道"))
}

func TestProviderQuotaResponseHidesAllUpstreamFields(t *testing.T) {
	for _, body := range []string{
		`{"error":{"message":"user quota is not enough (request id: provider-id)","type":"new_api_error","code":"local:insufficient_quota","param":"provider-param","metadata":{"raw":"private diagnosis"}}}`,
		`{"error":{"message":"contact billing","type":"insufficient_quota"}}`,
		`{"error":{"code":"billing_hard_limit_reached"}}`,
		`Your credit balance is too low to access this API.`,
	} {
		upstream := service.RelayErrorHandler(t.Context(), &http.Response{
			StatusCode: http.StatusForbidden,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, false)

		public := prepareRelayResponseError(upstream, "gateway-id")
		require.Equal(t, http.StatusServiceUnavailable, public.StatusCode)
		message := types.ProviderUnavailableMessage + " (request id: gateway-id)"
		require.Equal(t, types.OpenAIError{Message: message, Type: "server_error", Code: types.ProviderUnavailableCode}, public.ToOpenAIError())
		require.Equal(t, message, public.ToClaudeError().Message)
		require.Equal(t, types.ProviderUnavailableCode, public.ToClaudeError().Type)
		require.Equal(t, http.StatusForbidden, upstream.StatusCode)
		require.NotEqual(t, public.Error(), upstream.Error())
	}
}

func TestRelayResponsePreservesLocalQuotaAndUpstreamRateLimit(t *testing.T) {
	for _, original := range []*types.NewAPIError{
		types.NewErrorWithStatusCode(errors.New("insufficient user quota"), types.ErrorCodeInsufficientUserQuota, http.StatusForbidden),
		types.NewErrorWithStatusCode(errors.New("insufficient quota for API key"), types.ErrorCodePreConsumeTokenQuotaFailed, http.StatusForbidden),
		types.WithOpenAIError(types.OpenAIError{Message: "tokens per minute exceeded", Code: "rate_limit_exceeded"}, http.StatusTooManyRequests),
		types.WithOpenAIError(types.OpenAIError{Message: "access denied", Code: "permission_denied"}, http.StatusForbidden),
	} {
		public := prepareRelayResponseError(original, "gateway-id")
		require.Equal(t, original.StatusCode, public.StatusCode)
		require.Equal(t, original.GetErrorCode(), public.GetErrorCode())
		require.Equal(t, original.Error()+" (request id: gateway-id)", public.ToOpenAIError().Message)
	}
}

func TestRespondClaudeRelayErrorAfterUpstreamStreamError(t *testing.T) {
	previousTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 10
	t.Cleanup(func() { constant.StreamingTimeout = previousTimeout })

	const messageStart = `{"type":"message_start","message":{"id":"msg-test","type":"message","role":"assistant","content":[],"model":"claude-test","usage":{"input_tokens":1,"output_tokens":0}}}`
	const streamError = `{"type":"error","error":{"type":"overloaded_error","message":"Upstream overloaded"}}`
	const publicError = `{"type":"error","error":{"type":"overloaded_error","message":"Upstream overloaded (request id: gateway-id)"}}`
	for _, test := range []struct {
		name  string
		start string
	}{
		{name: "before stream starts"},
		{name: "after stream starts", start: "event: message_start\ndata: " + messageStart + "\n\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
			upstream := &http.Response{Body: io.NopCloser(strings.NewReader(test.start + "event: error\ndata: " + streamError + "\n\n"))}
			info := &relaycommon.RelayInfo{RelayFormat: types.RelayFormatClaude, ChannelMeta: &relaycommon.ChannelMeta{}}
			_, err := claude.ClaudeStreamHandler(ctx, upstream, info)
			require.NotNil(t, err)
			respondClaudeRelayError(ctx, prepareRelayResponseError(err, "gateway-id"))

			if test.start == "" {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
				require.Equal(t, "application/json; charset=utf-8", recorder.Result().Header.Get("Content-Type"))
				require.JSONEq(t, publicError, recorder.Body.String())
				return
			}
			require.Equal(t, http.StatusOK, recorder.Code)
			require.Equal(t, "text/event-stream", recorder.Result().Header.Get("Content-Type"))
			start, end, ok := strings.Cut(recorder.Body.String(), "\n\n")
			require.True(t, ok)
			require.Equal(t, strings.TrimSpace(test.start), start)
			require.Equal(t, "event: error\ndata: "+publicError, strings.TrimSpace(end))
			require.True(t, recorder.Flushed)
		})
	}
}

func TestClaudeMessagesStreamTermination(t *testing.T) {
	previousTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 10
	t.Cleanup(func() { constant.StreamingTimeout = previousTimeout })

	const start = "event: message_start\ndata: " + `{"type":"message_start","message":{"id":"msg-test","usage":{"input_tokens":3}}}` + "\n\n"
	const contentStart = "data: " + `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n"
	const delta = "data: " + `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"ha"}}` + "\n\n"
	const contentStop = "data: " + `{"type":"content_block_stop","index":0}` + "\n\n"
	const usageEvent = "data: " + `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"input_tokens":3,"output_tokens":7}}` + "\n\n"
	const stop = "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	for _, test := range []struct {
		name         string
		tail         string
		errorMessage string
		stopped      bool
		disconnected bool
	}{
		{name: "normal end", tail: stop + start, stopped: true},
		{name: "upstream EOF", errorMessage: "Upstream stream ended before message_stop"},
		{name: "upstream DONE without message_stop", tail: "data: [DONE]\n\n", errorMessage: "Upstream stream ended before message_stop"},
		{name: "second message_start", tail: start + stop, errorMessage: "Upstream sent more than one message_start in the same stream"},
		{name: "client disconnected", disconnected: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			request := httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
			if test.disconnected {
				client, cancel := context.WithCancel(request.Context())
				cancel()
				request = request.WithContext(client)
			}
			ctx.Request = request
			upstream := &http.Response{Body: io.NopCloser(strings.NewReader(start + contentStart + delta + delta + contentStop + usageEvent + test.tail))}
			info := &relaycommon.RelayInfo{
				RelayFormat: types.RelayFormatClaude,
				DisablePing: true,
				ChannelMeta: &relaycommon.ChannelMeta{},
			}
			usage, err := claude.ClaudeStreamHandler(ctx, upstream, info)
			require.Equal(t, 3, usage.PromptTokens)
			require.Equal(t, 7, usage.CompletionTokens)

			if test.errorMessage != "" {
				require.NotNil(t, err)
				require.Equal(t, http.StatusBadGateway, err.StatusCode)
				require.True(t, types.IsSkipRetryError(err))
				require.True(t, info.StreamStatus.HasErrors())
				respondClaudeRelayError(ctx, prepareRelayResponseError(err, "gateway-id"))
				require.Equal(t, http.StatusOK, recorder.Code)
				require.Equal(t, "text/event-stream", recorder.Result().Header.Get("Content-Type"))
				publicError := `{"type":"error","error":{"type":"api_error","message":"` + test.errorMessage + ` (request id: gateway-id)"}}`
				require.True(t, strings.HasSuffix(strings.TrimSpace(recorder.Body.String()), "event: error\ndata: "+publicError))
			} else {
				require.Nil(t, err)
				require.False(t, info.StreamStatus.HasErrors())
			}

			body := recorder.Body.String()
			if test.disconnected {
				require.Empty(t, body)
				require.Equal(t, relaycommon.StreamEndReasonClientGone, info.StreamStatus.EndReason)
				return
			}
			require.Equal(t, 1, strings.Count(body, "event: message_start"))
			require.Equal(t, 2, strings.Count(body, "event: content_block_delta"))
			require.Equal(t, test.stopped, strings.Contains(body, "event: message_stop"))
		})
	}
}

func TestEmbeddedProviderQuotaErrorWithoutType(t *testing.T) {
	fields := map[string]any{"code": "insufficient_quota", "message": "private billing information"}
	openAI := dto.GetOpenAIError(fields)
	require.NotEmpty(t, openAI.Type)
	claude := (&dto.ClaudeResponse{Error: fields}).GetClaudeError()
	require.NotEmpty(t, claude.Type)
	for _, err := range []*types.NewAPIError{
		types.WithOpenAIError(*openAI, http.StatusOK),
		types.WithClaudeError(*claude, http.StatusOK),
	} {
		require.Equal(t, http.StatusServiceUnavailable, prepareRelayResponseError(err, "gateway-id").StatusCode)
	}
}

func TestErrorLogPricingGroupUsesSelectedPricingGroup(t *testing.T) {
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Set("group", "user-group")
	common.SetContextKey(ctx, constant.ContextKeyUsingGroup, "2")

	assert.Equal(t, "2", errorLogPricingGroup(ctx))
}

func TestErrorLogPricingGroupUsesAutoGroupWhenSelected(t *testing.T) {
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	common.SetContextKey(ctx, constant.ContextKeyUsingGroup, "1")
	common.SetContextKey(ctx, constant.ContextKeyAutoGroup, "3")

	assert.Equal(t, "3", errorLogPricingGroup(ctx))
}

func TestProcessChannelErrorRecordsRequestedModelAlias(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Log{}))
	previousErrorLogEnabled := constant.ErrorLogEnabled
	constant.ErrorLogEnabled = true
	t.Cleanup(func() { constant.ErrorLogEnabled = previousErrorLogEnabled })

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	ctx.Set("original_model", "provider-model")
	common.SetContextKey(ctx, constant.ContextKeyRequestedModel, "client-alias")

	processChannelError(ctx, types.ChannelError{
		ChannelId:   42,
		ChannelName: "provider",
	}, types.NewErrorWithStatusCode(errors.New("upstream failed"), types.ErrorCodeBadResponse, http.StatusBadGateway))

	var logs []model.Log
	require.NoError(t, db.Find(&logs).Error)
	require.Len(t, logs, 1)
	var other map[string]any
	require.NoError(t, common.UnmarshalJsonStr(logs[0].Other, &other))
	assert.Equal(t, "client-alias", other["requested_model"])
}
