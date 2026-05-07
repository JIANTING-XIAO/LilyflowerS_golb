-- Lily Blog 一次性初始化数据脚本
-- 用途：
-- 1. 已经先执行过 init.sql 建表
-- 2. 这个脚本只建议在全新数据库中运行一次
-- 3. 如果重复执行，可能因为唯一索引或固定主键导致报错

USE lily_blog;

START TRANSACTION;

-- 作者 / 管理员
INSERT INTO users (
  id,
  username,
  password_hash,
  nickname,
  avatar,
  bio,
  email,
  role,
  status,
  created_at,
  updated_at
) VALUES
  (
    1,
    'admin',
    '$2a$10$demo_hash_replace_before_prod',
    'LANSGANBS',
    'https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=400&q=80',
    '热爱算法、后端和工程实践，记录学习、项目与思考。',
    'admin@lilyblog.local',
    'admin',
    1,
    NOW(),
    NOW()
  );

-- 分类
INSERT INTO categories (
  id,
  name,
  slug,
  description,
  sort,
  created_at,
  updated_at
) VALUES
  (1, '算法竞赛', 'algorithm-contest', '算法竞赛、训练与题解记录', 1, NOW(), NOW()),
  (2, '项目开发', 'project-development', '项目实战、工程化与框架实践', 2, NOW(), NOW()),
  (3, '技术探索', 'technical-deep-dive', '技术原理、性能分析和设计思考', 3, NOW(), NOW()),
  (4, '网络技术', 'network-technology', '网络基础与实际问题排查', 4, NOW(), NOW());

-- 标签
INSERT INTO tags (
  id,
  name,
  slug,
  created_at,
  updated_at
) VALUES
  (1, 'C++', 'cpp', NOW(), NOW()),
  (2, 'Golang', 'golang', NOW(), NOW()),
  (3, 'CloudWeGo', 'cloudwego', NOW(), NOW()),
  (4, 'Kitex', 'kitex', NOW(), NOW()),
  (5, 'gRPC', 'grpc', NOW(), NOW()),
  (6, '算法竞赛', 'algorithm', NOW(), NOW()),
  (7, '环境配置', 'environment-setup', NOW(), NOW()),
  (8, 'JSON', 'json', NOW(), NOW()),
  (9, '压缩', 'compression', NOW(), NOW()),
  (10, '代理', 'proxy', NOW(), NOW()),
  (11, '隧道', 'tunnel', NOW(), NOW()),
  (12, 'DNS', 'dns', NOW(), NOW());

-- 文章
INSERT INTO articles (
  id,
  title,
  slug,
  summary,
  content,
  cover_image,
  author_id,
  category_id,
  status,
  is_sticky,
  allow_comment,
  word_count,
  view_count,
  like_count,
  published_at,
  created_at,
  updated_at
) VALUES
  (
    1,
    'Sublime Text 4 算法竞赛配置指南',
    'sublime-text-4-acm-setup',
    '从编辑器安装、插件配置到 C++ 编译运行，这篇文章整理了一套适合算法竞赛的 Sublime Text 4 开发环境方案。',
    '## 为什么写这篇文章

很多同学刚开始打算法竞赛时，最先卡住的不是题目，而是环境。编辑器卡顿、编译命令繁琐、快捷键不顺手，都会明显影响做题体验。

## 这篇文章会讲什么

1. Sublime Text 4 的基础安装
2. 常用插件与 Package Control
3. C++ 编译运行配置
4. 常用快捷键与竞赛模板

## 一套够用的目标

对于竞赛场景，我们并不需要一个过于复杂的 IDE，而是要一个启动快、输入顺手、编译反馈及时的工具链。Sublime Text 4 在这方面依然很有竞争力。

## 总结

如果你正在找一套轻量、稳定、适合刷题的本地环境，这套配置足够作为起点。后续你也可以继续扩展 snippets、模板和比赛专用脚本。',
    '',
    1,
    1,
    'published',
    1,
    1,
    1491,
    238,
    46,
    '2025-10-12 10:00:00',
    NOW(),
    NOW()
  ),
  (
    2,
    '莫队算法入门到实战',
    'mo-algorithm-intro',
    '从区间离线思想出发，系统梳理莫队算法的适用条件、复杂度分析与模板实现。',
    '## 基本思想

莫队算法是一种典型的离线算法，适合处理静态区间查询。它通过对查询重新排序，减少左右指针移动代价。

## 适用场景

- 区间出现次数统计
- 不支持前缀可减的复杂信息维护
- 查询很多、修改很少或没有修改

## 实战建议

写莫队时最重要的是把 add 和 remove 两个操作维护干净，然后再考虑排序块长和常数优化。

## 小结

莫队并不是万能算法，但它在很多“看起来没有办法在线做”的题里会非常好用。',
    '',
    1,
    1,
    'published',
    1,
    1,
    5810,
    421,
    88,
    '2024-12-30 15:20:00',
    NOW(),
    NOW()
  ),
  (
    3,
    'CloudWeGo-Kitex 架构拆解',
    'cloudwego-kitex-deep-dive',
    '从 Netpoll、IDL 代码生成到服务治理，梳理 Kitex 在高性能 RPC 场景中的核心设计。',
    '## 为什么关注 Kitex

在 Go 的 RPC 框架里，Kitex 是一个非常值得学习的工程案例。它不只是“能用”，而是把性能、可扩展性和工程体验放在一起做了平衡。

## 重点模块

1. 基于 IDL 的代码生成
2. 高性能网络通信模型
3. 中间件链路与可观测性
4. 服务发现、熔断、超时和重试

## 适合怎么读

建议先从生成代码和 client/server 启动流程开始，再回头看 transport 层和治理模块。这样更容易建立整体视角。

## 总结

如果你正在学习 Go 服务端框架设计，Kitex 是一个非常好的真实工程样本。',
    'https://images.unsplash.com/photo-1515879218367-8466d910aaa4?auto=format&fit=crop&w=1200&q=80',
    1,
    2,
    'published',
    0,
    1,
    1542,
    167,
    39,
    '2026-02-05 20:00:00',
    NOW(),
    NOW()
  ),
  (
    4,
    '列式 JSON 压缩实践',
    'columnar-json-compression',
    '讨论如何通过列式存储与字段字典优化 JSON 传输体积，并兼顾可维护性。',
    '## 背景

JSON 好用，但在高频传输场景下会显得冗余，尤其是字段名反复出现、同构数据很多时。

## 可以怎么优化

1. 字段字典化
2. 列式存储相同字段
3. 对热点字段做更紧凑的编码

## 适用边界

这种方案更适合内部协议或前后端约定明确的场景，不一定适合开放接口。

## 小结

压缩不是越极致越好，关键是找到带宽、CPU 和维护成本之间的平衡。',
    '',
    1,
    3,
    'published',
    0,
    1,
    2341,
    93,
    17,
    '2026-03-30 09:30:00',
    NOW(),
    NOW()
  ),
  (
    5,
    '如何用 PingTunnel 绕过网络限制的思路分析',
    'pingtunnel-network-analysis',
    '从协议与隧道角度分析 ICMP 通道工具的基本原理与适用边界。',
    '## 说明

这篇文章主要用于演示分类、归档与标签列表，不提供任何可执行绕过步骤，只做协议层原理讨论。

## 讨论重点

1. ICMP 通道为什么存在可行性
2. 为什么这种方式通常不稳定
3. 运维与安全角度如何识别异常流量

## 小结

从工程角度看，理解原理比堆砌工具名更有价值。',
    '',
    1,
    4,
    'published',
    0,
    0,
    1250,
    57,
    8,
    '2026-01-20 19:10:00',
    NOW(),
    NOW()
  );

-- 文章标签关系
INSERT INTO article_tags (article_id, tag_id) VALUES
  (1, 1),
  (1, 6),
  (1, 7),
  (2, 1),
  (2, 6),
  (3, 2),
  (3, 3),
  (3, 4),
  (3, 5),
  (4, 8),
  (4, 9),
  (5, 10),
  (5, 11),
  (5, 12);

-- 评论样例
INSERT INTO comments (
  id,
  article_id,
  parent_id,
  nickname,
  email,
  website,
  content,
  ip,
  status,
  created_at,
  updated_at
) VALUES
  (
    1,
    1,
    0,
    'Alice',
    'alice@example.com',
    '',
    '这篇环境配置总结得很清楚，适合刚入门时直接照着搭。',
    '127.0.0.1',
    'approved',
    NOW(),
    NOW()
  ),
  (
    2,
    3,
    0,
    'Bob',
    'bob@example.com',
    '',
    'Kitex 这篇很适合拿来做源码阅读前的导读。',
    '127.0.0.1',
    'approved',
    NOW(),
    NOW()
  ),
  (
    3,
    3,
    2,
    'LANSGANBS',
    'admin@lilyblog.local',
    '',
    '后面我会继续补一篇关于服务治理和链路追踪的拆解。',
    '127.0.0.1',
    'approved',
    NOW(),
    NOW()
  );

-- 站点配置
INSERT INTO site_configs (
  id,
  config_key,
  config_value,
  description,
  created_at,
  updated_at
) VALUES
  (1, 'site_name', 'LANSGANBS', '站点名称', NOW(), NOW()),
  (2, 'profile_name', 'LANSGANBS', '首页侧边栏名称', NOW(), NOW()),
  (3, 'profile_subtitle', 'Full-Stack Developer / Algorithm Enthusiast', '首页侧边栏副标题', NOW(), NOW()),
  (4, 'profile_bio', '热爱算法、后端和工程实践，记录学习、项目与思考。', '首页侧边栏简介', NOW(), NOW()),
  (5, 'profile_avatar', 'https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=400&q=80', '首页头像', NOW(), NOW()),
  (6, 'profile_article_count_text', '持续更新', '首页资料卡统计文案', NOW(), NOW()),
  (7, 'profile_tag_count_text', '多主题', '首页资料卡标签文案', NOW(), NOW()),
  (8, 'site_notice', '欢迎来到我的博客，这里分享编程、算法与项目实践。', '首页公告内容', NOW(), NOW()),
  (9, 'notice_title', '公告', '首页公告标题', NOW(), NOW()),
  (10, 'notice_button_text', '关于本站', '首页公告按钮文案', NOW(), NOW()),
  (11, 'hero_title', 'LANSGANBS', '首页头图标题', NOW(), NOW()),
  (12, 'hero_subtitle', 'A resilient spirit turns every challenge into growth.', '首页头图副标题', NOW(), NOW()),
  (13, 'hero_background_image', 'https://images.unsplash.com/photo-1498050108023-c5249f4df085?auto=format&fit=crop&w=1600&q=80', '首页头图背景', NOW(), NOW()),
  (14, 'about_name', 'LANSGANBS', '关于页名称', NOW(), NOW()),
  (15, 'about_title', 'Full-Stack Developer / Algorithm Enthusiast', '关于页头衔', NOW(), NOW()),
  (16, 'about_content', '热爱算法、性能优化与优雅的代码设计，专注 Go、C++ 与现代前端技术，也会记录分布式系统和工程化相关实践。', '关于页简介', NOW(), NOW()),
  (17, 'about_avatar', 'https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=400&q=80', '关于页头像', NOW(), NOW()),
  (18, 'github_url', 'https://github.com/example', 'GitHub 链接', NOW(), NOW()),
  (19, 'bilibili_url', 'https://space.bilibili.com/12345678', 'Bilibili 链接', NOW(), NOW()),
  (20, 'wechat_url', 'https://example.com/wechat', '微信链接', NOW(), NOW()),
  (21, 'qq_url', 'https://example.com/qq', 'QQ 链接', NOW(), NOW()),
  (22, 'skill_go', '95', 'Go 技能值', NOW(), NOW()),
  (23, 'skill_frontend', '90', '前端技能值', NOW(), NOW()),
  (24, 'skill_cpp', '85', 'C++ 技能值', NOW(), NOW()),
  (25, 'skill_distributed', '80', '分布式技能值', NOW(), NOW()),
  (26, 'timeline_1_title', 'Senior Backend Engineer', '时间线 1 标题', NOW(), NOW()),
  (27, 'timeline_1_subtitle', 'Tech Innovations Co.', '时间线 1 副标题', NOW(), NOW()),
  (28, 'timeline_1_date', '2023 - Present', '时间线 1 时间', NOW(), NOW()),
  (29, 'timeline_1_description', '负责高性能 RPC、服务治理和分布式系统相关研发。', '时间线 1 描述', NOW(), NOW()),
  (30, 'timeline_2_title', 'Algorithm Instructor', '时间线 2 标题', NOW(), NOW()),
  (31, 'timeline_2_subtitle', 'Competitive CP Training', '时间线 2 副标题', NOW(), NOW()),
  (32, 'timeline_2_date', '2021 - 2023', '时间线 2 时间', NOW(), NOW()),
  (33, 'timeline_2_description', '主讲算法竞赛中的进阶专题与训练方法，长期参与训练营课程设计。', '时间线 2 描述', NOW(), NOW()),
  (34, 'project_1_name', 'FastCache-Go', '项目 1 名称', NOW(), NOW()),
  (35, 'project_1_description', 'A zero-GC lockless cache implementation in Go.', '项目 1 描述', NOW(), NOW()),
  (36, 'project_1_stars', '520', '项目 1 star 数', NOW(), NOW()),
  (37, 'project_2_name', 'Algo-Visual', '项目 2 名称', NOW(), NOW()),
  (38, 'project_2_description', 'Visualizing complex data structures and algorithms.', '项目 2 描述', NOW(), NOW()),
  (39, 'project_2_stars', '340', '项目 2 star 数', NOW(), NOW());

COMMIT;
