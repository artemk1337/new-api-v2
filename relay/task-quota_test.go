package relay

import (
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/types"
)

func TestTaskModel2PublicDtoMasksProviderQuotaAndKeepsTaskState(t *testing.T) {
	task := &model.Task{
		Status:     model.TaskStatusFailure,
		FailReason: "user quota is not enough",
		Data:       []byte(`{"state":"failed","error":{"code":"insufficient_quota","message":"supplier private detail"}}`),
	}

	public := TaskModel2PublicDto(task)
	if public.Status != string(model.TaskStatusFailure) {
		t.Fatalf("status changed: got %q", public.Status)
	}
	if public.FailReason != "The service is temporarily unavailable. Please try again later." {
		t.Fatalf("unexpected public fail reason: %q", public.FailReason)
	}
	if strings.Contains(string(public.Data), "supplier private detail") || strings.Contains(string(public.Data), "insufficient_quota") {
		t.Fatalf("provider details leaked in public data: %s", public.Data)
	}
	serialized, err := common.Marshal(public)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(serialized), "user quota is not enough") || strings.Contains(string(serialized), "supplier private detail") {
		t.Fatalf("provider details leaked in public task JSON: %s", serialized)
	}
	if !strings.Contains(string(task.Data), "supplier private detail") {
		t.Fatalf("original task data was mutated: %s", task.Data)
	}
	if admin := TaskModel2Dto(task); admin.FailReason != task.FailReason || string(admin.Data) != string(task.Data) {
		t.Fatalf("admin task data changed: %+v", admin)
	}
}

func TestTaskModel2PublicDtoKeepsLocalQuotaError(t *testing.T) {
	task := &model.Task{
		Status:     model.TaskStatusFailure,
		FailReason: "user quota is not enough",
		Data:       []byte(`{"state":"failed","reason":"local task validation"}`),
	}

	public := TaskModel2PublicDto(task)
	if public.FailReason != task.FailReason || string(public.Data) != string(task.Data) {
		t.Fatalf("local error changed: %+v", public)
	}
}

func TestTaskModel2PublicDtoMasksProviderQuotaFromStoredFailure(t *testing.T) {
	task := &model.Task{
		TaskID:     "task_public",
		Status:     model.TaskStatusFailure,
		FailReason: "user quota is not enough: supplier detail",
		PrivateData: model.TaskPrivateData{
			UpstreamTaskID: "supplier_task_123",
		},
	}

	public := TaskModel2PublicDto(task)
	if public.FailReason != "The service is temporarily unavailable. Please try again later." || public.ResultURL != "" {
		t.Fatalf("provider failure was not masked: %+v", public)
	}
	serialized, err := common.Marshal(public)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(serialized), "supplier detail") || strings.Contains(string(serialized), "user quota is not enough") {
		t.Fatalf("provider details leaked in public task JSON: %s", serialized)
	}
}

func TestIsProviderQuotaErrorBody(t *testing.T) {
	for _, raw := range []string{
		`{"error":{"code":"insufficient_quota","message":"private"}}`,
		`{"error":{"type":"billing_error","message":"user quota is not enough"}}`,
	} {
		if !types.IsProviderQuotaErrorBody([]byte(raw)) {
			t.Errorf("provider quota error was not recognized: %s", raw)
		}
	}
	if types.IsProviderQuotaErrorBody([]byte(`{"error":{"code":"invalid_request","message":"bad input"}}`)) {
		t.Fatal("ordinary provider error was recognized as quota exhaustion")
	}
}
