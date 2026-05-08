package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"lily_blog/lily_back/internal/config"
	"lily_blog/lily_back/internal/dto"
)

type AIService struct {
	cfg    config.AIConfig
	client *http.Client
}

func NewAIService(cfg config.AIConfig) *AIService {
	timeout := cfg.TimeoutSeconds
	if timeout <= 0 {
		timeout = 60
	}

	return &AIService{
		cfg: cfg,
		client: &http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		},
	}
}

func (s *AIService) GenerateArticleDraft(req dto.GenerateArticleDraftRequest) (*dto.GenerateArticleDraftResponse, error) {
	if !s.cfg.Enabled || strings.TrimSpace(s.cfg.APIKey) == "" || strings.TrimSpace(s.cfg.BaseURL) == "" || strings.TrimSpace(s.cfg.Model) == "" {
		return nil, ErrAIUnavailable
	}

	payload := map[string]any{
		"model": s.cfg.Model,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": defaultAISystemPrompt(s.cfg.SystemPrompt),
			},
			{
				"role":    "user",
				"content": buildGenerateDraftPrompt(req),
			},
		},
		"temperature": 0.8,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal ai request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(context.Background(), http.MethodPost, s.endpoint(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create ai request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("call ai service: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read ai response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ai service returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var completion struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &completion); err != nil {
		return nil, fmt.Errorf("parse ai response: %w", err)
	}
	if len(completion.Choices) == 0 || strings.TrimSpace(completion.Choices[0].Message.Content) == "" {
		return nil, fmt.Errorf("ai response is empty")
	}

	result, err := parseGeneratedDraft(completion.Choices[0].Message.Content)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(result.Title) == "" || strings.TrimSpace(result.Content) == "" {
		return nil, fmt.Errorf("ai draft is incomplete")
	}
	if strings.TrimSpace(result.Slug) == "" {
		result.Slug = fallbackSlug()
	}
	return result, nil
}

func (s *AIService) endpoint() string {
	base := strings.TrimRight(s.cfg.BaseURL, "/")
	wireAPI := strings.TrimSpace(strings.ToLower(s.cfg.WireAPI))
	switch wireAPI {
	case "", "chat.completions":
		return base + "/chat/completions"
	default:
		return base + "/chat/completions"
	}
}

func defaultAISystemPrompt(prompt string) string {
	trimmed := strings.TrimSpace(prompt)
	if trimmed != "" {
		return trimmed
	}
	return "你是一名中文技术博客写作助手，请输出适合人工审核的 Markdown 草稿。"
}

func buildGenerateDraftPrompt(req dto.GenerateArticleDraftRequest) string {
	keywords := "无"
	if len(req.Keywords) > 0 {
		keywords = strings.Join(req.Keywords, "、")
	}
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "未指定"
	}
	tone := strings.TrimSpace(req.Tone)
	if tone == "" {
		tone = "专业"
	}

	return fmt.Sprintf(
		"请围绕以下主题生成一篇适合博客后台人工审核后再发布的中文技术文章草稿。\n\n主题：%s\n语气：%s\n建议分类：%s\n关键词：%s\n\n请严格只返回 JSON，不要返回额外说明，不要使用 Markdown 代码块。\nJSON 结构必须是：{\"title\":\"\",\"slug\":\"\",\"summary\":\"\",\"content\":\"\",\"suggestedCategory\":\"\",\"suggestedTags\":[\"\",\"\"]}\n\n要求：\n1. title 是中文标题。\n2. slug 使用英文小写和连字符，适合 URL。\n3. summary 控制在 120 字以内。\n4. content 使用 Markdown，包含简介、小标题、正文、总结。\n5. suggestedTags 提供 3 到 5 个标签。\n6. 内容要可读、自然，不要像提示词回显。",
		strings.TrimSpace(req.Topic),
		tone,
		category,
		keywords,
	)
}

func parseGeneratedDraft(raw string) (*dto.GenerateArticleDraftResponse, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start == -1 || end == -1 || start >= end {
		return nil, fmt.Errorf("ai response is not valid json")
	}

	var result dto.GenerateArticleDraftResponse
	if err := json.Unmarshal([]byte(cleaned[start:end+1]), &result); err != nil {
		return nil, fmt.Errorf("parse ai draft json: %w", err)
	}

	result.Title = strings.TrimSpace(result.Title)
	result.Slug = normalizeSlug(result.Slug)
	result.Summary = strings.TrimSpace(result.Summary)
	result.Content = strings.TrimSpace(result.Content)
	result.SuggestedCategory = strings.TrimSpace(result.SuggestedCategory)
	result.SuggestedTags = trimStrings(result.SuggestedTags)

	return &result, nil
}

func normalizeSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "_", "-")
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteRune('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func fallbackSlug() string {
	return "ai-draft-" + time.Now().Format("20060102150405")
}

func trimStrings(items []string) []string {
	result := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}
