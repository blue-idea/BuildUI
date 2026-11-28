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

// productLocales 只接受合法语言标签，并始终将英文放在首位。
func productLocales(tags ...[]string) []string {
	locales := []string{config.DefaultProductLocale}
	for _, list := range tags {
		for _, raw := range list {
			tag, err := language.Parse(strings.TrimSpace(raw))
			if err != nil || tag == language.Und {
				continue
			}
			if canonical := tag.String(); !slices.Contains(locales, canonical) {
				locales = append(locales, canonical)
			}
		}
	}
	return locales
}

const blueprintLocaleDirective = `Add an optional requestedLocales JSON array using BCP 47 tags. Include only product interface languages explicitly requested in the user's original requirements or in the language question's custom answer. Preserve explicitly requested languages even when the questionnaire is skipped. If none were explicitly named, return an empty array. Never infer product languages from the language of the conversation.`

func productLocalizationPrompt(locales []string) string {
	if len(locales) == 0 {
		return ""
	}
	value, _ := json.Marshal(locales)
	return fmt.Sprintf(`
Project interface locales: %s. English (en) is the default and fallback. Use useI18n from %s. Put all interface copy (including navigation, accessibility labels, errors, and actions) in %s, with a complete dictionary for every configured locale and no other locale entries. Keep AppI18nProvider wired at the root with the existing platform adapter in src/i18n/web.tsx or src/i18n/native.tsx. Import LanguagePicker from that adapter and place it in accessible navigation or settings for multilingual projects. Use the active locale for date and number formatting. Include the dictionary in the build plan whenever adding or changing interface copy.`, value, config.LocalizationRuntimePath, config.LocalizationMessagesPath)
}

func checkProductLanguageResources(root string, locales []string) ([]tsc.DiagnosticItem, error) {
	if len(locales) == 0 {
		return nil, nil
	}
	issue := func(message string) []tsc.DiagnosticItem {
		return []tsc.DiagnosticItem{{File: config.LocalizationMessagesPath, Line: 1, Column: 1, Message: message, Severity: "error", Tool: "localization"}}
	}
	data, err := os.ReadFile(filepath.Join(root, config.LocalizationMessagesPath))
	if os.IsNotExist(err) {
		return issue("Add the project language resource file."), nil
	}
	if err != nil {
		return nil, err
	}
	var dictionaries map[string]map[string]string
	if err := json.Unmarshal(data, &dictionaries); err != nil {
		return issue("Provide valid JSON with one dictionary per project locale."), nil
	}
	for _, locale := range locales {
		if len(dictionaries[locale]) == 0 {
			return issue(fmt.Sprintf("The project language resource is missing a nonempty %s dictionary.", locale)), nil
		}
	}
	if len(dictionaries) != len(locales) {
		return issue("Keep only dictionaries that match the configured project locales."), nil
	}
	return nil, nil
}
