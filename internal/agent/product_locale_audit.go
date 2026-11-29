package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"buildui/internal/config"
	"buildui/internal/errs"
	"buildui/internal/llm"
	"buildui/internal/verification/tsc"
	"buildui/internal/workspace"
)

type localizationKeyUsage struct {
	File    string
	Line    int
	Snippet string
}

type localizationKeyIssue struct {
	Key                  string
	MissingIn            []string
	EmptyIn              []string
	MissingPlaceholders  map[string][]string
	ExpectedPlaceholders []string
	Existing             map[string]string
	Usages               []localizationKeyUsage
}

type localizationAudit struct {
	Locales        []string
	FileMissing    bool
	InvalidJSON    bool
	InvalidReason  string
	Dictionaries   map[string]map[string]string
	MissingLocales []string
	ExtraLocales   []string
	KeyIssues      map[string]*localizationKeyIssue
}

func (a *localizationAudit) HasIssues() bool {
	if a == nil {
		return false
	}
	return a.FileMissing || a.InvalidJSON || len(a.MissingLocales) > 0 || len(a.ExtraLocales) > 0 || len(a.KeyIssues) > 0
}

func (a *localizationAudit) SortedIssueKeys() []string {
	if a == nil || len(a.KeyIssues) == 0 {
		return nil
	}
	keys := slices.Collect(maps.Keys(a.KeyIssues))
	slices.Sort(keys)
	return keys
}

func (a *localizationAudit) ensureKeyIssue(key string) *localizationKeyIssue {
	if a.KeyIssues == nil {
		a.KeyIssues = make(map[string]*localizationKeyIssue)
	}
	issue := a.KeyIssues[key]
	if issue == nil {
		issue = &localizationKeyIssue{
			Key:                 key,
			MissingPlaceholders: make(map[string][]string),
			Existing:            make(map[string]string),
		}
		a.KeyIssues[key] = issue
	}
	return issue
}

// ToDiagnostics 将多语言审计结果转换为统一的阻塞型诊断列表。
func (a *localizationAudit) ToDiagnostics() []tsc.DiagnosticItem {
	if !a.HasIssues() {
		return nil
	}
	diag := tsc.DiagnosticItem{
		File:     config.LocalizationMessagesPath,
		Line:     1,
		Column:   1,
		Severity: "error",
		Tool:     "localization",
	}
	switch {
	case a.FileMissing:
		diag.Message = "Add the project language resource file."
		return []tsc.DiagnosticItem{diag}
	case a.InvalidJSON:
		diag.Message = a.InvalidReason
		return []tsc.DiagnosticItem{diag}
	}

	var details []string
	if len(a.MissingLocales) > 0 {
		details = append(details, fmt.Sprintf("  Missing or empty configured locales: %s", strings.Join(a.MissingLocales, ", ")))
	}
	if len(a.ExtraLocales) > 0 {
		details = append(details, fmt.Sprintf("  Unconfigured locales to remove: %s", strings.Join(a.ExtraLocales, ", ")))
	}

	keys := a.SortedIssueKeys()
	limit := min(len(keys), config.LocalizationMaxDiagnosticKeys)
	for _, key := range keys[:limit] {
		issue := a.KeyIssues[key]
		var reasons []string
		if len(issue.MissingIn) > 0 {
			reasons = append(reasons, "missing in "+strings.Join(issue.MissingIn, ","))
		}
		if len(issue.EmptyIn) > 0 {
			reasons = append(reasons, "empty in "+strings.Join(issue.EmptyIn, ","))
		}
		if len(issue.MissingPlaceholders) > 0 {
			locales := slices.Sorted(maps.Keys(issue.MissingPlaceholders))
			var ph []string
			for _, loc := range locales {
				ph = append(ph, loc+" missing {"+strings.Join(issue.MissingPlaceholders[loc], "},{")+"}")
			}
			reasons = append(reasons, "placeholders: "+strings.Join(ph, "; "))
		}
		loc := ""
		if len(issue.Usages) > 0 {
			loc = fmt.Sprintf(" (%s:%d)", issue.Usages[0].File, issue.Usages[0].Line)
		}
		details = append(details, fmt.Sprintf("  %s%s: %s", key, loc, strings.Join(reasons, "; ")))
	}
	if len(keys) > limit {
		details = append(details, fmt.Sprintf("  ... and %d more localization key issue(s).", len(keys)-limit))
	}

	switch {
	case len(keys) > 0:
		diag.Message = fmt.Sprintf("Localization check failed: %d incomplete or missing key(s) across configured locales %v.", len(keys), a.Locales)
	case len(a.MissingLocales) > 0:
		diag.Message = fmt.Sprintf("The project language resource is missing a nonempty %s dictionary.", strings.Join(a.MissingLocales, ", "))
	default:
		diag.Message = "Keep only dictionaries that match the configured project locales."
	}
	diag.Details = details
	return []tsc.DiagnosticItem{diag}
}

var (
	reDirectTDouble         = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.$])t\(\s*"([^"\n]+)"(?:\s*,\s*\{([^}]*)\})?`)
	reDirectTSingle         = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.$])t\(\s*'([^'\n]+)'(?:\s*,\s*\{([^}]*)\})?`)
	reTranslateDouble       = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.$])translate\(\s*[^,\n]+,\s*"([^"\n]+)"(?:\s*,\s*\{([^}]*)\})?`)
	reTranslateSingle       = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.$])translate\(\s*[^,\n]+,\s*'([^'\n]+)'(?:\s*,\s*\{([^}]*)\})?`)
	reIndirectKeyDouble     = regexp.MustCompile(`\b[A-Za-z0-9_]*Key\s*:\s*"([A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)+)"`)
	reIndirectKeySingle     = regexp.MustCompile(`\b[A-Za-z0-9_]*Key\s*:\s*'([A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)+)'`)
	reIndirectKeysArray     = regexp.MustCompile(`(?s)\b[A-Za-z0-9_]*Keys\s*:\s*\[([^\]]*)\]`)
	reDottedLiteralDouble   = regexp.MustCompile(`"([A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)+)"`)
	reDottedLiteralSingle   = regexp.MustCompile(`'([A-Za-z0-9_-]+(?:\.[A-Za-z0-9_-]+)+)'`)
	rePlaceholderVar        = regexp.MustCompile(`\{(\w+)\}`)
	reLeadingIdentifierName = regexp.MustCompile(`^([A-Za-z_]\w*)(?:\s*:|$)`)
)

var nonTranslationKeyExtensions = map[string]bool{
	".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".css": true, ".scss": true, ".json": true, ".html": true,
	".png": true, ".jpg": true, ".jpeg": true, ".svg": true, ".webp": true, ".gif": true, ".ico": true, ".pdf": true,
}

type scannedUsage struct {
	usages       []localizationKeyUsage
	placeholders map[string]bool
}

// auditProductLanguageResources 静态审计多语言字典与源码中的所有翻译引用。
func auditProductLanguageResources(root string, locales []string) (*localizationAudit, error) {
	audit := &localizationAudit{
		Locales:   slices.Clone(locales),
		KeyIssues: make(map[string]*localizationKeyIssue),
	}
	if len(locales) == 0 {
		return audit, nil
	}

	data, err := os.ReadFile(filepath.Join(root, config.LocalizationMessagesPath))
	if os.IsNotExist(err) {
		audit.FileMissing = true
		return audit, nil
	}
	if err != nil {
		return nil, err
	}

	var dictionaries map[string]map[string]string
	if err := json.Unmarshal(data, &dictionaries); err != nil {
		audit.InvalidJSON = true
		var raw any
		if json.Unmarshal(data, &raw) == nil {
			audit.InvalidReason = "Provide valid JSON with flat string dictionaries (map[locale][key] = string) for each project locale."
		} else {
			audit.InvalidReason = "Provide valid JSON with one dictionary per project locale."
		}
		return audit, nil
	}
	if dictionaries == nil {
		audit.InvalidJSON = true
		audit.InvalidReason = "Provide valid JSON with one dictionary per project locale."
		return audit, nil
	}
	audit.Dictionaries = dictionaries

	configured := make(map[string]bool, len(locales))
	for _, loc := range locales {
		configured[loc] = true
		if len(dictionaries[loc]) == 0 {
			audit.MissingLocales = append(audit.MissingLocales, loc)
		}
	}
	for loc := range dictionaries {
		if !configured[loc] {
			audit.ExtraLocales = append(audit.ExtraLocales, loc)
		}
	}
	slices.Sort(audit.ExtraLocales)

	scanned, err := scanProjectLocalizationUsages(root)
	if err != nil {
		return nil, err
	}

	allKeys := make(map[string]bool)
	for _, loc := range locales {
		for key := range dictionaries[loc] {
			allKeys[key] = true
		}
	}
	for key := range scanned {
		allKeys[key] = true
	}

	for key := range allKeys {
		expectedPH := make(map[string]bool)
		if info, ok := scanned[key]; ok {
			for ph := range info.placeholders {
				expectedPH[ph] = true
			}
		}
		if enVal := dictionaries[config.DefaultProductLocale][key]; strings.TrimSpace(enVal) != "" {
			for _, match := range rePlaceholderVar.FindAllStringSubmatch(enVal, -1) {
				expectedPH[match[1]] = true
			}
		}

		var missingIn, emptyIn []string
		existing := make(map[string]string)
		missingPH := make(map[string][]string)

		for _, loc := range locales {
			dict := dictionaries[loc]
			val, exists := dict[key]
			if !exists {
				missingIn = append(missingIn, loc)
				continue
			}
			if strings.TrimSpace(val) == "" {
				emptyIn = append(emptyIn, loc)
				continue
			}
			existing[loc] = val
			for ph := range expectedPH {
				if !strings.Contains(val, "{"+ph+"}") {
					missingPH[loc] = append(missingPH[loc], ph)
				}
			}
			slices.Sort(missingPH[loc])
		}

		if len(missingIn) > 0 || len(emptyIn) > 0 || len(missingPH) > 0 {
			issue := audit.ensureKeyIssue(key)
			issue.MissingIn = missingIn
			issue.EmptyIn = emptyIn
			issue.MissingPlaceholders = missingPH
			issue.Existing = existing
			issue.ExpectedPlaceholders = slices.Sorted(maps.Keys(expectedPH))
			if info, ok := scanned[key]; ok {
				issue.Usages = info.usages
			}
		}
	}

	return audit, nil
}

func scanProjectLocalizationUsages(root string) (map[string]*scannedUsage, error) {
	paths, err := workspace.ListSources(root)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*scannedUsage)
	for _, rel := range paths {
		if !isAuditSourceFile(rel) {
			continue
		}
		source, err := workspace.ReadSource(root, rel)
		if err != nil {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
		record := func(key string, offset int, vars []string) {
			if !isPlausibleTranslationKey(key) {
				return
			}
			entry := result[key]
			if entry == nil {
				entry = &scannedUsage{placeholders: make(map[string]bool)}
				result[key] = entry
			}
			for _, v := range vars {
				entry.placeholders[v] = true
			}
			if len(entry.usages) < 3 {
				lineNum := 1 + strings.Count(source[:offset], "\n")
				snippet := ""
				if lineNum-1 >= 0 && lineNum-1 < len(lines) {
					snippet = strings.TrimSpace(lines[lineNum-1])
					if len(snippet) > config.LocalizationSnippetMaxLen {
						snippet = strings.ToValidUTF8(snippet[:config.LocalizationSnippetMaxLen], "") + "..."
					}
				}
				entry.usages = append(entry.usages, localizationKeyUsage{File: rel, Line: lineNum, Snippet: snippet})
			}
		}

		// 仅在导入/使用了 i18n 运行时的文件中扫描直接 t()/translate() 调用，避免非 i18n 工具函数误报。
		if strings.Contains(source, "useI18n") || strings.Contains(source, "translate(") || strings.Contains(source, "i18n") {
			for _, re := range []*regexp.Regexp{reDirectTDouble, reDirectTSingle, reTranslateDouble, reTranslateSingle} {
				for _, idx := range re.FindAllStringSubmatchIndex(source, -1) {
					key := source[idx[2]:idx[3]]
					var vars []string
					if len(idx) >= 6 && idx[4] >= 0 && idx[5] >= idx[4] {
						vars = extractObjectLiteralKeys(source[idx[4]:idx[5]])
					}
					record(key, idx[2], vars)
				}
			}
		}

		// 扫描数据对象与组件属性中的间接 *Key / *Keys 翻译键约定。
		for _, re := range []*regexp.Regexp{reIndirectKeyDouble, reIndirectKeySingle} {
			for _, idx := range re.FindAllStringSubmatchIndex(source, -1) {
				record(source[idx[2]:idx[3]], idx[2], nil)
			}
		}
		for _, arrIdx := range reIndirectKeysArray.FindAllStringSubmatchIndex(source, -1) {
			bodyStart := arrIdx[2]
			body := source[bodyStart:arrIdx[3]]
			for _, re := range []*regexp.Regexp{reDottedLiteralDouble, reDottedLiteralSingle} {
				for _, litIdx := range re.FindAllStringSubmatchIndex(body, -1) {
					record(body[litIdx[2]:litIdx[3]], bodyStart+litIdx[2], nil)
				}
			}
		}
	}
	return result, nil
}

func isAuditSourceFile(rel string) bool {
	if strings.HasPrefix(rel, "src/i18n/") {
		return false
	}
	base := path.Base(rel)
	if strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") {
		return false
	}
	switch path.Ext(rel) {
	case ".ts", ".tsx", ".js", ".jsx":
		return true
	default:
		return false
	}
}

func isPlausibleTranslationKey(key string) bool {
	if strings.TrimSpace(key) == "" || strings.ContainsAny(key, "${} \t\r\n") {
		return false
	}
	ext := strings.ToLower(path.Ext(key))
	return !nonTranslationKeyExtensions[ext]
}

// extractObjectLiteralKeys 按括号与引号深度切分顶层属性名，提取 t(key, { ... }) 传入的插值变量。
func extractObjectLiteralKeys(body string) []string {
	var keys []string
	depthParen, depthBrace, depthBracket := 0, 0, 0
	var quote byte
	start := 0

	flush := func(end int) {
		part := strings.TrimSpace(body[start:end])
		if part == "" || strings.HasPrefix(part, "...") {
			return
		}
		if match := reLeadingIdentifierName.FindStringSubmatch(part); len(match) == 2 {
			keys = append(keys, match[1])
		}
	}

	for i := 0; i < len(body); i++ {
		ch := body[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(body) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '"', '\'', '`':
			quote = ch
		case '(':
			depthParen++
		case ')':
			if depthParen > 0 {
				depthParen--
			}
		case '{':
			depthBrace++
		case '}':
			if depthBrace > 0 {
				depthBrace--
			}
		case '[':
			depthBracket++
		case ']':
			if depthBracket > 0 {
				depthBracket--
			}
		case ',':
			if depthParen == 0 && depthBrace == 0 && depthBracket == 0 {
				flush(i)
				start = i + 1
			}
		}
	}
	flush(len(body))
	return keys
}

// repairLocalizationProblems 在 messages.json 为合法 JSON 时分批增量补全缺失/空值/占位符异常的词条，避免全量重写截断或丢失已有翻译。
func (s *ChatService) repairLocalizationProblems(
	ctx context.Context,
	root string,
	locale string,
	appLocales []string,
	client *llm.OpenAIClient,
	request llm.ChatRequest,
	report func(string),
) (bool, error) {
	audit, err := auditProductLanguageResources(root, appLocales)
	if err != nil {
		return false, err
	}
	if audit.FileMissing || audit.InvalidJSON {
		return false, nil
	}

	merged := make(map[string]map[string]string, len(appLocales))
	for _, loc := range appLocales {
		dst := make(map[string]string)
		for k, v := range audit.Dictionaries[loc] {
			if strings.TrimSpace(v) != "" {
				dst[k] = v
			}
		}
		merged[loc] = dst
	}

	issueKeys := audit.SortedIssueKeys()
	if len(issueKeys) == 0 {
		if len(audit.ExtraLocales) > 0 || len(audit.MissingLocales) > 0 {
			if err := writeLocalizationDictionaries(root, merged); err != nil {
				return true, err
			}
		}
		return true, nil
	}

	request.Tools = nil
	request.ToolInstructions = ""

	for batch := range slices.Chunk(issueKeys, config.LocalizationRepairBatchSize) {
		report(localizedProgress(locale, "verify_repairing_localization", len(issueKeys)))
		batchSet := make(map[string]bool, len(batch))
		for _, k := range batch {
			batchSet[k] = true
		}

		req := request
		prompt := buildLocalizationPatchPrompt(audit, batch)
		req.Messages = []llm.ChatMessage{request.Messages[0], {Role: "user", Content: prompt}}

		patch, err := requestLocalizationPatch(ctx, client, req)
		if err != nil {
			configureStructuredRetry(&req, err)
			req.Messages = []llm.ChatMessage{
				request.Messages[0],
				{Role: "user", Content: prompt + "\nYour previous reply was not valid JSON. Return only one valid JSON object mapping each locale to its translated keys, starting with { and ending with }."},
			}
			patch, err = requestLocalizationPatch(ctx, client, req)
			if err != nil {
				return true, err
			}
		}

		for _, loc := range appLocales {
			updates, ok := patch[loc]
			if !ok {
				continue
			}
			for key, val := range updates {
				if batchSet[key] && strings.TrimSpace(val) != "" {
					merged[loc][key] = val
				}
			}
		}

		// 每批合并后立即落盘，避免后续批次失败导致已补全的词条丢失。
		if err := writeLocalizationDictionaries(root, merged); err != nil {
			return true, err
		}
	}
	return true, nil
}

func requestLocalizationPatch(ctx context.Context, client *llm.OpenAIClient, request llm.ChatRequest) (map[string]map[string]string, error) {
	var reply strings.Builder
	if err := streamModelResponse(ctx, client, request, func(chunk string) error {
		reply.WriteString(chunk)
		return nil
	}); err != nil {
		return nil, err
	}
	return decodeLocalizationPatch(reply.String())
}

func decodeLocalizationPatch(text string) (map[string]map[string]string, error) {
	start, end := strings.IndexByte(text, '{'), strings.LastIndexByte(text, '}')
	if start < 0 || end < start {
		return nil, errs.NewExternalError("The model did not return a valid localization JSON patch.", nil)
	}
	var patch map[string]map[string]string
	if err := json.Unmarshal([]byte(text[start:end+1]), &patch); err != nil || patch == nil {
		return nil, errs.NewExternalError("The model returned invalid JSON for localization patch.", err)
	}
	return patch, nil
}

func buildLocalizationPatchPrompt(audit *localizationAudit, keys []string) string {
	var sb strings.Builder
	localesJSON, _ := json.Marshal(audit.Locales)
	fmt.Fprintf(&sb, "Complete the missing, empty, or placeholder-mismatched translations for %s.\n", config.LocalizationMessagesPath)
	fmt.Fprintf(&sb, "Configured locales: %s.\n", string(localesJSON))
	sb.WriteString("Return ONLY a single JSON object shaped {\"locale\": {\"key\": \"translated text\"}} covering ONLY the requested keys and missing/broken locales below.\n")
	sb.WriteString("Rules:\n")
	sb.WriteString("- Every translation value must be natural, concise, and non-empty in its target language.\n")
	sb.WriteString("- Preserve every {placeholder} variable verbatim in every locale.\n")
	sb.WriteString("- Do not include Markdown commentary or unrelated keys.\n\n")
	sb.WriteString("Keys to repair:\n")

	for _, key := range keys {
		issue := audit.KeyIssues[key]
		if issue == nil {
			continue
		}
		needLocales := make([]string, 0, len(audit.Locales))
		seen := make(map[string]bool)
		for _, l := range append(append([]string(nil), issue.MissingIn...), issue.EmptyIn...) {
			if !seen[l] {
				seen[l] = true
				needLocales = append(needLocales, l)
			}
		}
		for l := range issue.MissingPlaceholders {
			if !seen[l] {
				seen[l] = true
				needLocales = append(needLocales, l)
			}
		}
		fmt.Fprintf(&sb, "- key: %q | need_locales: %v", key, needLocales)
		if len(issue.ExpectedPlaceholders) > 0 {
			fmt.Fprintf(&sb, " | required_placeholders: {%s}", strings.Join(issue.ExpectedPlaceholders, "}, {"))
		}
		if len(issue.Existing) > 0 {
			existingJSON, _ := json.Marshal(issue.Existing)
			fmt.Fprintf(&sb, " | existing: %s", string(existingJSON))
		}
		if len(issue.Usages) > 0 {
			u := issue.Usages[0]
			fmt.Fprintf(&sb, " | source: %s:%d `%s`", u.File, u.Line, u.Snippet)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func writeLocalizationDictionaries(root string, dictionaries map[string]map[string]string) error {
	data, err := json.MarshalIndent(dictionaries, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(config.LocalizationMessagesPath)), 0755); err != nil {
		return err
	}
	return dir.WriteFile(config.LocalizationMessagesPath, data, 0644)
}
