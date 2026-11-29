package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"buildui/internal/blueprint"
	"buildui/internal/config"
	"buildui/internal/verification/tsc"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

func hasLocalizationScaffold(root string) bool {
	info, err := os.Stat(filepath.Join(root, config.LocalizationRuntimePath))
	return err == nil && !info.IsDir()
}

func clarificationCopy(locale string) (copy struct{ Languages, Pages string }) {
	if localized, ok := config.ClarificationCopy[normalizeLocale(locale)]; ok {
		return localized
	}
	return config.ClarificationCopy[localeEN]
}

func addProductLanguageQuestion(q *blueprint.Questionnaire, locale string) {
	item := blueprint.QuestionItem{
		ID: config.ProductLanguageQuestionID, Category: "languages", Type: "multi_choice", AllowCustom: true,
		Question:     clarificationCopy(locale).Languages,
		OptionValues: make(map[string]string, len(config.ProductLanguageOptions)),
	}
	names := display.Languages(language.Make(normalizeLocale(locale)))
	english := display.Languages(language.English)
	for _, option := range config.ProductLanguageOptions {
		tag := language.Make(option.Tag)
		label := names.Name(tag)
		if label == "" {
			label = english.Name(tag)
		}
		item.Options = append(item.Options, label)
		item.OptionValues[label] = option.Tag
	}
	q.Questions = append(q.Questions, item)
}

// productLocales 以用户选择的语言代码为准，保留同一语言的不同地区版本。
func productLocales(selected, inferred []string) []string {
	tags := canonicalProductLocales(append([]string{config.DefaultProductLocale}, selected...))
	matcher := language.NewMatcher(tags)
	for _, tag := range canonicalProductLocales(inferred) {
		_, _, confidence := matcher.Match(tag)
		// 模型会把中文和日文重复写成 zh-CN 和 ja-JP，默认地区等价时沿用用户选择。
		if slices.Contains(tags, tag) || (confidence == language.Exact && len(tag.Variants()) == 0 && len(tag.Extensions()) == 0) {
			continue
		}
		tags = append(tags, tag)
	}
	locales := make([]string, 0, len(tags))
	for _, tag := range tags {
		locales = append(locales, tag.String())
	}
	return locales
}

func canonicalProductLocales(values []string) []language.Tag {
	tags := make([]language.Tag, 0, len(values))
	for _, raw := range values {
		if tag, err := language.Parse(strings.TrimSpace(raw)); err == nil && tag != language.Und && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	return tags
}

const blueprintLocaleDirective = `Add an optional requestedLocales JSON array using BCP 47 tags. Include only product interface languages explicitly requested in the user's original requirements or in the language question's custom answer. Preserve explicitly requested languages even when the questionnaire is skipped. If none were explicitly named, return an empty array. Never infer product languages from the language of the conversation.`

func productLocalizationPrompt(locales []string) string {
	if len(locales) == 0 {
		return ""
	}
	value, _ := json.Marshal(locales)
	return fmt.Sprintf(`
Project interface locales: %s. English (en) is the default and fallback. Use useI18n from %s. Put all interface copy (including navigation, accessibility labels, errors, and actions) in %s, with a complete non-empty dictionary for every configured locale and no other locale entries. Every t(...) call and *Key/*Keys translation reference in source files must exist as a non-empty entry in every configured locale, keeping identical {placeholder} variables across languages. Keep AppI18nProvider wired at the root with the existing platform adapter in src/i18n/web.tsx or src/i18n/native.tsx. Import LanguagePicker from that adapter and place it in accessible navigation or settings for multilingual projects. Use the active locale for date and number formatting. Include %s in the build plan whenever adding or changing interface copy, and verify all keys are synchronized in the final build step.`, value, config.LocalizationRuntimePath, config.LocalizationMessagesPath, config.LocalizationMessagesPath)
}

func checkProductLanguageResources(root string, locales []string) ([]tsc.DiagnosticItem, error) {
	audit, err := auditProductLanguageResources(root, locales)
	if err != nil {
		return nil, err
	}
	return audit.ToDiagnostics(), nil
}
