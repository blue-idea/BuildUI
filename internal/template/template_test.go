package template

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestTemplateServiceWithoutCatalogURLUsesBuiltInTemplates(t *testing.T) {
	t.Setenv("LIORUI_TEMPLATE_CATALOG_URL", "")

	entries := NewTemplateService().List(context.Background())
	if len(entries) != len(GetDefaultTemplates()) {
		t.Fatalf("expected built-in templates without a remote catalog, got %d", len(entries))
	}
}

func TestCatalogKeepsOfficialTemplatesAndRetriesCommunity(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`[{"githubOrg":"jeff-kazzee","githubRepo":"liorui-template-angular","title":"Angular"}]`))
	}))
	t.Cleanup(server.Close)
	svc := NewTemplateService()
	svc.catalogURL = server.URL
	ctx := context.Background()
	if offline := svc.List(ctx); len(offline) != len(GetDefaultTemplates()) {
		t.Fatal("built-in templates must stay available when the community request fails")
	}
	entry, err := svc.Lookup(ctx, "jeff-kazzee/liorui-template-angular")
	if err != nil || entry.Source != SourceCommunity || entry.GitHubURL != "https://github.com/jeff-kazzee/liorui-template-angular" {
		t.Fatalf("unexpected community template: %+v (%v)", entry, err)
	}
	if entries := svc.List(ctx); len(entries) != len(GetDefaultTemplates())+1 || requests.Load() != 2 {
		t.Fatalf("successful catalog should be reused, got %d templates and %d requests", len(entries), requests.Load())
	}
}

func TestOfficialTemplateCatalog(t *testing.T) {
	var list []string
	for _, entry := range GetDefaultTemplates() {
		if entry.ID == "react" || entry.ID == "react-native" || entry.ID == "next" {
			list = append(list, entry.ID)
		}
	}
	if got := len(list); got != 3 {
		t.Fatalf("expected 3 official framework templates, got %v", list)
	}
}

func TestTemplate_DefaultTemplates(t *testing.T) {
	templates := GetDefaultTemplates()
	if len(templates) != 3 {
		t.Fatalf("expected exactly 3 official default templates, got %d", len(templates))
	}

	removedIDs := map[string]bool{
		"saas-dashboard": true,
		"portfolio":      true,
		"landing-page":   true,
		"storefront":     true,
	}
	for _, tmpl := range templates {
		if removedIDs[tmpl.ID] || tmpl.Source == "example" {
			t.Errorf("removed example template %s should not exist in default templates", tmpl.ID)
		}
		if tmpl.Name == "" || tmpl.ThemeID == "" || len(tmpl.Tags) == 0 {
			t.Errorf("template %s has invalid metadata", tmpl.ID)
		}
	}
}

func TestTemplateService_InstantiateTemplate(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "template_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	svc := NewTemplateService()

	// 场景 1: 官方 React 模版实例化，保留默认 React Router 骨架
	req := CreateFromTemplateRequest{
		TemplateID: "react",
		AppName:    "My Web App",
		DestPath:   tempDir,
	}

	res, err := svc.InstantiateTemplate(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error instantiating template: %v", err)
	}
	if res.TemplateID != "react" || res.ThemeID != "default" {
		t.Errorf("expected react template with default theme, got %+v", res)
	}

	// 校验 App.tsx 是否生成且保留 BrowserRouter
	appTsxPath := filepath.Join(tempDir, "src", "App.tsx")
	content, err := os.ReadFile(appTsxPath)
	if err != nil {
		t.Fatalf("expected %s to exist, got err: %v", appTsxPath, err)
	}
	if !strings.Contains(string(content), "BrowserRouter") {
		t.Errorf("expected %s to preserve BrowserRouter", appTsxPath)
	}

	// 场景 2: 已删除的示例模版 ID 与未知模版 ID 均应返回验证错误
	for _, badID := range []string{"saas-dashboard", "portfolio", "landing-page", "storefront", "unknown-tmpl-123"} {
		badReq := CreateFromTemplateRequest{
			TemplateID: badID,
			AppName:    "Bad App",
			DestPath:   tempDir,
		}
		if _, err := svc.InstantiateTemplate(context.Background(), badReq); err == nil {
			t.Fatalf("expected error when instantiating template %q, got nil", badID)
		}
	}
}
