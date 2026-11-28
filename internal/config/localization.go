package config

const (
	DefaultProductLocale      = "en"
	ProductLanguageQuestionID = "product_languages"
	LocalizationRuntimePath   = "src/i18n/runtime.tsx"
	LocalizationMessagesPath  = "src/i18n/messages.json"
)

// ProductLanguageOptions 使用语言自称，让不同会话语言下的选项保持一致。
var ProductLanguageOptions = []struct{ Name, Tag string }{
	{"简体中文", "zh-Hans"}, {"繁體中文", "zh-Hant"}, {"日本語", "ja"},
	{"한국어", "ko"}, {"Español", "es"}, {"Français", "fr"}, {"Deutsch", "de"},
	{"Português", "pt"}, {"العربية", "ar"},
}
