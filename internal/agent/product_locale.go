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
)

func hasLocalizationScaffold(root string) bool {
	info, err := os.Stat(filepath.Join(root, config.LocalizationRuntimePath))
	return err == nil && !info.IsDir()
}

func addProductLanguageQuestion(q *blueprint.Questionnaire, locale string) {
	item := blueprint.QuestionItem{
		ID: config.ProductLanguageQuestionID, Category: "languages", Type: "multi_choice", AllowCustom: true,
		Question:     "Which additional languages should the app support? English is always included.",
		OptionValues: make(map[string]string, len(config.ProductLanguageOptions)),
	}
	if normalizeLocale(locale) == localeZH {
		item.Question = "应用还需要支持哪些语言？英文始终内置。"
	}
	for _, option := range config.ProductLanguageOptions {
		item.Options = append(item.Options, option.Name)
		item.OptionValues[option.Name] = option.Tag
	}
	q.Questions = slices.DeleteFunc(q.Questions, func(question blueprint.QuestionItem) bool {
		return question.ID == item.ID || question.Category == item.Category
	})
	// 给系统语言题留一位，优先保留页面结构题。
	for len(q.Questions) >= 5 {
		index := len(q.Questions) - 1
		if isPageStructureQuestion(q.Questions[index]) {
			index--
		}
		q.Questions = slices.Delete(q.Questions, index, index+1)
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
