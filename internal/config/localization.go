package config

const (
	DefaultProductLocale      = "en"
	ProductLanguageQuestionID = "product_languages"
	LocalizationRuntimePath   = "src/i18n/runtime.tsx"
	LocalizationMessagesPath  = "src/i18n/messages.json"
)

// ProductLanguageOptions 是澄清阶段提供的非默认应用语言选项。
// 英文始终作为默认语言和回退语言包含在项目中。
var ProductLanguageOptions = []struct{ Name, Tag string }{
	{"中文", "zh"},
	{"Español", "es"},
	{"Português", "pt"},
	{"Français", "fr"},
	{"日本語", "ja"},
	{"Deutsch", "de"},
	{"한국어", "ko"},
	{"العربية", "ar"},
	{"Bahasa Indonesia", "id"},
}

// ConversationLanguageNames 是构建会话提示词使用的英文语言名称。
var ConversationLanguageNames = map[string]string{
	"en": "English",
	"zh": "Simplified Chinese",
	"es": "Spanish",
	"pt": "Portuguese",
	"fr": "French",
	"ja": "Japanese",
	"de": "German",
	"ko": "Korean",
	"ar": "Arabic",
	"id": "Indonesian",
}
