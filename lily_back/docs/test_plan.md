# Lily Blog 测试文档

## 1. 文档目标

本文档用于指导 `lily_blog` 项目的测试工作，覆盖：

- 前端 `lily_front`
- 后端 `lily_back`
- 前后端联调接口
- MySQL 数据层
- 黑盒测试
- 白盒测试

当前项目已经具备博客前台展示和后台基础管理能力，因此测试目标不仅是“页面能打开”，还包括：

- 接口结构是否稳定
- 数据是否可正确渲染
- 关键业务逻辑是否正常
- 配置与静态资源是否可靠

---

## 2. 项目概况

项目结构如下：

- 前端：React + TypeScript + Vite
- 后端：Go + Gin + GORM + MySQL
- 数据库：MySQL

当前主要功能包括：

- 首页与文章列表展示
- 文章详情页
- 文章归档页
- 关于页
- 分类与标签接口
- 站点统计接口
- 评论查询与评论提交
- 后台登录与内容管理接口

---

## 3. 测试目标

本轮测试的核心目标如下：

- 验证前后端核心页面是否能正常工作
- 验证接口返回结构是否符合前端预期
- 验证异常输入下系统是否稳定
- 验证数据库初始化数据是否能够支持页面展示
- 验证关键代码路径是否可持续维护

---

## 4. 测试范围

### 4.1 本次纳入测试范围

- 首页
- 文章列表接口
- 文章详情接口
- 归档接口
- 日历接口
- 分类与标签接口
- 评论列表与评论提交接口
- 站点信息与关于页接口
- 后台文章、分类、标签、评论管理接口
- 静态资源访问
- 后端配置加载
- MySQL 连接与查询逻辑

### 4.2 暂不纳入本次测试范围

- 第三方登录
- 邮件通知
- 高并发压测
- 完整安全专项测试

---

## 5. 测试环境

### 5.1 软件环境

- Windows PowerShell
- Go 1.21.x
- Node.js / npm
- MySQL 8.x

### 5.2 项目路径

- 根目录：`D:\gostudy\lily_blog`
- 后端目录：`D:\gostudy\lily_blog\lily_back`
- 前端目录：`D:\gostudy\lily_blog\lily_front`

### 5.3 关键配置文件

- 后端配置：[app.yaml](D:/gostudy/lily_blog/lily_back/config/app.yaml)
- 数据库初始化脚本：[init.sql](D:/gostudy/lily_blog/lily_back/migrations/init.sql)
- 演示数据脚本：[bootstrap_once.sql](D:/gostudy/lily_blog/lily_back/migrations/bootstrap_once.sql)

---

## 6. 测试类型

### 6.1 黑盒测试

重点关注：

- 页面是否可访问
- 接口是否返回正确数据
- 异常参数是否有合理响应
- 静态资源是否可加载

### 6.2 白盒测试

重点关注：

- 配置加载逻辑
- Service 层业务逻辑
- Handler 层参数校验与错误处理
- Repository 层数据查询结果

---

## 7. 关键测试点

### 7.1 前端页面

- 首页是否正常展示
- 文章列表是否正确分页
- 文章详情是否正确渲染 Markdown 内容
- 归档页是否正确按时间聚合
- 关于页是否正确显示站点配置内容
- 分类、标签入口是否与接口数据一致

### 7.2 后端接口

- `GET /health`
- `GET /api/site`
- `GET /api/about`
- `GET /api/stats`
- `GET /api/categories`
- `GET /api/tags`
- `GET /api/articles`
- `GET /api/articles/archive`
- `GET /api/articles/calendar`
- `GET /api/articles/:id`
- `GET /api/articles/:id/comments`
- `POST /api/articles/:id/comments`
- `POST /api/admin/login`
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

### 7.3 数据层

- 初始化脚本能否成功执行
- 外键关系是否正确
- 索引是否覆盖主要查询条件
- 演示数据是否能支撑页面展示

---

## 8. 推荐自动化检查

### 8.1 当前可执行检查

后端：

- `go test ./...`
- `go build ./...`

前端：

- `npm run lint`
- `npm run build`

说明：

- `npm run lint` 当前实际执行的是 `tsc --noEmit`
- `npm run build` 用于验证前端最终可打包

### 8.2 建议补充的自动化测试

后端优先补齐：

- `internal/service/article_service_test.go`
- `internal/handler/article_handler_test.go`
- `internal/config/config_test.go`

前端后续可引入：

- Vitest
- React Testing Library

推荐补的前端测试点：

- 首页静态文案渲染
- 文章列表接口成功后的渲染
- 文章详情点击后的渲染
- 分页按钮点击行为

---

## 9. 手工测试步骤

### 9.1 初始化数据库

1. 执行 [init.sql](D:/gostudy/lily_blog/lily_back/migrations/init.sql)
2. 执行 [bootstrap_once.sql](D:/gostudy/lily_blog/lily_back/migrations/bootstrap_once.sql)

### 9.2 启动后端

```powershell
cd D:\gostudy\lily_blog\lily_back
go run main.go
```

### 9.3 启动前端

```powershell
cd D:\gostudy\lily_blog\lily_front
npm run dev
```

### 9.4 检查项

- 首页是否正常显示
- 背景图是否正常显示
- 头像是否正常显示
- 文章列表是否正确渲染
- 归档页是否正常
- 关于页是否正常
- 点击文章是否能正常打开详情
- 静态资源地址是否可直接访问

---

## 10. 异常场景测试

建议至少覆盖以下异常输入：

- 文章详情传入不存在的 `id`
- 分页参数传入负数或非法字符串
- 评论提交为空内容
- 评论提交到不存在的文章
- 未登录访问后台接口
- 登录信息错误
- 分类或标签创建重复数据

预期结果：

- 返回合理状态码
- 返回明确错误信息
- 服务不崩溃

---

## 11. 回归测试建议

当以下内容发生变更后，应执行回归测试：

- 修改 [App.tsx](D:/gostudy/lily_blog/lily_front/src/App.tsx)
- 修改后端接口字段
- 修改数据库结构
- 修改路由
- 修改静态资源路径
- 修改分页逻辑
- 修改配置加载逻辑

回归至少覆盖：

- 首页
- 文章列表
- 文章详情
- 归档页
- 评论功能
- 图片访问
- 后端启动

---

## 12. 测试通过标准

可以认为当前版本测试通过，当满足以下条件：

- 前端能够成功构建
- 后端能够成功编译并启动
- 主要接口返回正确
- 首页、归档页、关于页、详情页可正常访问
- 图片与静态资源可正常加载
- 非法参数不会导致服务崩溃

---

## 13. 当前阶段建议

建议本项目当前测试执行顺序如下：

1. 先做后端启动与接口黑盒测试
2. 再做前端页面联调黑盒测试
3. 然后补后端 `service / handler` 白盒单元测试
4. 最后补前端组件级自动化测试

当前阶段最值得优先补的白盒测试：

- 配置加载测试
- 文章详情处理测试
- 分页与归档数据转换测试
- 接口参数校验测试

当前阶段最值得优先做的黑盒测试：

- 首页联调
- 文章详情联调
- 静态资源访问
- 异常参数访问

---

## 14. 后续扩展

当评论系统和后台管理继续扩展后，建议继续补充：

- 评论审核测试
- 登录认证测试
- 权限控制测试
- SQL 注入与 XSS 基础安全测试
- 压力测试
- 接口性能测试
