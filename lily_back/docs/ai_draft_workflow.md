# AI 草稿生成与人工审核发布

## 目标

为后台预留一个 `AI 生成草稿` 入口：

- 由管理员在后台输入主题、分类、标签和写作提示
- 后端调用兼容 OpenAI 风格的模型接口生成文章草稿
- 生成结果直接写入 `articles` 表
- 文章状态固定为 `draft`
- 仍然由管理员人工审核、编辑后再发布

## 当前预留内容

- 配置入口：
  - `lily_back/config/app.example.yaml`
  - `lily_back/.env.example`
- 后台接口：
  - `POST /api/admin/articles/ai-draft`
- 站点级 prompt 配置键：
  - `ai_draft_system_prompt`
  - `ai_draft_style`
  - `ai_draft_cta`

## 配置方式

可以通过 YAML 或环境变量配置：

- `enabled`
- `baseUrl`
- `apiKey`
- `model`
- `wireApi`
- `timeoutSeconds`
- `systemPrompt`

当前示例默认值已经预设为：

- `model = deepseek-v4-pro`
- `baseUrl = https://api.deepseek.com`
- `wireApi = chat.completions`

如果没有配置 `apiKey`、`model` 或 `baseUrl`，接口会返回未配置状态，不会误调用外部模型。

## 接口请求示例

```json
{
  "topic": "Go 项目中如何接入 AI 草稿生成",
  "categoryId": 1,
  "tagIds": [1, 2],
  "keywords": ["Go", "AI", "博客系统"],
  "tone": "偏实战、偏总结",
  "audience": "有一定后端基础的开发者",
  "outline": [
    "为什么要做 AI 草稿",
    "后端接入思路",
    "人工审核为什么必要"
  ],
  "summaryHint": "强调这是一个半自动工作流",
  "coverImage": "",
  "allowComment": true
}
```

## 返回效果

接口成功后会：

- 调用模型生成 `title`、`slug`、`summary`、`content`
- 组装成后台文章对象
- 用 `draft` 状态写入 `articles`
- 返回新建文章数据，方便后台跳转到编辑页继续人工润色

## 后续建议

- 前端后台增加一个 “AI 草稿生成” 弹窗或独立页面
- 成功后自动跳到文章编辑页
- 后续可以再补：
  - 生成失败重试
  - prompt 模板管理
  - 生成历史记录
  - AI 草稿标识字段
