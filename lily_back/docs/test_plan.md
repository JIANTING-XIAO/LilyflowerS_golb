# Lily Blog 测试文档

## 1. 文档目标

本文档用于指导 `lily_blog` 项目的测试工作，覆盖：

- 前端 `lily_front`
- 后端 `lily_back`
- 前后端联调接口
- MySQL 数据层
- 黑盒测试
- 白盒测试

本文档适合当前项目阶段：博客首页、文章列表、文章详情、归档页、关于页已完成基础实现，评论和后台管理尚未完整上线。

---

## 2. 项目概况

项目结构：

- 前端：React + TypeScript + Vite
- 后端：Go + Gin + GORM + MySQL
- 数据库：MySQL

当前主要功能：

- 首页静态信息展示
- 文章列表分页展示
- 文章详情展示
- 文章归档展示
- 文章日历展示
- 关于页展示
- 本地静态图片资源展示

---

## 3. 测试目标

测试的核心目标如下：

- 验证前后端核心页面是否能正常工作
- 验证接口返回结构是否符合前端预期
- 验证异常输入下系统是否稳定
- 验证数据库初始化数据是否可支撑页面渲染
- 验证代码关键逻辑是否正确
- 为后续评论、后台管理等模块提供回归测试基础

---

## 4. 测试范围

### 4.1 本次纳入测试范围

- 首页
- 文章列表接口
- 文章详情接口
- 归档接口
- 日历接口
- 静态资源访问
- 关于页静态内容
- 前端页面渲染与交互
- 后端配置加载
- MySQL 连接与查询逻辑

### 4.2 暂不纳入本次测试范围

- 评论提交与审核完整流程
- 后台登录认证
- 后台文章管理
- 权限控制
- 高并发压测
- 安全专项测试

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

### 5.3 配置文件

- 后端配置文件：[app.yaml](D:/gostudy/lily_blog/lily_back/config/app.yaml)
- 初始化 SQL：[init.sql](D:/gostudy/lily_blog/lily_back/migrations/init.sql)
- 一次性数据 SQL：[bootstrap_once.sql](D:/gostudy/lily_blog/lily_back/migrations/bootstrap_once.sql)

---

## 6. 测试分类

本项目建议从两个维度开展测试：

- 黑盒测试：从用户和接口调用角度验证行为是否正确
- 白盒测试：从代码结构和内部逻辑角度验证实现是否正确

---

## 7. 黑盒测试

## 7.1 黑盒测试目标

不关心内部代码实现，只关注：

- 输入是否合法
- 输出是否正确
- 页面是否正常
- 接口是否稳定
- 错误处理是否合理

---

## 7.2 黑盒测试对象

### 前端页面

- 首页
- 归档页
- 关于页
- 文章详情页

### 后端接口

- `GET /health`
- `GET /api/articles`
- `GET /api/articles/:id`
- `GET /api/articles/archive`
- `GET /api/articles/calendar`
- `GET /img/backg.jpg`
- `GET /img/avator.png`

---

## 7.3 黑盒测试方法

### 1. 页面访问测试

验证内容：

- 页面能否正常打开
- 页面资源是否完整加载
- 图片是否正常显示
- 按钮是否可点击
- 页面切换是否正常

建议测试点：

- 打开首页是否能看到背景图和头像
- 首页文章卡片是否正常展示
- 点击文章卡片是否进入详情页
- 点击“归档”是否进入归档页面
- 点击“关于”是否进入关于页
- 分页按钮是否始终可见
- 右下角回到顶部按钮是否始终可见

### 2. 接口功能测试

验证内容：

- 请求成功时返回是否正确
- 参数错误时返回是否合理
- 不存在资源时返回是否正确

建议测试点：

- `GET /api/articles?page=1&pageSize=3`
  - 预期返回分页结构
- `GET /api/articles/:id`
  - 合法 ID 返回文章详情
  - 非法 ID 返回 `400`
  - 不存在 ID 返回 `404`
- `GET /api/articles/archive`
  - 返回归档数组
- `GET /api/articles/calendar?year=2026&month=5`
  - 返回该月文章日历数据
- `GET /health`
  - 返回服务健康状态

### 3. 静态资源测试

验证内容：

- 本地图片是否通过后端静态资源接口正常访问

建议测试点：

- `http://127.0.0.1:8080/img/backg.jpg`
- `http://127.0.0.1:8080/img/avator.png`

### 4. 异常输入测试

建议测试点：

- `page=0`
- `page=-1`
- `pageSize=0`
- `pageSize=999`
- `id=abc`
- `year` 缺失
- `month=13`

预期：

- 系统不崩溃
- 返回合理错误信息
- 页面仍可继续使用

---

## 7.4 黑盒测试用例示例

### 用例 BH-01：首页加载

- 测试目标：验证首页是否能正常渲染
- 前置条件：后端服务启动，数据库已初始化
- 操作步骤：
  1. 启动后端
  2. 启动前端
  3. 打开首页
- 预期结果：
  - 首页可正常打开
  - 背景图正常显示
  - 头像正常显示
  - 文章列表正常加载
  - 右侧日历正常展示

### 用例 BH-02：文章详情访问

- 测试目标：验证文章详情接口与页面
- 操作步骤：
  1. 在首页点击任意文章
- 预期结果：
  - 进入文章详情页
  - 标题、分类、标签、正文正常显示
  - 浏览数、点赞数信息显示正常

### 用例 BH-03：非法文章 ID

- 测试目标：验证非法请求处理
- 请求：`GET /api/articles/abc`
- 预期结果：
  - 返回 `400`
  - 不导致服务崩溃

### 用例 BH-04：不存在文章 ID

- 请求：`GET /api/articles/999999`
- 预期结果：
  - 返回 `404`
  - 错误信息清晰

### 用例 BH-05：静态资源访问

- 请求：`GET /img/backg.jpg`
- 预期结果：
  - 返回图片内容
  - 浏览器能直接打开

---

## 8. 白盒测试

## 8.1 白盒测试目标

白盒测试关注代码内部逻辑，包括：

- 条件分支
- 边界处理
- 错误返回
- 数据转换
- 配置加载

---

## 8.2 白盒测试重点模块

### 后端重点模块

- [config.go](D:/gostudy/lily_blog/lily_back/internal/config/config.go)
- [article_service.go](D:/gostudy/lily_blog/lily_back/internal/service/article_service.go)
- [site_service.go](D:/gostudy/lily_blog/lily_back/internal/service/site_service.go)
- [article_handler.go](D:/gostudy/lily_blog/lily_back/internal/handler/article_handler.go)
- [router.go](D:/gostudy/lily_blog/lily_back/internal/router/router.go)

### 前端重点模块

- [App.tsx](D:/gostudy/lily_blog/lily_front/src/App.tsx)

---

## 8.3 白盒测试方法

### 1. 配置加载逻辑测试

测试点：

- 从 `config/app.yaml` 读取配置是否成功
- 在 `lily_back` 目录运行时是否能找到配置
- 环境变量 `LILY_CONFIG_PATH` 是否能覆盖默认路径
- 配置文件缺失时是否报错明确

### 2. Service 层测试

测试点：

- 文章列表 DTO 转换是否正确
- 文章详情 DTO 转换是否正确
- 空数据时返回是否合理
- 分页逻辑是否正确
- 日历数据映射是否正确
- 归档数据是否按时间格式输出

### 3. Handler 层测试

测试点：

- 参数绑定是否正确
- 非法参数是否返回 `400`
- 不存在数据是否返回 `404`
- 正常数据是否返回统一 JSON 结构

### 4. 路由测试

测试点：

- 是否注册了健康检查路由
- 是否注册了文章相关路由
- 是否注册了静态资源目录

### 5. 前端数据流测试

测试点：

- 页面初始加载时是否请求文章列表
- 切换页码时是否重新请求分页数据
- 切换月份时是否请求日历数据
- 点击文章时是否请求详情接口

---

## 8.4 白盒测试建议用例

### 用例 WH-01：配置路径解析

- 模块：`config.Load`
- 测试目标：验证不同启动目录下配置路径都能正确找到
- 预期结果：
  - 根目录启动成功
  - `lily_back` 目录启动成功

### 用例 WH-02：文章详情参数校验

- 模块：`ArticleHandler.Detail`
- 输入：`id=abc`
- 预期结果：
  - 返回 `400`
  - 不调用 service 正常业务逻辑

### 用例 WH-03：文章不存在处理

- 模块：`ArticleService.Detail`
- 场景：repository 返回 `gorm.ErrRecordNotFound`
- 预期结果：
  - 转换为业务层 `ErrNotFound`

### 用例 WH-04：日历月份边界

- 模块：`ArticleHandler.Calendar`
- 输入：`month=0` / `month=13`
- 预期结果：
  - 返回 `400`

---

## 9. 自动化测试建议

### 9.1 当前可直接执行的检查

后端：

```powershell
cd D:\gostudy\lily_blog
go test ./lily_back/...
```

说明：

- 当前项目还没有 `*_test.go`
- 但 `go test` 依然会做编译级检查

前端：

```powershell
cd D:\gostudy\lily_blog\lily_front
npm run lint
npm run build
```

说明：

- `npm run lint` 当前实际执行 `tsc --noEmit`
- `npm run build` 用于验证前端最终可打包

---

## 9.2 建议新增的自动化测试

### 后端

建议优先补：

- `internal/service/article_service_test.go`
- `internal/handler/article_handler_test.go`
- `internal/config/config_test.go`

### 前端

建议后续引入：

- Vitest
- React Testing Library

适合补充的前端测试：

- 首页静态文案渲染
- 文章列表接口成功后的渲染
- 文章详情点击后的渲染
- 分页按钮点击行为

---

## 10. 手工测试执行步骤

### 10.1 初始化数据库

1. 执行 [init.sql](D:/gostudy/lily_blog/lily_back/migrations/init.sql)
2. 执行 [bootstrap_once.sql](D:/gostudy/lily_blog/lily_back/migrations/bootstrap_once.sql)

### 10.2 启动后端

```powershell
cd D:\gostudy\lily_blog\lily_back
go run main.go
```

### 10.3 启动前端

```powershell
cd D:\gostudy\lily_blog\lily_front
npm run dev
```

### 10.4 检查项

- 首页是否正常显示
- 背景图是否正常显示
- 头像是否正常显示
- 文章列表是否正确渲染
- 归档页是否正常
- 关于页是否正常
- 点击文章是否能正常打开详情
- 静态资源地址是否能直接访问

---

## 11. 回归测试建议

当以下内容修改后，需要执行回归测试：

- 修改 `App.tsx`
- 修改后端接口字段
- 修改数据库结构
- 修改路由
- 修改静态资源路径
- 修改分页逻辑
- 修改配置加载逻辑

回归至少应覆盖：

- 首页
- 文章列表
- 文章详情
- 归档页
- 图片访问
- 后端启动

---

## 12. 测试通过标准

可以认为当前版本测试通过，当满足以下条件：

- 前端能正常构建
- 后端能正常编译与启动
- 主要接口返回正确
- 首页、归档页、关于页、详情页可正常访问
- 图片资源可正常加载
- 非法参数不会导致服务崩溃

---

## 13. 当前测试结论建议

基于当前项目状态，建议测试执行顺序如下：

1. 先做后端启动与接口黑盒测试
2. 再做前端页面联调黑盒测试
3. 然后补后端 service / handler 白盒单元测试
4. 最后补前端组件级自动化测试

对于当前阶段，最值得优先补的白盒测试是：

- 配置加载测试
- 文章详情处理测试
- 分页与归档数据转换测试
- 接口参数校验测试

对于当前阶段，最值得优先做的黑盒测试是：

- 首页联调
- 文章详情联调
- 静态资源访问
- 异常参数访问

---

## 14. 后续扩展

当评论和后台管理上线后，建议把测试文档继续扩展为：

- 评论模块测试
- 登录认证测试
- 权限测试
- SQL 注入与 XSS 基础安全测试
- 压力测试
- 接口性能测试
