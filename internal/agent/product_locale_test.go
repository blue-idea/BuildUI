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
		if directive := llmLanguageDirective(tag); !strings.Contains(directive, "LiorUI conversation language:") {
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

// v35.REQ-001-AC-005：验证产物包含项目的语言组，且检测跨语言漏译并要求补齐。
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
		{"跨语言缺失译文", `{"en":{"home.title":"Home","home.details":"Details"},"ja":{"home.title":"ホーム"}}`, "home.details"},
		{"完整对齐词典", `{"en":{"home.title":"Home","home.details":"Details"},"ja":{"home.title":"ホーム","home.details":"詳細"}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(file, []byte(tc.content), 0644); err != nil {
				t.Fatal(err)
			}
			issues, err := checkProductLanguageResources(root, []string{"en", "ja"})
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantIssue == "" && len(issues) != 0 || tc.wantIssue != "" && (len(issues) == 0 || (!strings.Contains(issues[0].Message, tc.wantIssue) && !strings.Contains(strings.Join(issues[0].Details, "\n"), tc.wantIssue))) {
				t.Fatalf("unexpected localization diagnostics: %+v", issues)
			}
		})
	}
}

func TestAuditProductLanguageResources_DetectsAllIssues(t *testing.T) {
	root := t.TempDir()
	writeFiles := func(files map[string]string) {
		t.Helper()
		for rel, content := range files {
			full := filepath.Join(root, rel)
			if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}

	writeFiles(map[string]string{
		"src/components/BookingCard.tsx": `
import { useI18n } from "@/i18n/runtime";
export function BookingCard() {
  const { t } = useI18n();
  return <button>{t("detail.booking.cta")} {t('detail.booking.save', { amount: 100 })}</button>;
}
`,
		"src/pages/Detail.tsx": `
const trip = {
  titleKey: "detail.data.amalfi.title",
  highlightKeys: ["detail.data.amalfi.highlight1", "detail.data.amalfi.highlight2"],
  image: "hero.png",
  key: "item-1",
};
`,
		"src/utils/format.ts": `
export function parseTag(raw: string) {
  return raw.split("a.b").join(" ");
}
`,
		config.LocalizationMessagesPath: `{
  "en": {
    "nav.home": "Home",
    "detail.booking.save": "Save {amount}"
  },
  "zh": {
    "nav.home": "   ",
    "detail.booking.save": "立省"
  },
  "ja": {
    "nav.home": "ホーム",
    "detail.booking.save": "{amount}お得"
  }
}`,
	})

	audit, err := auditProductLanguageResources(root, []string{"en", "zh", "ja"})
	if err != nil {
		t.Fatal(err)
	}
	if !audit.HasIssues() {
		t.Fatalf("expected localization audit issues")
	}

	// 校验直接 t() 和间接 *Key/*Keys 缺失被检出
	for _, wantKey := range []string{
		"detail.booking.cta",
		"detail.data.amalfi.title",
		"detail.data.amalfi.highlight1",
		"detail.data.amalfi.highlight2",
	} {
		issue, ok := audit.KeyIssues[wantKey]
		if !ok || len(issue.MissingIn) != 3 {
			t.Fatalf("expected missing key %q in all 3 locales, got %+v", wantKey, issue)
		}
	}

	// 校验纯空白译文被检出
	if navIssue := audit.KeyIssues["nav.home"]; navIssue == nil || !slices.Equal(navIssue.EmptyIn, []string{"zh"}) {
		t.Fatalf("expected nav.home empty in zh, got %+v", navIssue)
	}

	// 校验插值占位符 {amount} 缺失被检出
	saveIssue := audit.KeyIssues["detail.booking.save"]
	if saveIssue == nil || len(saveIssue.MissingPlaceholders["zh"]) == 0 || saveIssue.MissingPlaceholders["zh"][0] != "amount" {
		t.Fatalf("expected missing {amount} placeholder in zh, got %+v", saveIssue)
	}

	// 校验非 i18n 工具调用与静态文件名、React key 不产生误报
	for _, falsePositive := range []string{"a.b", "hero.png", "item-1"} {
		if _, exists := audit.KeyIssues[falsePositive]; exists {
			t.Fatalf("unexpected false positive key %q in audit", falsePositive)
		}
	}

	// 校验嵌套 JSON 报错提示清晰
	if err := os.WriteFile(filepath.Join(root, config.LocalizationMessagesPath), []byte(`{"en":{"home":{"title":"Home"}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	nestedAudit, err := auditProductLanguageResources(root, []string{"en"})
	if err != nil {
		t.Fatal(err)
	}
	if !nestedAudit.InvalidJSON || !strings.Contains(nestedAudit.InvalidReason, "flat") {
		t.Fatalf("expected clear flat dictionary diagnostic for nested JSON, got %+v", nestedAudit)
	}
}
