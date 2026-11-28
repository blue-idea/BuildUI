package agent

import (
	"strings"

	"buildui/internal/config"
)

// normalizeLocale 接受语言-地区格式，并保留受支持的基础标签。
// 空输入保持为空，以兼容旧版请求。
func normalizeLocale(raw string) string {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return ""
	}
	parts := strings.FieldsFunc(trimmed, func(r rune) bool { return r == '-' || r == '_' })
	if len(parts) == 0 {
		return localeEN
	}
	base := parts[0]
	if _, ok := config.ConversationLanguageNames[base]; ok {
		return base
	}
	return localeEN
}

// llmLanguageDirective 明确告知大模型当前会话选择的语言。
func llmLanguageDirective(locale string) string {
	normalized := normalizeLocale(locale)
	if normalized == "" {
		return ""
	}
	name := config.ConversationLanguageNames[normalized]
	return "BuildUI conversation language: " + name + ". Use it for clarification questions, option labels, blueprint descriptions, plan summaries, and build feedback. Keep JSON keys, code identifiers, and file paths unchanged. Generated application copy follows the project's language configuration."
}
