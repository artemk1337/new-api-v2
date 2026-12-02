package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

func TestRespondTaskErrorPublicProviderQuota(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	taskErr := &dto.TaskError{
		Code:               "fail_to_fetch_task",
		Message:            `{"code":"insufficient_quota"}`,
		Data:               map[string]string{"private": "supplier detail"},
		StatusCode:         http.StatusForbidden,
		ProviderQuotaError: &types.OpenAIError{Code: "insufficient_quota"},
	}

	respondTaskError(ctx, taskErr)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	if strings.Contains(recorder.Body.String(), "insufficient_quota") || strings.Contains(recorder.Body.String(), "supplier detail") || !strings.Contains(recorder.Body.String(), "service_unavailable") {
		t.Fatalf("unexpected public error body: %s", recorder.Body.String())
	}
	if taskErr.StatusCode != http.StatusForbidden || taskErr.Message == "The service is temporarily unavailable. Please try again later." {
		t.Fatalf("internal task error was mutated: %+v", taskErr)
	}
}
