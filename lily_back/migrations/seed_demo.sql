USE lily_blog;

INSERT INTO users (id, username, password_hash, nickname, avatar, bio, email, role, status)
VALUES
  (1, 'admin', '$2a$10$demo_hash_replace_me', 'LANSGANBS', 'https://example.com/avatar.jpg', '热爱算法、后端与工程实践。', 'admin@example.com', 'admin', 1)
ON DUPLICATE KEY UPDATE nickname = VALUES(nickname), avatar = VALUES(avatar), bio = VALUES(bio);

INSERT INTO categories (id, name, slug, description, sort)
VALUES
  (1, '算法竞赛', 'algorithm', '算法竞赛与训练笔记', 1),
  (2, '项目开发', 'project-dev', '项目开发与框架实践', 2),
  (3, '技术探索', 'tech-deep-dive', '技术原理与性能分析', 3)
ON DUPLICATE KEY UPDATE name = VALUES(name), description = VALUES(description), sort = VALUES(sort);

INSERT INTO tags (id, name, slug)
VALUES
  (1, 'C++', 'cpp'),
  (2, 'Golang', 'golang'),
  (3, 'CloudWeGo', 'cloudwego'),
  (4, 'Kitex', 'kitex'),
  (5, '算法竞赛', 'algorithm-contest'),
  (6, '环境配置', 'environment'),
  (7, 'JSON', 'json'),
  (8, '压缩', 'compression')
ON DUPLICATE KEY UPDATE name = VALUES(name);

INSERT INTO articles (
  id, title, slug, summary, content, cover_image, author_id, category_id, status,
  is_sticky, allow_comment, word_count, view_count, like_count, published_at
)
VALUES
  (
    1,
    'Sublime Text 4 算法竞赛配置指南',
    'sublime-text-4-acm-setup',
    '从编辑器安装、插件配置到 C++ 编译运行，这篇文章整理了适合算法竞赛的 Sublime Text 4 开发环境搭建方案。',
    '## 核心内容\n\n这是一篇用于前端联调的示例文章正文。后续你可以在后台中替换成真实 Markdown 内容。\n\n- 编辑器安装\n- 插件配置\n- 编译运行\n',
    '',
    1,
    1,
    'published',
    1,
    1,
    1491,
    128,
    24,
    '2025-10-12 10:00:00'
  ),
  (
    2,
    'CloudWeGo-Kitex 架构拆解',
    'cloudwego-kitex-deep-dive',
    '从 Netpoll、IDL 代码生成到服务治理，梳理 Kitex 在高性能 RPC 场景中的核心设计。',
    '## Kitex 观察\n\n这是一篇用于前端联调的示例正文，介绍 RPC 框架的核心思路。\n',
    'https://example.com/cover-kitex.jpg',
    1,
    2,
    'published',
    0,
    1,
    1542,
    96,
    18,
    '2026-02-05 20:00:00'
  ),
  (
    3,
    '列式 JSON 压缩实践',
    'columnar-json-compression',
    '讨论如何通过列式存储与字段字典优化 JSON 传输体积，并兼顾可维护性。',
    '## 实践说明\n\n这里放一篇技术探索类文章，方便归档和列表接口联调。\n',
    '',
    1,
    3,
    'published',
    0,
    1,
    2341,
    44,
    9,
    '2026-03-30 09:30:00'
  )
ON DUPLICATE KEY UPDATE
  title = VALUES(title),
  slug = VALUES(slug),
  summary = VALUES(summary),
  content = VALUES(content),
  cover_image = VALUES(cover_image),
  category_id = VALUES(category_id),
  status = VALUES(status),
  is_sticky = VALUES(is_sticky),
  allow_comment = VALUES(allow_comment),
  word_count = VALUES(word_count),
  view_count = VALUES(view_count),
  like_count = VALUES(like_count),
  published_at = VALUES(published_at);

INSERT INTO article_tags (article_id, tag_id)
VALUES
  (1, 1),
  (1, 5),
  (1, 6),
  (2, 2),
  (2, 3),
  (2, 4),
  (3, 7),
  (3, 8)
ON DUPLICATE KEY UPDATE article_id = VALUES(article_id);

INSERT INTO site_configs (config_key, config_value, description)
VALUES
  ('site_name', 'LANSGANBS', '站点名称'),
  ('profile_name', 'LANSGANBS', '首页侧边栏名称'),
  ('profile_subtitle', 'Full-Stack Developer / Algorithm Enthusiast', '首页侧边栏副标题'),
  ('profile_bio', '热爱算法、后端和工程实践，记录学习与项目过程。', '首页侧边栏简介'),
  ('profile_avatar', 'https://example.com/avatar.jpg', '首页头像'),
  ('site_notice', '欢迎来到我的博客，这里分享编程、算法与项目实践。', '首页公告'),
  ('notice_title', '公告', '公告标题'),
  ('notice_button_text', '关于本站', '公告按钮文案'),
  ('hero_title', 'LANSGANBS', '首页头图主标题'),
  ('hero_subtitle', 'A resilient spirit turns every challenge into growth.', '首页头图副标题'),
  ('hero_background_image', 'https://example.com/hero.jpg', '首页头图背景'),
  ('about_name', 'LANSGANBS', '关于页名称'),
  ('about_title', 'Full-Stack Developer / Algorithm Enthusiast', '关于页头衔'),
  ('about_content', '热爱算法、性能优化与优雅的代码设计，专注 Go、C++ 与现代前端技术。', '关于页简介'),
  ('about_avatar', 'https://example.com/avatar.jpg', '关于页头像'),
  ('github_url', 'https://github.com/example', 'GitHub 链接'),
  ('bilibili_url', 'https://space.bilibili.com/example', 'Bilibili 链接'),
  ('wechat_url', 'https://example.com/wechat', '微信链接'),
  ('qq_url', 'https://example.com/qq', 'QQ 链接'),
  ('skill_go', '95', 'Go 技能值'),
  ('skill_frontend', '90', '前端技能值'),
  ('skill_cpp', '85', 'C++ 技能值'),
  ('skill_distributed', '80', '分布式技能值'),
  ('timeline_1_title', 'Senior Backend Engineer', '时间线 1 标题'),
  ('timeline_1_subtitle', 'Tech Innovations Co.', '时间线 1 副标题'),
  ('timeline_1_date', '2023 - Present', '时间线 1 时间'),
  ('timeline_1_description', '负责高性能 RPC 和分布式系统相关研发。', '时间线 1 描述'),
  ('timeline_2_title', 'Algorithm Instructor', '时间线 2 标题'),
  ('timeline_2_subtitle', 'Competitive CP Training', '时间线 2 副标题'),
  ('timeline_2_date', '2021 - 2023', '时间线 2 时间'),
  ('timeline_2_description', '主讲算法竞赛中的进阶专题与训练方法。', '时间线 2 描述'),
  ('project_1_name', 'FastCache-Go', '项目 1 名称'),
  ('project_1_description', 'A zero-GC lockless cache implementation in Go.', '项目 1 描述'),
  ('project_1_stars', '520', '项目 1 star 数'),
  ('project_2_name', 'Algo-Visual', '项目 2 名称'),
  ('project_2_description', 'Visualizing complex data structures and algorithms.', '项目 2 描述'),
  ('project_2_stars', '340', '项目 2 star 数')
ON DUPLICATE KEY UPDATE config_value = VALUES(config_value), description = VALUES(description);
