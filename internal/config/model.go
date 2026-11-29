package config

import (
	"strings"
	"time"
)

const (
	ModelClarificationMaxTokens   = 4096
	ModelBlueprintMaxTokens       = 6144
	ModelPlanChatMaxTokens        = 4096
	ModelStructuredRetryTokens    = 8192
	ModelBuildMaxTokens           = 12288
	ModelDeepSeekBuildMaxTokens   = 32768
	ModelBuildContinuations       = 4
	ModelBuildPlanMaxTokens       = 4096
	ModelBuildMaxSteps            = 8
	ModelBuildMaxFilesPerStep     = 6
	ModelBuildStreamIdleTimeout   = 2 * time.Minute
	ModelBuildRepairAttempts      = 3
	ModelBuildRepairBatchSize     = 3
	ModelBuildRepairPreviousLimit = 10
	DiagnosticMaxDetailLines      = 8
	DiagnosticMaxDetailLineLen    = 400

	ChatStageClarify   = "clarify"
	ChatStageBlueprint = "blueprint"
)

// SupportsDeepSeekThinking 识别官方模型名和中转服务常用的 V4 模型别名。
func SupportsDeepSeekThinking(model string) bool {
	model = modelAlias(model)
	return model == "deepseek-flash" || strings.HasPrefix(model, "deepseek-v4")
}

func SupportsHy4FlashThinking(model string) bool {
	model = modelAlias(model)
	return model == "hy4-flash" || strings.HasPrefix(model, "hy4-flash-")
}

func modelAlias(model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	return model[strings.LastIndexByte(model, '/')+1:]
}
