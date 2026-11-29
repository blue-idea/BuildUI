package template

import (
	"context"

	"buildui/internal/errs"
	"buildui/internal/scaffold"
)

// AppTemplate 应用预置模版元数据
type AppTemplate struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	Icon        string   `json:"icon"`
	ThemeID     string   `json:"themeId"`
	Source      string   `json:"source"`
	Platform    string   `json:"platform"`
	GitHubURL   string   `json:"githubUrl,omitempty"`
	ImageURL    string   `json:"imageUrl,omitempty"`
}

// CreateFromTemplateRequest 从模版创建应用请求结构
type CreateFromTemplateRequest struct {
	TemplateID string `json:"templateId"`
	AppName    string `json:"appName"`
	DestPath   string `json:"destPath"`
}

// TemplateInstanceResult 模版实例化返回结果
type TemplateInstanceResult struct {
	TemplateID string `json:"templateId"`
	AppName    string `json:"appName"`
	DestPath   string `json:"destPath"`
	ThemeID    string `json:"themeId"`
}

// InstantiateTemplate 根据模版 ID 实例化项目脚手架
func (s *TemplateService) InstantiateTemplate(ctx context.Context, req CreateFromTemplateRequest) (*TemplateInstanceResult, error) {
	if req.DestPath == "" {
		return nil, errs.NewValidationError("destination path cannot be empty", nil)
	}
	entry, err := s.Lookup(ctx, req.TemplateID)
	if err != nil {
		return nil, err
	}
	if entry.Source == SourceCommunity {
		err = s.copyCommunity(ctx, entry, req.DestPath)
	} else {
		err = scaffold.ExtractForTemplate(req.DestPath, req.AppName, entry.ID)
	}
	if err != nil {
		return nil, err
	}
	return &TemplateInstanceResult{
		TemplateID: entry.ID,
		AppName:    req.AppName,
		DestPath:   req.DestPath,
		ThemeID:    entry.ThemeID,
	}, nil
}
