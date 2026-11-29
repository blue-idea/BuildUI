package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"buildui/internal/blueprint"
	"buildui/internal/config"
)

func TestConversationLocaleCatalogNormalizesAllApplicationLanguages(t *testing.T) {
	for _, tag := range []string{"en", "zh", "es", "pt", "fr", "ja", "de", "ko", "ar", "id"} {
		if got := normalizeLocale(tag + "-demo"); got != tag {
			t.Fatalf("normalizeLocale(%q) = %q, want %q", tag+"-demo", got, tag)
		}
		if directive := llmLanguageDirective(tag); !strings.Contains(directive, "BuildUI conversation language:") {
			t.Fatalf("missing conversation language directive for %q: %s", tag, directive)
		}
	}
}

func TestProductLanguageQuestionUsesApplicationLanguage(t *testing.T) {
	for _, tc := range []struct{ locale, promptPart, frenchLabel string }{
		{"en", "English", "French"},
		{"zh", "英文", "法语"},
		{"ja-JP", "英語", "フランス語"},
		{"es", "inglés", "francés"},
		{"pt", "inglês", "francês"},
		{"fr", "anglais", "français"},
		{"de", "Englisch", "Französisch"},
		{"ko", "영어", "프랑스어"},
		{"ar", "الإنجليزية", "الفرنسية"},
		{"id", "Inggris", "Prancis"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			q := &blueprint.Questionnaire{Questions: make([]blueprint.QuestionItem, 9)}
			addProductLanguageQuestion(q, tc.locale)
			last := q.Questions[len(q.Questions)-1]
			if len(q.Questions) != 10 || !strings.Contains(last.Question, tc.promptPart) ||
				len(last.OptionValues) != 9 || last.OptionValues[tc.frenchLabel] != "fr" {
				t.Fatalf("expected nine localized choices and ten total questions: %+v", last)
			}
		})
	}
}

func TestProductLanguageOptionsExposeTheTenApplicationLanguages(t *testing.T) {
	got := make([]string, 0, len(config.ProductLanguageOptions)+1)
	got = append(got, config.DefaultProductLocale)
	for _, option := range config.ProductLanguageOptions {
		got = append(got, option.Tag)
	}
	want := []string{"en", "zh", "es", "pt", "fr", "ja", "de", "ko", "ar", "id"}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected product language tags: got %v, want %v", got, want)
	}
}

// v35.REQ-001-AC-003：跳过澄清仍保留明确指定的语言，空清单保留英文。
func TestProductLocalesDefaultsAndPreservesExplicitRequests(t *testing.T) {
	if got := productLocales([]string{"zh", "ja"}, []string{"zh-CN", "ja-JP", "zh-TW", "fr"}); !slices.Equal(got, []string{"en", "zh", "ja", "zh-TW", "fr"}) {
		t.Fatalf("model aliases must preserve selected locales without duplicating their default variants: %v", got)
	}
	if got := productLocales(nil, []string{"JA", "en", "ja", "not a language"}); !slices.Equal(got, []string{"en", "ja"}) {
		t.Fatalf("unexpected product locales: %v", got)
	}
	if got := productLocales(nil, nil); !slices.Equal(got, []string{"en"}) {
		t.Fatalf("unexpected default product locales: %v", got)
	}
}

// v35.REQ-001-AC-005：验证产物包含项目的语言组，并允许局部漏译使用英文回退。
func TestCheckProductLanguageResources(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, config.LocalizationMessagesPath)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, content, wantIssue string
	}{
		{"缺少语言组", `{"en":{"home.title":"Home"}}`, "ja"},
		{"部分漏译回退", `{"en":{"home.title":"Home","home.details":"Details"},"ja":{"home.title":"ホーム"}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(file, []byte(tc.content), 0644); err != nil {
				t.Fatal(err)
			}
			issues, err := checkProductLanguageResources(root, []string{"en", "ja"})
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantIssue == "" && len(issues) != 0 || tc.wantIssue != "" && (len(issues) == 0 || !strings.Contains(issues[0].Message, tc.wantIssue)) {
				t.Fatalf("unexpected localization diagnostics: %+v", issues)
			}
		})
	}
}
