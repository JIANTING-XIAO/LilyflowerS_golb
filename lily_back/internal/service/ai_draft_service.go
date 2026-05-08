package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"lily_blog/lily_back/internal/config"
	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/repository"
)

type AIDraftService struct {
	cfg            *config.Config
	siteRepo       *repository.SiteRepository
	articleService *ArticleService
	client         *http.Client
}

type aiChatCompletionRequest struct {
	Model    string          `json:"model"`
	Messages []aiChatMessage `json:"messages"`
}

type aiChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type aiChatCompletionResponse struct {
	Choices []struct {
		Message aiChatMessage `json:"message"`
	} `json:"choices"`
}

type aiDraftPayload struct {
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Summary string `json:"summary"`
	Content string `json:"content"`
}

func NewAIDraftService(
	cfg *config.Config,
	siteRepo *repository.SiteRepository,
	articleService *ArticleService,
) *AIDraftService {
	timeout := time.Duration(cfg.AI.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	return &AIDraftService{
		cfg:            cfg,
		siteRepo:       siteRepo,
		articleService: articleService,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (s *AIDraftService) GenerateDraft(req dto.AIDraftGenerateRequest, userID uint64) (*dto.AIDraftGenerateResponse, error) {
	if !s.cfg.AI.Enabled ||
		strings.TrimSpace(s.cfg.AI.BaseURL) == "" ||
		strings.TrimSpace(s.cfg.AI.APIKey) == "" ||
		strings.TrimSpace(s.cfg.AI.Model) == "" {
		return nil, ErrAIConfigMissing
	}

	configs, err := s.siteRepo.GetConfigMap()
	if err != nil {
		return nil, err
	}

	systemPrompt := getOrDefault(configs, "ai_draft_system_prompt", strings.TrimSpace(s.cfg.AI.SystemPrompt))
	userPrompt := buildAIDraftPrompt(req, configs)

	payload, err := s.requestDraft(systemPrompt, userPrompt)
	if err != nil {
		return nil, err
	}

	allowComment := true
	if req.AllowComment != nil {
		allowComment = *req.AllowComment
	}

	article, err := s.articleService.Create(dto.SaveArticleRequest{
		Title:        firstNonEmpty(payload.Title, strings.TrimSpace(req.Topic)),
		Slug:         firstNonEmpty(normalizeSlug(payload.Slug), normalizeSlug(payload.Title), normalizeSlug(req.Topic)),
		Summary:      strings.TrimSpace(payload.Summary),
		Content:      strings.TrimSpace(payload.Content),
		CoverImage:   strings.TrimSpace(req.CoverImage),
		CategoryID:   req.CategoryID,
		TagIDs:       req.TagIDs,
		Status:       "draft",
		IsSticky:     false,
		AllowComment: allowComment,
		PublishedAt:  "",
	}, userID)
	if err != nil {
		return nil, err
	}

	return &dto.AIDraftGenerateResponse{
		Article:       *article,
		Provider:      strings.TrimSpace(s.cfg.AI.BaseURL),
		Model:         strings.TrimSpace(s.cfg.AI.Model),
		PromptPreview: userPrompt,
	}, nil
}

func (s *AIDraftService) requestDraft(systemPrompt, userPrompt string) (*aiDraftPayload, error) {
	requestBody := aiChatCompletionRequest{
		Model: strings.TrimSpace(s.cfg.AI.Model),
		Messages: []aiChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	endpoint := buildAIEndpoint(strings.TrimSpace(s.cfg.AI.BaseURL), strings.TrimSpace(s.cfg.AI.WireAPI))
	httpReq, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(s.cfg.AI.APIKey))

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAIProviderFailed, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("%w: %s", ErrAIProviderFailed, strings.TrimSpace(string(raw)))
	}

	var completion aiChatCompletionResponse
	if err := json.Unmarshal(raw, &completion); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAIResponseInvalid, err)
	}
	if len(completion.Choices) == 0 {
		return nil, ErrAIResponseInvalid
	}

	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	content = extractJSONObject(content)
	if content == "" {
		return nil, ErrAIResponseInvalid
	}

	var payload aiDraftPayload
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAIResponseInvalid, err)
	}
	if strings.TrimSpace(payload.Content) == "" {
		return nil, ErrAIResponseInvalid
	}
	return &payload, nil
}

func buildAIDraftPrompt(req dto.AIDraftGenerateRequest, configs map[string]string) string {
	var builder strings.Builder

	builder.WriteString("请围绕以下主题生成一篇适合中文个人技术博客的 Markdown 草稿。\n")
	builder.WriteString("请严格输出 JSON 对象，不要输出 Markdown 代码块，不要添加额外说明。\n")
	builder.WriteString("JSON 字段必须包含: title, slug, summary, content。\n")
	builder.WriteString("其中 content 需要是完整 Markdown 正文，适合后续人工审核后发布。\n\n")

	builder.WriteString("主题: " + strings.TrimSpace(req.Topic) + "\n")
	if tone := strings.TrimSpace(req.Tone); tone != "" {
		builder.WriteString("语气: " + tone + "\n")
	}
	if audience := strings.TrimSpace(req.Audience); audience != "" {
		builder.WriteString("目标读者: " + audience + "\n")
	}
	if summaryHint := strings.TrimSpace(req.SummaryHint); summaryHint != "" {
		builder.WriteString("摘要提示: " + summaryHint + "\n")
	}
	if style := strings.TrimSpace(configs["ai_draft_style"]); style != "" {
		builder.WriteString("写作风格要求: " + style + "\n")
	}
	if cta := strings.TrimSpace(configs["ai_draft_cta"]); cta != "" {
		builder.WriteString("收尾建议: " + cta + "\n")
	}
	if len(req.Keywords) > 0 {
		builder.WriteString("关键词: " + strings.Join(req.Keywords, "、") + "\n")
	}
	if len(req.Outline) > 0 {
		builder.WriteString("建议大纲:\n")
		for index, item := range req.Outline {
			builder.WriteString(fmt.Sprintf("%d. %s\n", index+1, strings.TrimSpace(item)))
		}
	}

	builder.WriteString("\n输出要求:\n")
	builder.WriteString("- 标题简洁明确，不要标题党。\n")
	builder.WriteString("- summary 控制在 80 到 140 字内。\n")
	builder.WriteString("- content 至少包含前言、主体小节、总结三个部分。\n")
	builder.WriteString("- 不要虚构外部数据或不存在的项目结果，无法确认的地方用审慎表述。\n")
	builder.WriteString("- 输出的 slug 使用英文、小写、连字符形式。\n")

	return builder.String()
}

func extractJSONObject(raw string) string {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	trimmed = strings.TrimSpace(trimmed)

	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start == -1 || end == -1 || end < start {
		return ""
	}
	return trimmed[start : end+1]
}

var nonSlugPattern = regexp.MustCompile(`[^a-z0-9]+`)

func normalizeSlug(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = nonSlugPattern.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	if value == "" {
		return fmt.Sprintf("ai-draft-%d", time.Now().Unix())
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, item := range values {
		if strings.TrimSpace(item) != "" {
			return strings.TrimSpace(item)
		}
	}
	return ""
}

func buildAIEndpoint(baseURL, wireAPI string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	switch strings.TrimSpace(wireAPI) {
	case "", "chat.completions":
		return base + "/chat/completions"
	default:
		path := strings.TrimSpace(wireAPI)
		path = strings.TrimPrefix(path, "/")
		path = strings.ReplaceAll(path, ".", "/")
		return base + "/" + path
	}
}
