package relay

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/types"
)

func TaskModel2PublicDto(task *model.Task) *dto.TaskDto {
	result := TaskModel2Dto(task)
	if !isConfirmedProviderQuotaTask(task) {
		return result
	}
	result.FailReason = types.ProviderUnavailableMessage
	result.ResultURL = ""
	result.Data, _ = common.Marshal(map[string]string{
		"code":    types.ProviderUnavailableCode,
		"message": types.ProviderUnavailableMessage,
	})
	return result
}

func isConfirmedProviderQuotaTask(task *model.Task) bool {
	if task.Status != model.TaskStatusFailure {
		return false
	}
	if types.IsProviderQuotaErrorBody(task.Data) {
		return true
	}
	return task.PrivateData.UpstreamTaskID != "" && types.IsProviderQuotaError("", "", task.FailReason)
}
