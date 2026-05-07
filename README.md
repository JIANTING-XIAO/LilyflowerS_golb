# Lily Blog 项目说明

`Lily Blog` 是一个前后端分离的个人博客项目，包含博客前台展示、文章详情、归档、分类标签、评论，以及后台文章管理等功能。

项目技术栈如下：

- 前端：React + TypeScript + Vite
- 后端：Go + Gin + GORM
- 数据库：MySQL

## 目录结构

```text
lily_blog/
  lily_back/   后端服务
  lily_front/  前端页面
  go.mod       Go 模块定义
```

## 功能简介

当前项目已经包含以下主要能力：

- 首页文章列表展示
- 文章详情页
- 文章归档页
- 关于页
- 分类与标签筛选
- 评论列表与评论提交
- 站点统计信息
- 后台登录与文章管理接口

## 环境要求

启动项目前，请先准备以下环境：

- Go `1.21` 或更高版本
- Node.js `18+`，建议同时安装 `npm`
- MySQL `8.x`

## 安装依赖

### 1. 安装后端依赖

在项目根目录执行：

```powershell
cd D:\gostudy\lily_blog
go mod tidy
```

### 2. 安装前端依赖

进入前端目录执行：

```powershell
cd D:\gostudy\lily_blog\lily_front
npm install
```

## 数据库初始化

### 1. 创建数据库表

先在 MySQL 中执行初始化脚本：

```text
lily_back/migrations/init.sql
```

这个脚本会创建博客所需的核心表，例如：

- `users`
- `articles`
- `categories`
- `tags`
- `article_tags`
- `comments`
- `site_configs`

### 2. 导入初始演示数据

如果你希望本地启动后直接看到演示内容，可以继续执行：

```text
lily_back/migrations/bootstrap_once.sql
```

注意：

- 该脚本适合全新数据库初始化时执行一次
- 如果重复执行，可能因为唯一约束导致报错

## 后端配置

后端默认从下面这个文件读取配置：

```text
lily_back/config/app.yaml
```

为了避免把数据库账号密码提交到远端仓库，建议你：

1. 参考示例文件 `lily_back/config/app.example.yaml`
2. 在本地创建自己的 `lily_back/config/app.yaml`
3. 把数据库连接信息改成你自己的本地配置

你也可以通过环境变量覆盖配置，示例见：

```text
lily_back/.env.example
```

## 启动项目

### 1. 启动后端

在后端目录执行：

```powershell
cd D:\gostudy\lily_blog\lily_back
go run main.go
```

默认情况下，后端会启动在：

```text
http://127.0.0.1:8080
```

健康检查接口：

```text
GET /health
```

完整地址示例：

```text
http://127.0.0.1:8080/health
```

### 2. 启动前端

在前端目录执行：

```powershell
cd D:\gostudy\lily_blog\lily_front
npm run dev
```

默认情况下，前端会启动在：

```text
http://127.0.0.1:3000
```

前端默认请求的后端地址来自：

```text
lily_front/.env.example
```

当前默认值为：

```text
VITE_API_BASE_URL=http://127.0.0.1:8080
```

如果你的后端端口有变化，请同步修改前端环境变量。

## 常用命令

### 后端测试

在项目根目录执行：

```powershell
cd D:\gostudy\lily_blog
go test ./lily_back/...
```

### 前端类型检查

在前端目录执行：

```powershell
cd D:\gostudy\lily_blog\lily_front
npm run lint
```

### 前端构建

在前端目录执行：

```powershell
cd D:\gostudy\lily_blog\lily_front
npm run build
```

## 启动顺序建议

推荐按下面顺序启动：

1. 启动 MySQL
2. 执行 `init.sql`
3. 按需执行 `bootstrap_once.sql`
4. 启动后端 `go run main.go`
5. 启动前端 `npm run dev`

## 敏感信息说明

为了避免把本地敏感信息提交到远端仓库，项目已经通过 `.gitignore` 忽略了以下内容：

- `lily_back/config/app.yaml`
- 各类 `.env` 本地环境文件
- `node_modules`
- `dist`
- IDE 配置目录等

因此请不要把真实数据库账号、密码、私钥或本地调试配置写进可提交文件中。

## 说明

如果你准备把这个项目发布到 GitHub，建议优先提交以下文件：

- `README.md`
- `.gitignore`
- `lily_back/.env.example`
- `lily_back/config/app.example.yaml`
- `lily_front/.env.example`

这样别人拉取仓库后，可以按说明自行配置并启动项目。
