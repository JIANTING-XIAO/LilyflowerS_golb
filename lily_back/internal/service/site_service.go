package service

import (
	"strconv"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/repository"
)

type SiteService struct {
	siteRepo     *repository.SiteRepository
	articleRepo  *repository.ArticleRepository
	tagRepo      *repository.TagRepository
	categoryRepo *repository.CategoryRepository
	commentRepo  *repository.CommentRepository
}

func NewSiteService(
	siteRepo *repository.SiteRepository,
	articleRepo *repository.ArticleRepository,
	tagRepo *repository.TagRepository,
	categoryRepo *repository.CategoryRepository,
	commentRepo *repository.CommentRepository,
) *SiteService {
	return &SiteService{
		siteRepo:     siteRepo,
		articleRepo:  articleRepo,
		tagRepo:      tagRepo,
		categoryRepo: categoryRepo,
		commentRepo:  commentRepo,
	}
}

func (s *SiteService) GetSiteProfile() (*dto.SiteProfile, error) {
	configs, err := s.siteRepo.GetConfigMap()
	if err != nil {
		return nil, err
	}

	return &dto.SiteProfile{
		Name:     getOrDefault(configs, "profile_name", getOrDefault(configs, "site_name", "LANSGANBS")),
		Subtitle: configs["profile_subtitle"],
		Avatar:   configs["profile_avatar"],
		Bio:      configs["profile_bio"],
		SiteName: configs["site_name"],
		Socials: []dto.SocialLink{
			{Name: "GitHub", URL: configs["github_url"], Icon: "github"},
			{Name: "Bilibili", URL: configs["bilibili_url"], Icon: "tv"},
			{Name: "WeChat", URL: configs["wechat_url"], Icon: "message-circle"},
			{Name: "QQ", URL: configs["qq_url"], Icon: "message-square"},
		},
		Stats: []dto.StatBlock{
			{Label: "文章", Value: getOrDefault(configs, "profile_article_count_text", "持续更新")},
			{Label: "标签", Value: getOrDefault(configs, "profile_tag_count_text", "多主题")},
		},
		Notice: dto.NoticeBlock{
			Title:   getOrDefault(configs, "notice_title", "公告"),
			Content: getOrDefault(configs, "site_notice", "欢迎来到我的博客，这里分享编程、算法与项目实践。"),
			Button:  getOrDefault(configs, "notice_button_text", "关于本站"),
		},
		Hero: dto.HeroBlock{
			Title:           getOrDefault(configs, "hero_title", getOrDefault(configs, "site_name", "LANSGANBS")),
			Subtitle:        getOrDefault(configs, "hero_subtitle", "A resilient spirit turns every challenge into growth."),
			BackgroundImage: configs["hero_background_image"],
		},
	}, nil
}

func (s *SiteService) GetAbout() (*dto.AboutResponse, error) {
	configs, err := s.siteRepo.GetConfigMap()
	if err != nil {
		return nil, err
	}

	return &dto.AboutResponse{
		Name:   getOrDefault(configs, "about_name", getOrDefault(configs, "site_name", "LANSGANBS")),
		Title:  getOrDefault(configs, "about_title", "Full-Stack Developer / Algorithm Enthusiast"),
		Avatar: configs["about_avatar"],
		Bio:    getOrDefault(configs, "about_content", "热爱算法、性能优化与优雅的代码设计。"),
		Socials: []dto.SocialLink{
			{Name: "GitHub", URL: configs["github_url"], Icon: "github"},
			{Name: "Bilibili", URL: configs["bilibili_url"], Icon: "tv"},
			{Name: "WeChat", URL: configs["wechat_url"], Icon: "message-circle"},
		},
		Skills: []dto.SkillItem{
			{Label: "Golang / Kitex / Hertz", Progress: parseInt(configs["skill_go"], 95)},
			{Label: "Modern React / TypeScript", Progress: parseInt(configs["skill_frontend"], 90)},
			{Label: "C++ & Competitive Programming", Progress: parseInt(configs["skill_cpp"], 85)},
			{Label: "Distributed Systems / gRPC", Progress: parseInt(configs["skill_distributed"], 80)},
		},
		Timeline: []dto.TimelineItem{
			{
				Title:       getOrDefault(configs, "timeline_1_title", "Senior Backend Engineer"),
				Subtitle:    getOrDefault(configs, "timeline_1_subtitle", "Tech Innovations Co."),
				Date:        getOrDefault(configs, "timeline_1_date", "2023 - Present"),
				Description: getOrDefault(configs, "timeline_1_description", "负责高性能 RPC 和分布式系统相关研发。"),
			},
			{
				Title:       getOrDefault(configs, "timeline_2_title", "Algorithm Instructor"),
				Subtitle:    getOrDefault(configs, "timeline_2_subtitle", "Competitive CP Training"),
				Date:        getOrDefault(configs, "timeline_2_date", "2021 - 2023"),
				Description: getOrDefault(configs, "timeline_2_description", "主讲算法竞赛中的进阶专题与训练方法。"),
			},
		},
		Projects: []dto.ProjectItem{
			{
				Name:        getOrDefault(configs, "project_1_name", "FastCache-Go"),
				Description: getOrDefault(configs, "project_1_description", "A zero-GC lockless cache implementation in Go."),
				Stars:       parseInt(configs["project_1_stars"], 520),
			},
			{
				Name:        getOrDefault(configs, "project_2_name", "Algo-Visual"),
				Description: getOrDefault(configs, "project_2_description", "Visualizing complex data structures and algorithms."),
				Stars:       parseInt(configs["project_2_stars"], 340),
			},
		},
	}, nil
}

func (s *SiteService) Stats() (*dto.SiteStatsResponse, error) {
	articleCount, err := s.articleRepo.CountPublished()
	if err != nil {
		return nil, err
	}
	categoryCount, err := s.categoryRepo.Count()
	if err != nil {
		return nil, err
	}
	tagCount, err := s.tagRepo.Count()
	if err != nil {
		return nil, err
	}
	commentCount, err := s.commentRepo.CountApproved()
	if err != nil {
		return nil, err
	}

	return &dto.SiteStatsResponse{
		ArticleCount:  articleCount,
		CategoryCount: categoryCount,
		TagCount:      tagCount,
		CommentCount:  commentCount,
	}, nil
}

func (s *SiteService) Tags() ([]dto.TagItem, error) {
	tags, err := s.tagRepo.ListAll()
	if err != nil {
		return nil, err
	}

	result := make([]dto.TagItem, 0, len(tags))
	for _, tag := range tags {
		result = append(result, dto.TagItem{
			ID:   tag.ID,
			Name: tag.Name,
			Slug: tag.Slug,
		})
	}
	return result, nil
}

func getOrDefault(values map[string]string, key, fallback string) string {
	if value := values[key]; value != "" {
		return value
	}
	return fallback
}

func parseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
