# Lily Blog 后端数据库与架构设计

## 1. 设计目标

结合当前前端实现 [App.tsx](D:/gostudy/lily_blog/lily_front/src/App.tsx)，后端需要先稳定支撑以下页面与能力：

- 首页文章列表
- 文章详情页
- 归档页
- 关于页
- 分类与标签列表
- 站点统计信息
- 评论查询与评论提交
- 后台文章、分类、标签、评论管理

当前项目后端技术栈为：

- Go
- Gin
- GORM
- MySQL

本设计文档的目标是梳理一套适合当前项目的初版后端方案，优先保证：

- 数据模型清晰
- API 结构稳定
- 分层职责明确
- 便于后续扩展后台管理与更多内容模块

---

## 2. 前端数据需求分析

根据现有前端页面，文章相关数据至少需要包含以下字段：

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

这意味着后端不能只依赖单张文章表，还需要配套的业务实体：

- 用户 / 作者
- 文章
- 分类
- 标签
- 评论
- 站点配置

为了避免后续字段持续堆积在单表中，推荐按“主实体 + 关联关系”的方式设计数据库。

---

## 3. 数据库设计

### 3.1 users 表

用于保存管理员与作者信息。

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
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL
);
```

用途：

- 后台登录认证
- 文章作者信息展示
- 关于页作者资料展示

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
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL
);
```

用途：

- 首页展示文章分类
- 分类筛选文章
- 为归档、侧栏等页面提供聚合维度

### 3.3 tags 表

用于保存文章标签。

```sql
CREATE TABLE tags (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(64) NOT NULL UNIQUE,
  slug VARCHAR(64) NOT NULL UNIQUE,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL
);
```

用途：

- 标签列表展示
- 文章标签渲染
- 标签维度检索

### 3.4 articles 表

文章主表，是博客最核心的数据表。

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
  deleted_at DATETIME DEFAULT NULL
);
```

字段说明：

- `summary` 对应前端文章摘要 `excerpt`
- `content` 对应文章正文
- `cover_image` 对应文章封面图
- `is_sticky` 表示是否置顶
- `word_count` 用于显示阅读字数
- `status` 建议支持 `draft`、`published`、`private`

### 3.5 article_tags 表

用于维护文章与标签的多对多关系。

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

用于保存评论与回复评论。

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
  deleted_at DATETIME DEFAULT NULL
);
```

字段建议：

- `parent_id = 0` 表示一级评论
- `status` 可用于待审核、已通过、已拒绝

### 3.7 site_configs 表

用于保存站点配置。

```sql
CREATE TABLE site_configs (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  config_key VARCHAR(64) NOT NULL UNIQUE,
  config_value TEXT NOT NULL,
  description VARCHAR(255) DEFAULT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL
);
```

用途：

- 关于页内容
- 站点公告
- 页脚信息
- 统计开关或展示文案

### 3.8 links 表

用于保存友情链接等扩展展示数据。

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
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL
);
```

---

## 4. 当前项目落地情况

目前数据库初始化脚本 [init.sql](D:/gostudy/lily_blog/lily_back/migrations/init.sql) 已经覆盖了本文档中的核心表结构：

- `users`
- `categories`
- `tags`
- `articles`
- `article_tags`
- `comments`
- `site_configs`
- `links`

这说明设计与现有代码是基本一致的，后续文档维护应以迁移脚本和代码模型为准。

---

## 5. 代码分层设计

当前后端分层可以概括为：

```text
router -> handler -> service -> repository -> model -> database
```

各层职责建议如下：

- `router`
  - 注册路由、中间件、静态资源
- `handler`
  - 处理 HTTP 请求与响应
  - 参数绑定、参数校验、状态码返回
- `service`
  - 承载业务逻辑
  - 组装多个 repository 的结果
- `repository`
  - 负责数据库查询与持久化
- `model`
  - 数据表结构映射
- `dto`
  - 面向前端的输出结构，避免直接暴露数据库模型

这种设计的优势：

- 便于测试
- 便于替换实现
- 代码职责更清晰

---

## 6. 当前路由设计

根据 [router.go](D:/gostudy/lily_blog/lily_back/internal/router/router.go)，项目当前已实现的主要路由如下。

### 6.1 公共接口

- `GET /health`
- `GET /api/site`
- `GET /api/about`
- `GET /api/tags`
- `GET /api/categories`
- `GET /api/stats`
- `GET /api/articles`
- `GET /api/articles/archive`
- `GET /api/articles/calendar`
- `GET /api/articles/:id`
- `GET /api/articles/:id/comments`
- `POST /api/articles/:id/comments`
- `POST /api/admin/login`

### 6.2 后台接口

- `GET /api/admin/dashboard`
- `GET /api/admin/articles`
- `POST /api/admin/articles`
- `PUT /api/admin/articles/:id`
- `DELETE /api/admin/articles/:id`
- `GET /api/admin/comments`
- `PUT /api/admin/comments/:id/review`
- `GET /api/admin/categories`
- `POST /api/admin/categories`
- `PUT /api/admin/categories/:id`
- `DELETE /api/admin/categories/:id`
- `GET /api/admin/tags`
- `POST /api/admin/tags`
- `PUT /api/admin/tags/:id`
- `DELETE /api/admin/tags/:id`

---

## 7. API 设计建议

### 7.1 前台只读 API

前台接口建议保持“展示优先、字段稳定、返回结构清晰”。

- 文章列表接口返回摘要信息即可，不必返回全文
- 文章详情接口再返回完整 `content`
- 分类、标签、归档接口可以提供聚合统计字段
- 评论列表建议返回树状结构或显式的父子关系

### 7.2 后台管理 API

后台接口建议优先保证：

- 登录后访问控制
- 输入校验
- 明确的错误码和错误信息
- 软删除而不是物理删除

---

## 8. 索引与查询建议

为了保证常见列表页和详情页的查询性能，建议至少保留以下索引：

- `articles.slug`
- `articles.status`
- `articles.author_id`
- `articles.category_id`
- `articles.is_sticky`
- `articles.published_at`
- `comments.article_id`
- `comments.parent_id`
- `categories.slug`
- `tags.slug`

补充建议：

- 列表查询不要直接读取完整 `content`
- 首页列表优先返回 `summary`
- 详情页再按需查询全文

---

## 9. 请求链路示意

整体请求链路可表示为：

```text
React Frontend
-> Gin Router
-> Handler
-> Service
-> Repository
-> GORM
-> MySQL
```

以文章分页接口为例：

```text
GET /api/articles?page=1&pageSize=3
-> handler 解析分页参数
-> service 组织筛选条件
-> repository 查询已发布文章
-> repository 关联 categories / users / tags
-> service 转换为 DTO
-> handler 返回 JSON
```

---

## 10. 分阶段开发建议

### 第一阶段

先保证前台展示接口可用：

- `site`
- `article list`
- `article detail`
- `archive`
- `tags`
- `about`

### 第二阶段

补齐互动与统计能力：

- `comment list/create`
- `stats`
- `calendar`

### 第三阶段

完善后台管理：

- 登录认证
- 文章管理
- 分类与标签管理
- 评论审核
- 站点配置管理

---

## 11. 初版方案结论

如果目标是与当前前端稳定对接，推荐的初版后端方案如下：

- 核心表：`users`、`articles`、`categories`、`tags`、`article_tags`、`comments`、`site_configs`
- 可选扩展表：`links`
- 后端分层：`router + handler + service + repository + model + dto`
- 先完成前台只读 API，再逐步补全后台管理能力
- 列表页与详情页使用不同 DTO，避免直接暴露 GORM Model

这套方案能够兼顾：

- 当前页面渲染需求
- 后续后台管理扩展
- 数据结构与代码职责的可维护性

---

## 12. 下一步建议

可以基于这份设计继续推进以下工作：

1. 持续校正文档，使其与 [init.sql](D:/gostudy/lily_blog/lily_back/migrations/init.sql) 和代码实现保持一致
2. 为 `service` 和 `handler` 层补充单元测试
3. 在新增数据表或接口时同步更新本文档
