package model

import (
	"testing"

	"github.com/QuantumNous/new-api/types"
)

func TestMaskUserMidjourneyProviderQuota(t *testing.T) {
	quotaTask := &Midjourney{
		Code:        1,
		Status:      "FAILURE",
		Description: `{"error":{"code":"insufficient_quota","message":"provider account depleted"}}`,
		FailReason:  `{"error":{"code":"insufficient_quota","message":"provider account depleted"}}`,
	}
	ordinaryTask := &Midjourney{Description: "invalid prompt", FailReason: "invalid prompt"}
	successTask := &Midjourney{Code: 1, Status: "SUCCESS", Description: "user quota is not enough", FailReason: "user quota is not enough"}

	maskUserMidjourneyProviderQuota([]*Midjourney{quotaTask, ordinaryTask, successTask})

	if quotaTask.Description != types.ProviderUnavailableMessage || quotaTask.FailReason != types.ProviderUnavailableMessage {
		t.Fatalf("quota task was not masked: %+v", quotaTask)
	}
	if ordinaryTask.Description != "invalid prompt" || ordinaryTask.FailReason != "invalid prompt" {
		t.Fatalf("ordinary task was changed: %+v", ordinaryTask)
	}
	if successTask.Description != "user quota is not enough" || successTask.FailReason != "user quota is not enough" {
		t.Fatalf("successful task was changed: %+v", successTask)
	}
}
