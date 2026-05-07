# Lily Blog 后端数据库与架构设计

## 1. 设计目标

结合现有前端代码 [App.tsx](D:/gostudy/lily_blog/lily_front/src/App.tsx)，博客后端需要支持以下核心页面和能力：

- 首页文章列表
- 文章详情页
- 归档页
- 关于页
- 侧边栏信息展示
- 公告、统计、标签、日历等扩展模块
- 评论系统

后端技术栈要求：

- Go
- Gin
- GORM
- MySQL

本设计目标是先完成一套适合当前前端接入的初版后端方案，优先保证：

- 数据模型清晰
- API 结构稳定
- 分层合理，便于后续扩展后台管理

---

## 2. 前端数据需求分析

从当前前端 `Article` 结构可以抽取出文章所需核心字段：

- `id`
- `title`
- `date`
- `category`
- `words`
- `excerpt`
- `content`
- `tags`
- `image`
- `sticky`
- `author`

这说明后端至少需要覆盖以下业务实体：

- 用户/作者
- 文章
- 分类
- 标签
- 评论
- 站点配置

因此不建议只用一张文章表硬撑，应该至少拆分成文章主表、分类表、标签表、用户表，以及关联表。

---

## 3. 数据库设计

### 3.1 users 表

用于保存管理员和作者信息。

```sql
CREATE TABLE users (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  username VARCHAR(64) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  nickname VARCHAR(64) NOT NULL,
  avatar VARCHAR(255) DEFAULT NULL,
  bio VARCHAR(255) DEFAULT NULL,
  email VARCHAR(128) DEFAULT NULL,
  role VARCHAR(32) NOT NULL DEFAULT 'author',
  status TINYINT NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

用途：

- 后台登录
- 文章作者展示
- 关于页作者资料

### 3.2 categories 表

用于保存文章分类。

```sql
CREATE TABLE categories (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(64) NOT NULL UNIQUE,
  slug VARCHAR(64) NOT NULL UNIQUE,
  description VARCHAR(255) DEFAULT NULL,
  sort INT NOT NULL DEFAULT 0,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

用途：

- 首页展示文章分类
- 分类筛选文章
- 归档页辅助分类

### 3.3 tags 表

用于保存文章标签。

```sql
CREATE TABLE tags (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(64) NOT NULL UNIQUE,
  slug VARCHAR(64) NOT NULL UNIQUE,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

用途：

- 标签列表
- 文章标签展示
- 标签检索文章

### 3.4 articles 表

文章主表，是最核心的数据表。

```sql
CREATE TABLE articles (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  title VARCHAR(255) NOT NULL,
  slug VARCHAR(255) NOT NULL UNIQUE,
  summary VARCHAR(500) DEFAULT NULL,
  content LONGTEXT NOT NULL,
  cover_image VARCHAR(255) DEFAULT NULL,
  author_id BIGINT NOT NULL,
  category_id BIGINT NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'draft',
  is_sticky TINYINT NOT NULL DEFAULT 0,
  allow_comment TINYINT NOT NULL DEFAULT 1,
  word_count INT NOT NULL DEFAULT 0,
  view_count INT NOT NULL DEFAULT 0,
  like_count INT NOT NULL DEFAULT 0,
  published_at DATETIME DEFAULT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL,
  CONSTRAINT fk_articles_author FOREIGN KEY (author_id) REFERENCES users(id),
  CONSTRAINT fk_articles_category FOREIGN KEY (category_id) REFERENCES categories(id)
);
```

字段说明：

- `summary` 对应前端文章摘要 `excerpt`
- `content` 对应文章正文
- `cover_image` 对应文章封面图
- `is_sticky` 对应是否置顶
- `word_count` 对应字数
- `status` 建议支持 `draft`、`published`、`private`

### 3.5 article_tags 表

用于处理文章和标签的多对多关系。

```sql
CREATE TABLE article_tags (
  article_id BIGINT NOT NULL,
  tag_id BIGINT NOT NULL,
  PRIMARY KEY (article_id, tag_id),
  CONSTRAINT fk_article_tags_article FOREIGN KEY (article_id) REFERENCES articles(id),
  CONSTRAINT fk_article_tags_tag FOREIGN KEY (tag_id) REFERENCES tags(id)
);
```

### 3.6 comments 表

用于保存评论和回复评论。

```sql
CREATE TABLE comments (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  article_id BIGINT NOT NULL,
  parent_id BIGINT NOT NULL DEFAULT 0,
  nickname VARCHAR(64) NOT NULL,
  email VARCHAR(128) DEFAULT NULL,
  website VARCHAR(255) DEFAULT NULL,
  content TEXT NOT NULL,
  ip VARCHAR(64) DEFAULT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'pending',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_comments_article FOREIGN KEY (article_id) REFERENCES articles(id)
);
```

说明：

- `parent_id` 用于支持评论回复
- `status` 建议支持 `pending`、`approved`、`rejected`

### 3.7 site_configs 表

用于保存站点基础配置、公告、关于页内容、社交链接等内容。

```sql
CREATE TABLE site_configs (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  config_key VARCHAR(64) NOT NULL UNIQUE,
  config_value TEXT NOT NULL,
  description VARCHAR(255) DEFAULT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

建议保存内容：

- `site_name`
- `site_subtitle`
- `site_notice`
- `about_content`
- `github_url`
- `bilibili_url`
- `wechat_qr`
- `qq_url`

### 3.8 links 表

如果后续要支持友情链接，可以增加该表。

```sql
CREATE TABLE links (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(64) NOT NULL,
  url VARCHAR(255) NOT NULL,
  description VARCHAR(255) DEFAULT NULL,
  logo VARCHAR(255) DEFAULT NULL,
  sort INT NOT NULL DEFAULT 0,
  status TINYINT NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

---

## 4. 数据库关系设计

核心关系如下：

- 一个用户可以发布多篇文章
- 一个分类下可以有多篇文章
- 一篇文章可以拥有多个标签
- 一篇文章可以拥有多条评论

关系示意：

```text
users
  1 -> n articles

categories
  1 -> n articles

articles
  n -> n tags
  1 -> n comments
```

可以进一步理解为：

```text
作者
  -> 文章
    -> 分类
    -> 标签
    -> 评论
```

---

## 5. 前端字段与数据库字段映射

当前前端 `Article` 字段可以映射为：

- `id` <- `articles.id`
- `title` <- `articles.title`
- `date` <- `articles.published_at`
- `category` <- `categories.name`
- `words` <- `articles.word_count`
- `excerpt` <- `articles.summary`
- `content` <- `articles.content`
- `tags` <- `tags.name[]`
- `image` <- `articles.cover_image`
- `sticky` <- `articles.is_sticky`
- `author.name` <- `users.nickname`
- `author.avatar` <- `users.avatar`
- `author.bio` <- `users.bio`

这样前端后续从 API 获取数据时，改动会比较平滑。

---

## 6. 后端架构设计

推荐使用标准分层架构，避免把路由、业务、数据库访问全部堆在一起。

建议目录结构：

```text
lily_back/
  main.go
  internal/
    config/
    handler/
    service/
    repository/
    model/
    dto/
    middleware/
    router/
  tools/
    jwt/
    response/
    logger/
    utils/
  migrations/
  docs/
```

### 6.1 各层职责

#### handler 层

负责：

- 接收 HTTP 请求
- 参数绑定与校验
- 调用 service
- 输出 JSON 响应

示例职责：

- `GET /api/articles`
- `GET /api/articles/:id`
- `GET /api/archive`
- `POST /api/articles/:id/comments`

不建议在这一层直接写复杂业务逻辑。

#### service 层

负责业务编排。

例如：

- 查询首页文章列表并组装分类、标签、作者信息
- 文章详情访问时更新浏览量
- 关于页聚合站点配置和作者资料

#### repository 层

负责数据库访问，封装 GORM 查询逻辑。

例如：

- `FindPublishedArticles`
- `GetArticleDetailByID`
- `ListTags`
- `CreateComment`

#### model 层

负责定义 GORM 模型，映射数据库表结构。

#### dto 层

负责定义 API 输入输出结构，不建议直接把数据库模型作为前端返回值。

例如文章列表 DTO：

```go
type ArticleListItem struct {
    ID          uint64   `json:"id"`
    Title       string   `json:"title"`
    Summary     string   `json:"summary"`
    CoverImage  string   `json:"coverImage"`
    Category    string   `json:"category"`
    Tags        []string `json:"tags"`
    AuthorName  string   `json:"authorName"`
    WordCount   int      `json:"wordCount"`
    PublishedAt string   `json:"publishedAt"`
    IsSticky    bool     `json:"isSticky"`
}
```

这样可以避免数据库结构变化直接影响前端接口。

#### tools 目录

负责放置可复用的通用能力封装，不直接承载业务逻辑。

建议包括：

- `tools/jwt`
- `tools/response`
- `tools/logger`
- `tools/utils`

其中像 JWT 生成、解析、鉴权辅助这类内容，都统一放在 `tools` 目录下管理。

---

## 7. API 模块设计

建议先划分为前台 API 和后台管理 API。

### 7.1 前台 API

用于当前 React 博客页面渲染。

- `GET /api/site`
  - 获取站点基础信息、公告、社交链接
- `GET /api/articles`
  - 获取首页文章分页列表
- `GET /api/articles/:id`
  - 获取文章详情
- `GET /api/articles/archive`
  - 获取归档列表
- `GET /api/categories`
  - 获取分类列表
- `GET /api/tags`
  - 获取标签列表
- `GET /api/about`
  - 获取关于页内容
- `GET /api/stats`
  - 获取站点统计信息
- `GET /api/calendar`
  - 获取某月文章发布日期分布
- `GET /api/articles/:id/comments`
  - 获取评论列表
- `POST /api/articles/:id/comments`
  - 提交评论

### 7.2 后台管理 API

用于未来管理后台。

- `POST /api/admin/login`
- `GET /api/admin/articles`
- `POST /api/admin/articles`
- `PUT /api/admin/articles/:id`
- `DELETE /api/admin/articles/:id`
- `GET /api/admin/comments`
- `PUT /api/admin/comments/:id/review`
- `GET /api/admin/site/config`
- `PUT /api/admin/site/config`

---

## 8. 查询与索引设计建议

为了保证查询性能，建议至少添加以下索引：

- `articles.slug` 唯一索引
- `articles.status` 普通索引
- `articles.category_id` 普通索引
- `articles.author_id` 普通索引
- `articles.published_at` 普通索引
- `articles.is_sticky` 普通索引
- `comments.article_id` 普通索引
- `comments.parent_id` 普通索引
- `tags.slug` 唯一索引
- `categories.slug` 唯一索引

补充建议：

- 列表查询不要直接读取整段 `content`
- 首页文章列表优先查 `summary`
- 详情页再查完整正文

---

## 9. 请求链路设计

建议整体请求链路如下：

```text
React 前端
-> Gin Router
-> Handler
-> Service
-> Repository
-> GORM
-> MySQL
```

以首页文章分页接口为例：

```text
GET /api/articles?page=1&pageSize=3
-> handler 解析分页参数
-> service 调用 repository 查询已发布文章
-> repository 使用 GORM 联表 categories/users，并预加载 tags
-> service 转换为 dto
-> handler 返回 JSON
```

---

## 10. 阶段性开发建议

为了尽快让前端跑通，建议分 3 个阶段实施。

### 第一阶段

先实现支撑当前页面渲染的接口：

- `site`
- `article list`
- `article detail`
- `archive`
- `tags`
- `about`

### 第二阶段

补充互动和统计能力：

- `comment list/create`
- `stats`
- `calendar`

### 第三阶段

实现后台管理：

- 登录认证
- 文章管理
- 分类与标签管理
- 评论审核
- 站点配置管理

---

## 11. 初版方案结论

如果目标是和当前前端顺利对接，推荐的初版后端方案为：

- 核心表：`users`、`articles`、`categories`、`tags`、`article_tags`、`comments`、`site_configs`
- 可选扩展表：`links`
- 后端分层：`handler + service + repository + model + dto`
- 先做前台只读 API，再逐步扩展后台管理
- 列表与详情使用不同 DTO，避免直接暴露 GORM Model

这套设计可以保证：

- 能较好支撑当前前端页面
- 便于后续扩展后台管理系统
- 数据库结构和后端代码职责较清晰

---

## 12. 下一步建议

可以基于这份设计继续推进下面两项工作：

1. 输出完整 MySQL 初始化建表 SQL
2. 按该架构搭建 `Go + Gin + GORM + MySQL` 后端项目骨架
