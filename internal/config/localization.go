package config

const (
	DefaultProductLocale          = "en"
	ProductLanguageQuestionID     = "product_languages"
	ProjectPagesQuestionID        = "project_pages"
	LocalizationRuntimePath       = "src/i18n/runtime.tsx"
	LocalizationMessagesPath      = "src/i18n/messages.json"
	LocalizationRepairBatchSize   = 40
	LocalizationMaxDiagnosticKeys = 60
	LocalizationSnippetMaxLen     = 160
)

const (
	ClarificationMinQuestions = 5
	ClarificationMaxQuestions = 7
)

// ClarificationCopy 保存由系统控制的题干，候选页面由模型按项目需求生成。
var ClarificationCopy = map[string]struct{ Languages, Pages string }{
	"en": {"Which additional languages should the app support? English is always included.", "Which pages should be generated?"},
	"zh": {"应用还需要支持哪些语言？英文始终内置。", "需要生成哪些页面？"},
	"es": {"¿Qué otros idiomas debe admitir la aplicación? El inglés siempre está incluido.", "¿Qué páginas se deben generar?"},
	"pt": {"Quais outros idiomas o aplicativo deve oferecer? O inglês está sempre incluído.", "Quais páginas devem ser geradas?"},
	"fr": {"Quelles autres langues l’application doit-elle prendre en charge ? L’anglais est toujours inclus.", "Quelles pages faut-il générer ?"},
	"ja": {"アプリで追加で対応する言語は何ですか？英語は常に含まれます。", "どのページを生成しますか？"},
	"de": {"Welche weiteren Sprachen soll die App unterstützen? Englisch ist immer enthalten.", "Welche Seiten sollen erstellt werden?"},
	"ko": {"앱에서 어떤 언어를 추가로 지원할까요? 영어는 항상 포함됩니다.", "어떤 페이지를 생성할까요?"},
	"ar": {"ما اللغات الإضافية التي ينبغي أن يدعمها التطبيق؟ الإنجليزية مضمّنة دائمًا.", "ما الصفحات التي تريد إنشاءها؟"},
	"id": {"Bahasa tambahan apa yang perlu didukung aplikasi? Bahasa Inggris selalu disertakan.", "Halaman apa saja yang perlu dibuat?"},
}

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
