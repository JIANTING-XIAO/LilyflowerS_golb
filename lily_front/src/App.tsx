import {
  Archive,
  Calendar as CalendarIcon,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  FileText,
  FolderOpen,
  Github,
  Home,
  Image as ImageIcon,
  Info,
  Link as LinkIcon,
  LogIn,
  Menu,
  MessageCircle,
  MessageSquare,
  Palette,
  Pin,
  Search,
  Send,
  Sun,
  Tag,
  Tv,
  User,
} from 'lucide-react';
import { AnimatePresence, motion } from 'motion/react';
import { useEffect, useState } from 'react';
import Markdown from 'react-markdown';

type View = 'home' | 'detail' | 'archive' | 'about' | 'category' | 'tag' | 'search' | 'admin';

type ApiEnvelope<T> = {
  code: number;
  message: string;
  data: T;
};

type SocialLink = {
  name: string;
  url: string;
  icon?: string;
};

type SiteProfile = {
  name: string;
  subtitle: string;
  bio: string;
  socials: SocialLink[];
  notice: {
    title: string;
    content: string;
    button?: string;
  };
};

type SiteStats = {
  articleCount: string;
  categoryCount: string;
  tagCount: string;
  commentCount: string;
};

type AboutData = {
  name: string;
  title: string;
  bio: string;
  socials: SocialLink[];
  skills: { label: string; progress: number }[];
  timeline: {
    title: string;
    subtitle: string;
    date: string;
    description: string;
  }[];
  projects: {
    name: string;
    description: string;
    stars: number;
  }[];
};

type CategoryItem = {
  id: number;
  name: string;
  slug: string;
  description?: string;
  articleCount?: number;
};

type TagItem = {
  id: number;
  name: string;
  slug: string;
  articleCount?: number;
};

type ArticleAuthor = {
  name: string;
  avatar?: string;
  bio?: string;
};

type ArticleListItem = {
  id: number;
  title: string;
  slug: string;
  summary: string;
  coverImage?: string;
  category: string;
  tags: string[];
  wordCount: number;
  publishedAt: string;
  isSticky: boolean;
  author?: ArticleAuthor;
};

type ArticleDetail = {
  id: number;
  title: string;
  slug: string;
  summary: string;
  content: string;
  coverImage?: string;
  category: string;
  tags: string[];
  wordCount: number;
  publishedAt: string;
  isSticky: boolean;
  allowComment: boolean;
  viewCount: number;
  likeCount: number;
  author?: ArticleAuthor;
};

type ArticleArchiveItem = {
  id: number;
  title: string;
  slug: string;
  publishedAt: string;
  tags: string[];
};

type ArticleCalendarItem = {
  id: number;
  title: string;
  publishedAt: string;
  day: number;
};

type ArticleListResponse = {
  list: ArticleListItem[];
  page: number;
  pageSize: number;
  total: number;
  totalPages: number;
};

type CommentItem = {
  id: number;
  articleId: number;
  parentId: number;
  nickname: string;
  website?: string;
  content: string;
  status: string;
  createdAt: string;
};

type LoginResponse = {
  token: string;
  user: {
    id: number;
    username: string;
    nickname: string;
    role: string;
  };
};

type AdminArticleTag = {
  id: number;
  name: string;
  slug: string;
};

type AdminArticleItem = {
  id: number;
  title: string;
  slug: string;
  summary: string;
  content: string;
  coverImage?: string;
  categoryId: number;
  category: string;
  tags: AdminArticleTag[];
  status: string;
  isSticky: boolean;
  allowComment: boolean;
  wordCount: number;
  publishedAt: string;
};

type AdminArticleListResponse = {
  list: AdminArticleItem[];
  page: number;
  pageSize: number;
  total: number;
  totalPages: number;
};

type SaveArticleRequest = {
  title: string;
  slug: string;
  summary: string;
  content: string;
  coverImage: string;
  categoryId: number;
  tagIds: number[];
  status: string;
  isSticky: boolean;
  allowComment: boolean;
  publishedAt: string;
};

const API_BASE = import.meta.env.VITE_API_BASE_URL ?? 'http://127.0.0.1:8080';
const HERO_BACKGROUND_URL = `${API_BASE}/img/backg.jpg`;
const AVATAR_URL = `${API_BASE}/img/avator.png`;
const HERO_TITLE = 'Welcome to XJT Blog';
const HERO_SUBTITLE = '这里是 XJT 的个人博客，同时也是简历与项目记录的一部分。';

const STATIC_SOCIALS: SocialLink[] = [
  { name: 'Bilibili', url: 'https://space.bilibili.com/12345678', icon: 'tv' },
  { name: 'GitHub', url: 'https://github.com/example', icon: 'github' },
  { name: 'WeChat', url: '#', icon: 'message-circle' },
  { name: 'QQ', url: '#', icon: 'message-square' },
];

const STATIC_SITE: SiteProfile = {
  name: '小凛',
  subtitle: 'Full-Stack Developer / Algorithm Enthusiast',
  bio: '热爱全栈开发和开发玩过的MMO类游戏的DPS桌面端插件。\n同时也会有AI自动生成每日文章发布在上面！',
  socials: STATIC_SOCIALS,
  stats: [
    { label: '文章', value: '持续更新' },
    { label: '标签', value: '真实整理' },
  ],
  notice: {
    title: '公告',
    content: '欢迎来到我的博客，这里会记录文章、项目、以及我的一些照片存档点！还有就是用AI自动生成每日要闻！',
    button: '关于我的简历！',
  },
};

const STATIC_STATS: SiteStats = {
  articleCount: '持续更新',
  categoryCount: '按文章分类',
  tagCount: '真实标签',
  commentCount: '已开放',
};

const STATIC_ABOUT: AboutData = {
  name: 'XJT',
  title: 'Full-Stack Developer / Algorithm Enthusiast',
  bio: '热爱算法、性能优化与优雅的代码设计，专注 Go、C++ 与现代前端技术，也会记录分布式系统和工程化相关实践。',
  socials: STATIC_SOCIALS,
  skills: [
    { label: 'Golang / Gin / GORM', progress: 95 },
    { label: 'Modern React / TypeScript', progress: 88 },
    { label: 'C++ / Algorithm', progress: 85 },
    { label: 'MySQL / Distributed Systems', progress: 82 },
  ],
  timeline: [
    {
      title: 'Backend Engineer',
      subtitle: 'Personal Growth Track',
      date: '2023 - Present',
      description: '持续投入 Go 后端、数据库设计、服务接口和工程化实践。',
    },
    {
      title: 'Algorithm Learner',
      subtitle: 'Competitive Programming',
      date: '2021 - Present',
      description: '长期训练算法基础与题目分析能力，也会整理笔记和经验。',
    },
  ],
  projects: [
    {
      name: 'Lily Blog',
      description: 'A personal blog driven by Go, Gin, GORM, MySQL and React.',
      stars: 1,
    },
    {
      name: 'Algo Notes',
      description: 'Algorithm notes, templates and problem-solving summaries.',
      stars: 1,
    },
  ],
};

const socialIconMap: Record<string, React.ReactNode> = {
  github: <Github size={16} />,
  tv: <Tv size={16} />,
  'message-circle': <MessageCircle size={16} />,
  'message-square': <MessageSquare size={16} />,
};

async function fetchApi<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, options);
  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`);
  }
  const json = (await response.json()) as ApiEnvelope<T>;
  if (json.code !== 0) {
    throw new Error(json.message || 'Request failed');
  }
  return json.data;
}

function authHeaders(token: string | null) {
  if (!token) {
    return { 'Content-Type': 'application/json' };
  }
  return {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${token}`,
  };
}

const Navbar = ({
  onViewChange,
  socials,
  searchInput,
  onSearchInputChange,
  onSearchSubmit,
}: {
  onViewChange: (view: View) => void;
  socials: SocialLink[];
  searchInput: string;
  onSearchInputChange: (value: string) => void;
  onSearchSubmit: () => void;
}) => {
  const [isMyHovered, setIsMyHovered] = useState(false);

  return (
    <nav className="glass-nav mt-0 w-[95%] max-w-7xl flex items-center justify-between px-6 py-6 z-50 sticky top-0 rounded-t-none border-t-0 shadow-md">
      <div className="flex items-center space-x-2 cursor-pointer" onClick={() => onViewChange('home')}>
        <span className="text-xl font-bold tracking-tighter text-accent-green">Lily Blog</span>
      </div>

      <div className="hidden md:flex items-center space-x-6 text-sm font-medium text-gray-700">
        <button className="flex items-center gap-1 hover:text-accent-green transition-colors" onClick={() => onViewChange('home')}>
          <Home size={14} /> 主页
        </button>
        <button className="flex items-center gap-1 hover:text-accent-green transition-colors" onClick={() => onViewChange('archive')}>
          <Archive size={14} /> 归档
        </button>
        <button className="flex items-center gap-1 hover:text-accent-green transition-colors" onClick={() => onViewChange('about')}>
          <Info size={14} /> 关于
        </button>
        <a className="flex items-center gap-1 hover:text-accent-green transition-colors" href="/admin">
          <LogIn size={14} /> 登录
        </a>

        <div className="relative" onMouseEnter={() => setIsMyHovered(true)} onMouseLeave={() => setIsMyHovered(false)}>
          <button className="flex items-center gap-1 hover:text-accent-green transition-colors py-2">
            <User size={14} /> 关于我的链接 <ChevronDown size={10} />
          </button>
          <AnimatePresence>
            {isMyHovered ? (
              <motion.div
                initial={{ opacity: 0, y: 10, scale: 0.95 }}
                animate={{ opacity: 1, y: 0, scale: 1 }}
                exit={{ opacity: 0, y: 10, scale: 0.95 }}
                className="absolute top-full left-0 mt-1 w-48 bg-white rounded-xl shadow-xl border border-gray-100 p-2 z-[60]"
              >
                {socials.map((social) => (
                  <DropdownItem key={social.name} icon={socialIconMap[social.icon ?? ''] ?? <LinkIcon size={14} />} label={social.name} href={social.url} />
                ))}
              </motion.div>
            ) : null}
          </AnimatePresence>
        </div>
      </div>

      <div className="flex items-center gap-3 text-gray-600">
        <div className="hidden md:flex items-center bg-white/80 border border-gray-100 rounded-xl px-3 py-2 gap-2 shadow-sm">
          <Search size={16} className="text-accent-green" />
          <input
            value={searchInput}
            onChange={(event) => onSearchInputChange(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                onSearchSubmit();
              }
            }}
            placeholder="搜索文章"
            className="bg-transparent text-sm outline-none w-32"
          />
        </div>
        <button onClick={onSearchSubmit} className="hover:text-accent-green transition-colors">
          <Search size={18} />
        </button>
        <Palette size={18} className="cursor-pointer hover:text-accent-green" />
        <Menu size={18} className="cursor-pointer hover:text-accent-green" />
        <ImageIcon size={18} className="cursor-pointer hover:text-accent-green" />
        <Sun size={18} className="cursor-pointer hover:text-accent-green" />
      </div>
    </nav>
  );
};

const DropdownItem = ({ icon, label, href }: { icon: React.ReactNode; label: string; href: string }) => (
  <a href={href || '#'} target="_blank" rel="noreferrer" className="flex items-center gap-3 px-3 py-2.5 rounded-lg text-gray-600 hover:text-accent-green hover:bg-accent-light transition-all">
    <span className="text-accent-green">{icon}</span>
    <span className="text-xs font-bold">{label}</span>
  </a>
);

const Hero = () => (
  <header className="relative flex flex-col items-center h-[400px] overflow-hidden -mt-20">
    <div className="absolute inset-0 bg-cover bg-center z-0" style={{ backgroundImage: `url('${HERO_BACKGROUND_URL}')` }} />
    <div className="hero-overlay absolute inset-0 z-1" />
    <div className="mt-40 text-center z-10 px-4">
      <motion.h1 initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }} className="text-5xl md:text-7xl font-bold text-white drop-shadow-lg tracking-widest">
        {HERO_TITLE}
      </motion.h1>
      <motion.p initial={{ opacity: 0 }} animate={{ opacity: 1 }} transition={{ delay: 0.3 }} className="text-white mt-4 text-lg font-light tracking-wide drop-shadow-md">
        {HERO_SUBTITLE}
      </motion.p>
    </div>
  </header>
);

const ProfileCard = ({ site }: { site: SiteProfile }) => (
  <div className="card p-6 flex flex-col items-center text-center">
    <div className="w-32 h-32 rounded-2xl overflow-hidden mb-4 border-4 border-white shadow-sm ring-1 ring-gray-100">
      <img alt="Avatar" className="w-full h-full object-cover" referrerPolicy="no-referrer" src={AVATAR_URL} />
    </div>
    <h2 className="text-xl font-bold mb-1">{site.name}</h2>
    <div className="h-1 w-8 bg-accent-green mb-3 rounded-full"></div>
    <p className="text-sm text-gray-500 mb-6 whitespace-pre-line">{site.bio}</p>
    <div className="flex space-x-3 mb-6">
      {(site.socials ?? []).slice(0, 5).map((social) => (
        <SocialIconLink key={social.name} href={social.url}>
          {socialIconMap[social.icon ?? ''] ?? <LinkIcon size={18} />}
        </SocialIconLink>
      ))}
    </div>
    <div className="w-full border-t border-dashed pt-4 flex items-center justify-center text-xs text-gray-400">
      {site.stats.map((item) => `${item.label}: ${item.value}`).join(' 路 ')}
    </div>
  </div>
);

const SocialIconLink = ({ children, href }: { children: React.ReactNode; href: string }) => (
  <a href={href || '#'} target="_blank" rel="noreferrer" className="w-10 h-10 rounded-lg bg-accent-light flex items-center justify-center text-accent-green cursor-pointer hover:bg-accent-green hover:text-white transition-all">
    {children}
  </a>
);

const AnnouncementCard = ({ notice }: { notice: SiteProfile['notice'] }) => (
  <div className="card p-6">
    <div className="flex items-center mb-4">
      <div className="article-indicator mr-3" />
      <h3 className="font-bold">{notice.title}</h3>
    </div>
    <p className="text-sm text-gray-600 leading-relaxed">{notice.content}</p>
    {notice.button ? <button className="mt-4 px-4 py-1.5 text-xs border border-accent-green text-accent-green rounded-full hover:bg-accent-light transition-colors">{notice.button}</button> : null}
  </div>
);

const CategoriesCard = ({ categories, onSelect }: { categories: CategoryItem[]; onSelect: (category: CategoryItem) => void }) => (
  <div className="card p-6">
    <div className="flex items-center mb-4">
      <div className="article-indicator mr-3" />
      <h3 className="font-bold">分类</h3>
    </div>
    <div className="space-y-2">
      {categories.map((category) => (
        <button key={category.id} onClick={() => onSelect(category)} className="w-full text-left px-3 py-2 rounded-lg bg-accent-light/40 text-sm text-gray-700 hover:bg-accent-green hover:text-white transition-colors flex justify-between">
          <span>{category.name}</span>
          <span>{category.articleCount ?? 0}</span>
        </button>
      ))}
    </div>
  </div>
);

const TagsCard = ({ tags, onSelect }: { tags: TagItem[]; onSelect: (tag: TagItem) => void }) => (
  <div className="card p-6">
    <div className="flex items-center mb-4">
      <div className="article-indicator mr-3" />
      <h3 className="font-bold">标签</h3>
    </div>
    <div className="flex flex-wrap gap-2">
      {tags.map((tag) => (
        <button key={tag.id} onClick={() => onSelect(tag)} className="px-3 py-1 bg-accent-light text-accent-green text-xs rounded-lg cursor-pointer hover:bg-accent-green hover:text-white transition-colors">
          {tag.name} ({tag.articleCount ?? 0})
        </button>
      ))}
    </div>
  </div>
);

const ArticleCard = ({
  article,
  onClick,
  onCategoryClick,
  onTagClick,
}: {
  article: ArticleListItem;
  onClick: () => void;
  onCategoryClick: (categoryName: string) => void;
  onTagClick: (tagName: string) => void;
}) => (
  <motion.article initial={{ opacity: 0, y: 20 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }} className="card p-6 flex flex-col md:flex-row justify-between gap-6 group">
    <div className="flex-1 cursor-pointer" onClick={onClick}>
      <div className="flex items-center mb-3">
        {article.isSticky ? <Pin size={18} className="text-accent-green mr-2" /> : <div className="article-indicator mr-3" />}
        <h2 className="text-2xl font-bold text-gray-800 group-hover:text-accent-green transition-colors line-clamp-2">{article.title}</h2>
      </div>
      <div className="flex flex-wrap items-center gap-4 text-xs text-gray-400 mb-4">
        <span className="flex items-center gap-1"><CalendarIcon size={14} className="text-accent-green" /> {article.publishedAt}</span>
        <button className="flex items-center gap-1 hover:text-accent-green" onClick={(event) => { event.stopPropagation(); onCategoryClick(article.category); }}>
          <FolderOpen size={14} className="text-accent-green" /> {article.category}
        </button>
        <span className="flex items-center gap-1"><FileText size={14} className="text-accent-green" /> {article.wordCount} 字</span>
      </div>
      <p className="text-gray-600 text-sm mb-6 leading-relaxed line-clamp-3">{article.summary}</p>
      <div className="flex flex-wrap gap-3 text-[10px] text-gray-400">
        {article.tags.map((tag) => (
          <button key={tag} onClick={(event) => { event.stopPropagation(); onTagClick(tag); }} className="hover:text-accent-green">
            # {tag}
          </button>
        ))}
      </div>
    </div>
    <div className="w-full md:w-1/3 max-w-[200px] flex shrink-0 items-center justify-center">
      {article.coverImage ? (
        <div className="w-full h-32 md:h-full bg-gray-100 rounded-xl overflow-hidden flex items-center justify-center">
          <img src={article.coverImage} alt={article.title} className="w-full h-full object-cover group-hover:scale-105 transition-transform" />
        </div>
      ) : article.author ? (
        <div className="w-full h-full flex flex-col items-center justify-center text-center p-4">
          {article.author.avatar ? <img alt={article.author.name} className="w-12 h-12 rounded-full border border-gray-100 mb-3" src={article.author.avatar} referrerPolicy="no-referrer" /> : null}
          <p className="text-xs font-bold">{article.author.name}</p>
          <p className="text-[10px] text-gray-400 mt-1">{article.author.bio}</p>
        </div>
      ) : null}
    </div>
  </motion.article>
);

const ArticleDetailView = ({
  article,
  comments,
  commentForm,
  onCommentFormChange,
  onCommentSubmit,
  onBack,
  onCategoryClick,
  onTagClick,
}: {
  article: ArticleDetail;
  comments: CommentItem[];
  commentForm: { nickname: string; email: string; website: string; content: string };
  onCommentFormChange: (field: 'nickname' | 'email' | 'website' | 'content', value: string) => void;
  onCommentSubmit: () => void;
  onBack: () => void;
  onCategoryClick: (categoryName: string) => void;
  onTagClick: (tagName: string) => void;
}) => (
  <motion.div initial={{ opacity: 0, scale: 0.98 }} animate={{ opacity: 1, scale: 1 }} className="card p-8 md:p-12">
    <button onClick={onBack} className="mb-8 flex items-center gap-2 text-sm font-bold text-accent-green hover:translate-x-[-4px] transition-transform">
      <ChevronLeft size={16} /> 杩斿洖鍒楄〃
    </button>

    <header className="mb-10">
      <div className="flex items-center gap-3 mb-4">
        <div className="article-indicator" />
        <button onClick={() => onCategoryClick(article.category)} className="text-sm font-bold text-accent-green uppercase tracking-wider hover:underline">
          {article.category}
        </button>
      </div>
      <h1 className="text-4xl md:text-5xl font-bold text-gray-800 mb-6 leading-tight">{article.title}</h1>
      <div className="flex flex-wrap items-center gap-6 text-sm text-gray-400 border-b border-gray-100 pb-6">
        <span className="flex items-center gap-2"><CalendarIcon size={16} className="text-accent-green" /> {article.publishedAt}</span>
        <span className="flex items-center gap-2"><FileText size={16} className="text-accent-green" /> {article.wordCount} 字</span>
        <span className="flex items-center gap-2"><User size={16} className="text-accent-green" /> {article.author?.name || '匿名作者'}</span>
        <div className="flex gap-3">
          {article.tags.map((tag) => (
            <button key={tag} onClick={() => onTagClick(tag)} className="px-2 py-0.5 bg-accent-light text-accent-green text-[10px] rounded hover:bg-accent-green hover:text-white">
              # {tag}
            </button>
          ))}
        </div>
      </div>
    </header>

    <div className="prose prose-accent max-w-none text-gray-700 leading-relaxed font-sans mb-12">
      <div className="markdown-body">
        <Markdown>{article.content || article.summary}</Markdown>
      </div>
    </div>

    <div className="bg-accent-light/30 border border-accent-light p-4 rounded-xl flex items-center gap-4 mb-10">
      <div className="w-10 h-10 bg-accent-light rounded-lg flex items-center justify-center text-accent-green">
        <Info size={20} />
      </div>
      <div>
        <p className="text-sm font-bold text-gray-700">浏览 {article.viewCount} · 点赞 {article.likeCount}</p>
        <p className="text-xs text-gray-400">{article.allowComment ? '当前文章允许评论' : '当前文章已关闭评论'}</p>
      </div>
    </div>

    <div className="card p-6 border border-gray-100 shadow-none">
      <div className="flex items-center mb-6">
        <div className="article-indicator mr-3" />
        <h3 className="font-bold">评论区</h3>
      </div>

      <div className="space-y-4 mb-8">
        {comments.length > 0 ? comments.map((comment) => (
          <div key={comment.id} className="border border-gray-100 rounded-xl p-4 bg-gray-50/70">
            <div className="flex items-center justify-between mb-2">
              <span className="text-sm font-bold text-gray-800">{comment.nickname}</span>
              <span className="text-xs text-gray-400">{comment.createdAt}</span>
            </div>
            <p className="text-sm text-gray-600 leading-relaxed whitespace-pre-wrap">{comment.content}</p>
          </div>
        )) : <p className="text-sm text-gray-400">还没有评论，来留下第一条吧。</p>}
      </div>

      {article.allowComment ? (
        <div className="space-y-4">
          <textarea
            value={commentForm.content}
            onChange={(event) => onCommentFormChange('content', event.target.value)}
            placeholder="鍐欎笅浣犵殑鎯虫硶..."
            className="w-full h-36 bg-gray-50 border border-gray-100 rounded-2xl p-4 text-sm focus:outline-none focus:ring-2 focus:ring-accent-green/20 focus:bg-white transition-all resize-none"
          />
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <input value={commentForm.nickname} onChange={(event) => onCommentFormChange('nickname', event.target.value)} placeholder="鏄电О" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
            <input value={commentForm.email} onChange={(event) => onCommentFormChange('email', event.target.value)} placeholder="閭" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
            <input value={commentForm.website} onChange={(event) => onCommentFormChange('website', event.target.value)} placeholder="缃戠珯锛堝彲閫夛級" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
          </div>
          <div className="flex justify-end">
            <button onClick={onCommentSubmit} className="px-5 py-2.5 bg-accent-green text-white rounded-xl text-sm font-bold hover:opacity-90 transition-all flex items-center gap-2">
              <Send size={15} /> 鍙戦€佽瘎璁?            </button>
          </div>
        </div>
      ) : null}
    </div>
  </motion.div>
);

const SiteStatsCard = ({ stats }: { stats: SiteStats }) => (
  <div className="card p-6">
    <div className="flex items-center mb-4">
      <div className="article-indicator mr-3" />
      <h3 className="font-bold">站点统计</h3>
    </div>
    <div className="space-y-4 text-sm font-medium">
      <StatItem icon={<FileText size={16} />} label="文章" value={stats.articleCount} />
      <StatItem icon={<FolderOpen size={16} />} label="分类" value={stats.categoryCount} />
      <StatItem icon={<Tag size={16} />} label="标签" value={stats.tagCount} />
      <StatItem icon={<MessageCircle size={16} />} label="评论" value={stats.commentCount} />
    </div>
  </div>
);

const StatItem = ({ icon, label, value }: { icon: React.ReactNode; label: string; value: string }) => (
  <div className="flex justify-between items-center group">
    <span className="text-gray-500 flex items-center gap-2 group-hover:text-accent-green transition-colors">
      <span className="text-accent-green">{icon}</span>
      {label}
    </span>
    <span className="font-bold">{value}</span>
  </div>
);

const CalendarCard = ({ currentDate, items, onMonthChange }: { currentDate: Date; items: ArticleCalendarItem[]; onMonthChange: (date: Date) => void }) => {
  const year = currentDate.getFullYear();
  const month = currentDate.getMonth();
  const daysInMonth = new Date(year, month + 1, 0).getDate();
  const firstDay = (new Date(year, month, 1).getDay() + 6) % 7;
  const days = Array.from({ length: daysInMonth }, (_, i) => i + 1);
  const padding = Array.from({ length: firstDay }, (_, i) => i);

  return (
    <div className="card p-6 min-h-[340px] flex flex-col">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center">
          <div className="article-indicator mr-3" />
          <h3 className="font-bold">{year} 年 {month + 1} 月</h3>
        </div>
        <div className="flex items-center gap-3 text-gray-400 text-xs">
          <ChevronLeft size={16} className="cursor-pointer hover:text-accent-green transition-colors" onClick={() => onMonthChange(new Date(year, month - 1, 1))} />
          <ChevronRight size={16} className="cursor-pointer hover:text-accent-green transition-colors" onClick={() => onMonthChange(new Date(year, month + 1, 1))} />
        </div>
      </div>
      <div className="grid grid-cols-7 text-center text-[10px] text-gray-400 mb-2 font-bold">
        {['一', '二', '三', '四', '五', '六', '日'].map((day) => <div key={day}>{day}</div>)}
      </div>
      <div className="grid grid-cols-7 gap-y-1.5 text-[10px] font-medium mb-6">
        {padding.map((item) => <div key={`pad-${item}`}></div>)}
        {days.map((day) => (
          <div key={day} className="h-7 flex items-center justify-center rounded-lg transition-colors relative cursor-default hover:bg-gray-50">
            {day}
            {items.some((item) => item.day === day) ? <div className="absolute bottom-1 w-1 h-1 bg-accent-green rounded-full" /> : null}
          </div>
        ))}
      </div>
      <div className="mt-4 pt-4 border-t border-dashed border-gray-100 space-y-3">
        <p className="text-[10px] font-bold text-gray-400 uppercase tracking-wider">本月文章</p>
        <div className="space-y-2">
          {items.length > 0 ? items.map((item) => (
            <div key={item.id} className="text-xs text-gray-600 truncate flex items-center gap-2">
              <div className="w-1 h-1 rounded-full bg-accent-green" />
              {item.title}
            </div>
          )) : <p className="text-xs text-gray-400">本月暂无文章</p>}
        </div>
      </div>
    </div>
  );
};

const AboutView = ({ about }: { about: AboutData }) => (
  <motion.div initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="card p-8 md:p-12 space-y-12">
    <section className="flex flex-col md:flex-row gap-8 items-start">
      <div className="relative">
        <img src={AVATAR_URL} alt="Profile" className="w-32 h-32 rounded-2xl shadow-lg border-2 border-white object-cover" referrerPolicy="no-referrer" />
      </div>
      <div className="flex-1">
        <h1 className="text-4xl font-bold text-gray-800 mb-2 tracking-tight">{about.name}</h1>
        <p className="text-accent-green font-bold mb-4 uppercase tracking-widest text-sm">{about.title}</p>
        <p className="text-gray-500 leading-relaxed text-sm">{about.bio}</p>
        <div className="flex gap-4 mt-6">
          {about.socials.map((social) => (
            <SocialIconLink key={social.name} href={social.url}>
              {socialIconMap[social.icon ?? ''] ?? <LinkIcon size={20} />}
            </SocialIconLink>
          ))}
        </div>
      </div>
    </section>

    <div className="grid grid-cols-1 md:grid-cols-2 gap-12 pt-8 border-t border-gray-100">
      <section className="space-y-6">
        <div className="flex items-center gap-3">
          <div className="article-indicator" />
          <h2 className="text-xl font-bold text-gray-800">专业技能</h2>
        </div>
        <div className="space-y-4">
          {about.skills.map((skill) => <SkillProgress key={skill.label} label={skill.label} progress={skill.progress} />)}
        </div>
      </section>

      <section className="space-y-6">
        <div className="flex items-center gap-3">
          <div className="article-indicator" />
          <h2 className="text-xl font-bold text-gray-800">经历回顾</h2>
        </div>
        <div className="space-y-6">
          {about.timeline.map((item) => <TimelineItem key={`${item.date}-${item.title}`} title={item.title} subtitle={item.subtitle} date={item.date} description={item.description} />)}
        </div>
      </section>
    </div>

    <section className="space-y-6 pt-8 border-t border-gray-100">
      <div className="flex items-center gap-3">
        <div className="article-indicator" />
        <h2 className="text-xl font-bold text-gray-800">开源项目</h2>
      </div>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {about.projects.map((project) => <RepoCard key={project.name} name={project.name} desc={project.description} stars={project.stars} />)}
      </div>
    </section>
  </motion.div>
);

const SkillProgress = ({ label, progress }: { label: string; progress: number }) => (
  <div className="space-y-2">
    <div className="flex justify-between text-xs font-bold">
      <span className="text-gray-600">{label}</span>
      <span className="text-accent-green">{progress}%</span>
    </div>
    <div className="h-2 bg-accent-light rounded-full overflow-hidden">
      <motion.div initial={{ width: 0 }} whileInView={{ width: `${progress}%` }} className="h-full bg-accent-green" />
    </div>
  </div>
);

const TimelineItem = ({ title, subtitle, date, description }: { title: string; subtitle: string; date: string; description: string }) => (
  <div className="relative pl-6 border-l-2 border-accent-light">
    <div className="absolute left-[-5px] top-1.5 w-2 h-2 rounded-full bg-accent-green" />
    <p className="text-xs font-bold text-accent-green mb-1">{date}</p>
    <h3 className="text-sm font-bold text-gray-800">{title}</h3>
    <p className="text-[10px] text-gray-400 mb-2">{subtitle}</p>
    <p className="text-xs text-gray-500 leading-relaxed">{description}</p>
  </div>
);

const RepoCard = ({ name, desc, stars }: { name: string; desc: string; stars: number }) => (
  <div className="p-4 rounded-xl border border-gray-100 hover:border-accent-green transition-all group">
    <div className="flex items-center justify-between mb-2">
      <h3 className="text-sm font-bold text-gray-800 group-hover:text-accent-green">{name}</h3>
      <span className="text-[10px] font-bold text-accent-green">★ {stars}</span>
    </div>
    <p className="text-[10px] text-gray-400 leading-relaxed">{desc}</p>
  </div>
);

const ArchiveView = ({ articles, onArticleClick }: { articles: ArticleArchiveItem[]; onArticleClick: (id: number) => void }) => {
  const groupedByYear = articles.reduce<Record<string, ArticleArchiveItem[]>>((acc, article) => {
    const year = article.publishedAt.split('-')[0];
    if (!acc[year]) {
      acc[year] = [];
    }
    acc[year].push(article);
    return acc;
  }, {});

  const years = Object.keys(groupedByYear).sort((a, b) => Number(b) - Number(a));

  return (
    <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="card p-8 md:p-12">
      <div className="flex items-center gap-4 mb-12">
        <div className="article-indicator" />
        <h1 className="text-3xl font-bold text-gray-800">文章归档</h1>
      </div>
      <div className="space-y-12">
        {years.map((year) => (
          <div key={year} className="relative">
            <div className="flex items-center gap-6 mb-8 group">
              <h2 className="text-4xl font-bold text-gray-800 tracking-tight">{year}</h2>
              <div className="flex-1 h-[2px] bg-accent-light group-hover:bg-accent-green transition-colors" />
              <span className="text-sm font-bold text-gray-400">{groupedByYear[year].length} 篇文章</span>
            </div>
            <div className="relative pl-12 space-y-8">
              <div className="absolute left-[11px] top-[-10px] bottom-[-40px] w-[2px] bg-accent-light border-l border-dashed border-gray-200" />
              {groupedByYear[year].map((article) => (
                <div key={article.id} className="relative group cursor-pointer" onClick={() => onArticleClick(article.id)}>
                  <div className="absolute left-[-45px] top-1/2 -translate-y-1/2 w-2 h-2 rounded-full bg-gray-400 group-hover:bg-accent-green group-hover:scale-150 transition-all z-10" />
                  <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 p-4 rounded-xl hover:bg-accent-light/30 transition-all">
                    <div className="flex items-center gap-6 overflow-hidden">
                      <span className="text-xs font-mono font-bold text-gray-400 shrink-0">{article.publishedAt.split('-').slice(1).join('-')}</span>
                      <h3 className="text-lg font-bold text-gray-700 group-hover:text-accent-green transition-colors truncate">{article.title}</h3>
                    </div>
                    <div className="flex gap-2 shrink-0 md:opacity-0 group-hover:opacity-100 transition-opacity">
                      {article.tags.slice(0, 2).map((tag) => <span key={tag} className="text-[10px] font-bold text-gray-400"># {tag}</span>)}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        ))}
      </div>
    </motion.div>
  );
};

const Pagination = ({ total, current, onChange }: { total: number; current: number; onChange: (page: number) => void }) => {
  const safeTotal = Math.max(total, 1);
  const pages = Array.from({ length: safeTotal }, (_, i) => i + 1);

  return (
    <div className="flex items-center justify-center gap-3 mt-10">
      <button disabled={current === 1} onClick={() => onChange(current - 1)} className="w-10 h-10 rounded-xl bg-white border border-gray-100 flex items-center justify-center text-gray-400 hover:text-accent-green disabled:opacity-30 disabled:cursor-not-allowed transition-all shadow-sm">
        <ChevronLeft size={20} />
      </button>
      <div className="flex bg-white rounded-xl border border-gray-100 overflow-hidden shadow-sm">
        {pages.map((page) => (
          <button key={page} onClick={() => onChange(page)} className={`w-10 h-10 flex items-center justify-center text-sm font-bold transition-all ${current === page ? 'bg-accent-green text-white shadow-inner' : 'text-gray-500 hover:bg-accent-light hover:text-accent-green'}`}>
            {page}
          </button>
        ))}
      </div>
      <button disabled={current === safeTotal} onClick={() => onChange(current + 1)} className="w-10 h-10 rounded-xl bg-white border border-gray-100 flex items-center justify-center text-accent-green hover:bg-accent-light disabled:opacity-30 disabled:cursor-not-allowed transition-all shadow-sm">
        <ChevronRight size={20} />
      </button>
    </div>
  );
};

const LoadingCard = ({ title }: { title: string }) => <div className="card p-6 text-sm text-gray-400">{title}</div>;

const SectionTitle = ({ title, subtitle }: { title: string; subtitle?: string }) => (
  <div className="mb-6">
    <div className="flex items-center gap-3 mb-2">
      <div className="article-indicator" />
      <h1 className="text-3xl font-bold text-gray-800">{title}</h1>
    </div>
    {subtitle ? <p className="text-sm text-gray-500">{subtitle}</p> : null}
  </div>
);

const AdminPanel = ({
  token,
  loginForm,
  onLoginChange,
  onLoginSubmit,
  adminArticles,
  adminCategories,
  adminTags,
  articleForm,
  onArticleFormChange,
  onArticleTagToggle,
  onArticleSubmit,
  onArticleEdit,
  onArticleDelete,
  onLogout,
}: {
  token: string | null;
  loginForm: { username: string; password: string };
  onLoginChange: (field: 'username' | 'password', value: string) => void;
  onLoginSubmit: () => void;
  adminArticles: AdminArticleItem[];
  adminCategories: CategoryItem[];
  adminTags: TagItem[];
  articleForm: SaveArticleRequest & { id?: number };
  onArticleFormChange: (field: keyof SaveArticleRequest, value: string | boolean | number) => void;
  onArticleTagToggle: (tagId: number) => void;
  onArticleSubmit: () => void;
  onArticleEdit: (article: AdminArticleItem) => void;
  onArticleDelete: (id: number) => void;
  onLogout: () => void;
}) => {
  if (!token) {
    return (
      <div className="card p-8 md:p-12 space-y-6">
        <SectionTitle title="后台登录" subtitle="默认账号可以使用 admin / admin123 进行测试。" />
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <input value={loginForm.username} onChange={(event) => onLoginChange('username', event.target.value)} placeholder="用户名" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
          <input type="password" value={loginForm.password} onChange={(event) => onLoginChange('password', event.target.value)} placeholder="瀵嗙爜" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
        </div>
        <button onClick={onLoginSubmit} className="px-5 py-2.5 bg-accent-green text-white rounded-xl text-sm font-bold hover:opacity-90 transition-all">
          登录
        </button>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="card p-8 md:p-12 space-y-6">
        <div className="flex items-start justify-between gap-4">
          <SectionTitle title="文章管理" subtitle="创建、编辑和删除博客文章。" />
          <button onClick={onLogout} className="px-4 py-2 rounded-xl border border-gray-200 text-sm hover:bg-gray-50">
            退出登录
          </button>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <input value={articleForm.title} onChange={(event) => onArticleFormChange('title', event.target.value)} placeholder="文章标题" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
          <input value={articleForm.slug} onChange={(event) => onArticleFormChange('slug', event.target.value)} placeholder="Slug" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
          <input value={articleForm.coverImage} onChange={(event) => onArticleFormChange('coverImage', event.target.value)} placeholder="封面图 URL" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
          <input value={articleForm.publishedAt} onChange={(event) => onArticleFormChange('publishedAt', event.target.value)} placeholder="发布时间，例如 2026-05-06" className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none" />
        </div>

        <textarea value={articleForm.summary} onChange={(event) => onArticleFormChange('summary', event.target.value)} placeholder="鎽樿" className="w-full h-24 bg-gray-50 border border-gray-100 rounded-2xl p-4 text-sm focus:outline-none resize-none" />
        <textarea value={articleForm.content} onChange={(event) => onArticleFormChange('content', event.target.value)} placeholder="正文，支持 Markdown" className="w-full h-56 bg-gray-50 border border-gray-100 rounded-2xl p-4 text-sm focus:outline-none resize-none" />

        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <select value={articleForm.categoryId} onChange={(event) => onArticleFormChange('categoryId', Number(event.target.value))} className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none">
            <option value={0}>閫夋嫨鍒嗙被</option>
            {adminCategories.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}
          </select>
          <select value={articleForm.status} onChange={(event) => onArticleFormChange('status', event.target.value)} className="w-full py-3 px-4 text-sm bg-gray-50 border border-gray-100 rounded-xl focus:outline-none">
            <option value="draft">draft</option>
            <option value="published">published</option>
            <option value="private">private</option>
          </select>
          <div className="flex items-center gap-4 px-4 py-3 bg-gray-50 border border-gray-100 rounded-xl text-sm">
            <label className="flex items-center gap-2">
              <input type="checkbox" checked={articleForm.isSticky} onChange={(event) => onArticleFormChange('isSticky', event.target.checked)} />
              缃《
            </label>
            <label className="flex items-center gap-2">
              <input type="checkbox" checked={articleForm.allowComment} onChange={(event) => onArticleFormChange('allowComment', event.target.checked)} />
              璇勮
            </label>
          </div>
        </div>

        <div className="flex flex-wrap gap-2">
          {adminTags.map((tag) => {
            const active = articleForm.tagIds.includes(tag.id);
            return (
              <button key={tag.id} onClick={() => onArticleTagToggle(tag.id)} className={`px-3 py-1 rounded-lg text-xs transition-colors ${active ? 'bg-accent-green text-white' : 'bg-accent-light text-accent-green'}`}>
                {tag.name}
              </button>
            );
          })}
        </div>

        <button onClick={onArticleSubmit} className="px-5 py-2.5 bg-accent-green text-white rounded-xl text-sm font-bold hover:opacity-90 transition-all">
          {articleForm.id ? '鏇存柊鏂囩珷' : '鍒涘缓鏂囩珷'}
        </button>
      </div>

      <div className="card p-8 md:p-12">
        <SectionTitle title="文章列表" subtitle="点击编辑或删除现有文章。" />
        <div className="space-y-4">
          {adminArticles.map((article) => (
            <div key={article.id} className="border border-gray-100 rounded-xl p-4 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
              <div>
                <p className="font-bold text-gray-800">{article.title}</p>
                <p className="text-xs text-gray-400 mt-1">{article.category} · {article.status} · {article.publishedAt || '未发布'}</p>
              </div>
              <div className="flex gap-2">
                <button onClick={() => onArticleEdit(article)} className="px-4 py-2 rounded-xl border border-gray-200 text-sm hover:bg-gray-50">编辑</button>
                <button onClick={() => onArticleDelete(article.id)} className="px-4 py-2 rounded-xl border border-red-200 text-sm text-red-500 hover:bg-red-50">删除</button>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};

export default function App() {
  const [showScrollTop, setShowScrollTop] = useState(false);
  const [view, setView] = useState<View>('home');
  const [currentPage, setCurrentPage] = useState(1);
  const [currentMonth, setCurrentMonth] = useState(new Date());
  const [searchInput, setSearchInput] = useState('');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState<CategoryItem | null>(null);
  const [selectedTag, setSelectedTag] = useState<TagItem | null>(null);
  const [categories, setCategories] = useState<CategoryItem[]>([]);
  const [tags, setTags] = useState<TagItem[]>([]);
  const [articleList, setArticleList] = useState<ArticleListResponse | null>(null);
  const [archiveList, setArchiveList] = useState<ArticleArchiveItem[]>([]);
  const [calendarItems, setCalendarItems] = useState<ArticleCalendarItem[]>([]);
  const [selectedArticle, setSelectedArticle] = useState<ArticleDetail | null>(null);
  const [comments, setComments] = useState<CommentItem[]>([]);
  const [commentForm, setCommentForm] = useState({ nickname: '', email: '', website: '', content: '' });
  const [loadingDetail, setLoadingDetail] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [adminToken, setAdminToken] = useState<string | null>(() => localStorage.getItem('lily_admin_token'));
  const [loginForm, setLoginForm] = useState({ username: 'admin', password: 'admin123' });
  const [adminArticles, setAdminArticles] = useState<AdminArticleItem[]>([]);
  const [adminForm, setAdminForm] = useState<SaveArticleRequest & { id?: number }>({
    title: '',
    slug: '',
    summary: '',
    content: '',
    coverImage: '',
    categoryId: 0,
    tagIds: [],
    status: 'draft',
    isSticky: false,
    allowComment: true,
    publishedAt: '',
  });

  useEffect(() => {
    const handleScroll = () => setShowScrollTop(window.scrollY > 400);
    window.addEventListener('scroll', handleScroll);
    return () => window.removeEventListener('scroll', handleScroll);
  }, []);

  useEffect(() => {
    const bootstrap = async () => {
      try {
        setError(null);
        const [categoryData, tagData, archiveData] = await Promise.all([
          fetchApi<CategoryItem[]>('/api/categories'),
          fetchApi<TagItem[]>('/api/tags'),
          fetchApi<ArticleArchiveItem[]>('/api/articles/archive'),
        ]);
        setCategories(categoryData);
        setTags(tagData);
        setArchiveList(archiveData);
      } catch (err) {
        setError(err instanceof Error ? err.message : '初始化加载失败');
      }
    };
    void bootstrap();
  }, []);

  useEffect(() => {
    const loadArticles = async () => {
      try {
        const params = new URLSearchParams({
          page: String(currentPage),
          pageSize: '3',
        });
        if (selectedCategory) {
          params.set('category', selectedCategory.slug);
        }
        if (selectedTag) {
          params.set('tag', selectedTag.slug);
        }
        if (searchQuery.trim()) {
          params.set('q', searchQuery.trim());
        }

        const data = await fetchApi<ArticleListResponse>(`/api/articles?${params.toString()}`);
        setArticleList(data);
      } catch (err) {
        setError(err instanceof Error ? err.message : '文章加载失败');
      }
    };
    void loadArticles();
  }, [currentPage, selectedCategory, selectedTag, searchQuery]);

  useEffect(() => {
    const loadCalendar = async () => {
      try {
        const year = currentMonth.getFullYear();
        const month = currentMonth.getMonth() + 1;
        const data = await fetchApi<ArticleCalendarItem[]>(`/api/articles/calendar?year=${year}&month=${month}`);
        setCalendarItems(data);
      } catch {
        setCalendarItems([]);
      }
    };
    void loadCalendar();
  }, [currentMonth]);

  useEffect(() => {
    if (!adminToken || view !== 'admin') {
      setAdminArticles([]);
      return;
    }

    const loadAdminArticles = async () => {
      try {
        const data = await fetchApi<AdminArticleListResponse>('/api/admin/articles?page=1&pageSize=50', {
          headers: authHeaders(adminToken),
        });
        setAdminArticles(data.list);
      } catch (err) {
        if (err instanceof Error && err.message.includes('401')) {
          localStorage.removeItem('lily_admin_token');
          setAdminToken(null);
          setAdminArticles([]);
          return;
        }
        setError(err instanceof Error ? err.message : '后台文章加载失败');
      }
    };
    void loadAdminArticles();
  }, [adminToken, view]);

  const resetFilters = () => {
    setSelectedCategory(null);
    setSelectedTag(null);
    setSearchQuery('');
    setSearchInput('');
    setCurrentPage(1);
  };

  const navigateToCategory = (categoryName: string) => {
    const category = categories.find((item) => item.name === categoryName) || null;
    setSelectedCategory(category);
    setSelectedTag(null);
    setSearchQuery('');
    setCurrentPage(1);
    setView('category');
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const navigateToTag = (tagName: string) => {
    const tag = tags.find((item) => item.name === tagName) || null;
    setSelectedTag(tag);
    setSelectedCategory(null);
    setSearchQuery('');
    setCurrentPage(1);
    setView('tag');
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const handleSearchSubmit = () => {
    setSelectedCategory(null);
    setSelectedTag(null);
    setSearchQuery(searchInput.trim());
    setCurrentPage(1);
    setView('search');
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const navigateToDetail = async (id: number) => {
    try {
      setLoadingDetail(true);
      const [articleData, commentData] = await Promise.all([
        fetchApi<ArticleDetail>(`/api/articles/${id}`),
        fetchApi<CommentItem[]>(`/api/articles/${id}/comments`),
      ]);
      setSelectedArticle(articleData);
      setComments(commentData);
      setView('detail');
      window.scrollTo({ top: 0, behavior: 'instant' });
    } catch (err) {
      setError(err instanceof Error ? err.message : '文章详情加载失败');
    } finally {
      setLoadingDetail(false);
    }
  };

  const submitComment = async () => {
    if (!selectedArticle) {
      return;
    }
    try {
      const created = await fetchApi<CommentItem>(`/api/articles/${selectedArticle.id}/comments`, {
        method: 'POST',
        headers: authHeaders(null),
        body: JSON.stringify(commentForm),
      });
      setComments((prev) => [...prev, created]);
      setCommentForm({ nickname: '', email: '', website: '', content: '' });
    } catch (err) {
      setError(err instanceof Error ? err.message : '评论提交失败');
    }
  };

  const handleViewChange = (nextView: View) => {
    if (nextView === 'home') {
      resetFilters();
    }
    setView(nextView);
    if (nextView !== 'detail') {
      setSelectedArticle(null);
      setComments([]);
    }
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const loginAdmin = async () => {
    try {
      const data = await fetchApi<LoginResponse>('/api/admin/login', {
        method: 'POST',
        headers: authHeaders(null),
        body: JSON.stringify(loginForm),
      });
      localStorage.setItem('lily_admin_token', data.token);
      setAdminToken(data.token);
    } catch (err) {
      setError(err instanceof Error ? err.message : '登录失败');
    }
  };

  const logoutAdmin = () => {
    localStorage.removeItem('lily_admin_token');
    setAdminToken(null);
  };

  const submitAdminArticle = async () => {
    try {
      const method = adminForm.id ? 'PUT' : 'POST';
      const path = adminForm.id ? `/api/admin/articles/${adminForm.id}` : '/api/admin/articles';
      await fetchApi<AdminArticleItem>(path, {
        method,
        headers: authHeaders(adminToken),
        body: JSON.stringify(adminForm),
      });

      const data = await fetchApi<AdminArticleListResponse>('/api/admin/articles?page=1&pageSize=50', {
        headers: authHeaders(adminToken),
      });
      setAdminArticles(data.list);
      setAdminForm({
        title: '',
        slug: '',
        summary: '',
        content: '',
        coverImage: '',
        categoryId: 0,
        tagIds: [],
        status: 'draft',
        isSticky: false,
        allowComment: true,
        publishedAt: '',
      });
    } catch (err) {
      setError(err instanceof Error ? err.message : '文章保存失败');
    }
  };

  const editAdminArticle = (article: AdminArticleItem) => {
    setAdminForm({
      id: article.id,
      title: article.title,
      slug: article.slug,
      summary: article.summary,
      content: article.content,
      coverImage: article.coverImage || '',
      categoryId: article.categoryId,
      tagIds: article.tags.map((tag) => tag.id),
      status: article.status,
      isSticky: article.isSticky,
      allowComment: article.allowComment,
      publishedAt: article.publishedAt,
    });
    setView('admin');
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const deleteAdminArticle = async (id: number) => {
    try {
      await fetchApi<{ deleted: boolean }>(`/api/admin/articles/${id}`, {
        method: 'DELETE',
        headers: authHeaders(adminToken),
      });
      setAdminArticles((prev) => prev.filter((item) => item.id !== id));
    } catch (err) {
      setError(err instanceof Error ? err.message : '文章删除失败');
    }
  };

  const pageTitle = (() => {
    if (view === 'category' && selectedCategory) {
      return {
        title: `分类：${selectedCategory.name}`,
        subtitle: selectedCategory.description || '查看该分类下的文章',
      };
    }

    if (view === 'tag' && selectedTag) {
      return {
        title: `标签：${selectedTag.name}`,
        subtitle: '查看该标签下的文章',
      };
    }

    if (view === 'search') {
      return {
        title: `搜索：${searchQuery || '全部文章'}`,
        subtitle: '搜索结果如下',
      };
    }

    return {
      title: '最新文章',
      subtitle: '来自后端接口的动态文章数据',
    };
  })();

  return (
    <div className="min-h-screen font-sans bg-[#f0f4f3]">
      <div className="sticky top-0 z-50 flex justify-center w-full px-4 h-0 pointer-events-none">
        <div className="pointer-events-auto w-full flex justify-center">
          <Navbar
            onViewChange={handleViewChange}
            socials={STATIC_SOCIALS}
            searchInput={searchInput}
            onSearchInputChange={setSearchInput}
            onSearchSubmit={handleSearchSubmit}
          />
        </div>
      </div>

      {view === 'home' || view === 'category' || view === 'tag' || view === 'search' ? <Hero /> : null}

      <main className={`max-w-7xl mx-auto px-4 relative z-20 pb-20 ${view === 'detail' || view === 'archive' || view === 'about' || view === 'admin' ? 'pt-12' : '-mt-10'}`}>
        {error ? <div className="mb-6 card p-4 text-sm text-red-500">{error}</div> : null}
        <div className="grid grid-cols-1 md:grid-cols-12 gap-6">
          {view !== 'admin' ? (
            <aside className="md:col-span-3 space-y-6">
              <motion.div initial={{ opacity: 0, x: -20 }} animate={{ opacity: 1, x: 0 }}>
                <ProfileCard site={STATIC_SITE} />
              </motion.div>
              <motion.div initial={{ opacity: 0, x: -20 }} animate={{ opacity: 1, x: 0 }} transition={{ delay: 0.1 }}>
                <AnnouncementCard notice={STATIC_SITE.notice} />
              </motion.div>
              <motion.div initial={{ opacity: 0, x: -20 }} animate={{ opacity: 1, x: 0 }} transition={{ delay: 0.15 }}>
                <CategoriesCard
                  categories={categories}
                  onSelect={(category) => {
                    setSelectedCategory(category);
                    setSelectedTag(null);
                    setSearchQuery('');
                    setCurrentPage(1);
                    setView('category');
                  }}
                />
              </motion.div>
              <motion.div initial={{ opacity: 0, x: -20 }} animate={{ opacity: 1, x: 0 }} transition={{ delay: 0.2 }}>
                <TagsCard
                  tags={tags}
                  onSelect={(tag) => {
                    setSelectedTag(tag);
                    setSelectedCategory(null);
                    setSearchQuery('');
                    setCurrentPage(1);
                    setView('tag');
                  }}
                />
              </motion.div>
            </aside>
          ) : null}

          <div className={view === 'admin' ? 'md:col-span-12' : view === 'detail' || view === 'archive' || view === 'about' ? 'md:col-span-9' : 'md:col-span-6'}>
            {view === 'detail' ? (
              loadingDetail || !selectedArticle ? (
                <LoadingCard title="文章详情加载中..." />
              ) : (
                <ArticleDetailView
                  article={selectedArticle}
                  comments={comments}
                  commentForm={commentForm}
                  onCommentFormChange={(field, value) => setCommentForm((prev) => ({ ...prev, [field]: value }))}
                  onCommentSubmit={() => void submitComment()}
                  onBack={() => handleViewChange('home')}
                  onCategoryClick={navigateToCategory}
                  onTagClick={navigateToTag}
                />
              )
            ) : view === 'archive' ? (
              <ArchiveView articles={archiveList} onArticleClick={(id) => void navigateToDetail(id)} />
            ) : view === 'about' ? (
              <AboutView about={STATIC_ABOUT} />
            ) : view === 'admin' ? (
              <AdminPanel
                token={adminToken}
                loginForm={loginForm}
                onLoginChange={(field, value) => setLoginForm((prev) => ({ ...prev, [field]: value }))}
                onLoginSubmit={() => void loginAdmin()}
                adminArticles={adminArticles}
                adminCategories={categories}
                adminTags={tags}
                articleForm={adminForm}
                onArticleFormChange={(field, value) => setAdminForm((prev) => ({ ...prev, [field]: value }))}
                onArticleTagToggle={(tagId) =>
                  setAdminForm((prev) => ({
                    ...prev,
                    tagIds: prev.tagIds.includes(tagId) ? prev.tagIds.filter((id) => id !== tagId) : [...prev.tagIds, tagId],
                  }))
                }
                onArticleSubmit={() => void submitAdminArticle()}
                onArticleEdit={editAdminArticle}
                onArticleDelete={(id) => void deleteAdminArticle(id)}
                onLogout={logoutAdmin}
              />
            ) : (
              <div className="space-y-6">
                <div className="card p-6">
                  <SectionTitle title={pageTitle.title} subtitle={pageTitle.subtitle} />
                </div>
                {selectedCategory || selectedTag || searchQuery ? (
                  <div className="flex items-center justify-between">
                    <div className="flex gap-2 text-sm text-gray-500">
                      {selectedCategory ? <span className="px-3 py-1 rounded-full bg-accent-light text-accent-green">{selectedCategory.name}</span> : null}
                      {selectedTag ? <span className="px-3 py-1 rounded-full bg-accent-light text-accent-green">#{selectedTag.name}</span> : null}
                      {searchQuery ? <span className="px-3 py-1 rounded-full bg-accent-light text-accent-green">搜索：{searchQuery}</span> : null}
                    </div>
                    <button
                      onClick={() => {
                        resetFilters();
                        setView('home');
                      }}
                      className="text-sm text-accent-green hover:underline"
                    >
                      清除筛选
                    </button>
                  </div>
                ) : null}
                {(articleList?.list || []).map((article) => (
                  <ArticleCard
                    key={article.id}
                    article={article}
                    onClick={() => void navigateToDetail(article.id)}
                    onCategoryClick={navigateToCategory}
                    onTagClick={navigateToTag}
                  />
                ))}
                <Pagination
                  total={articleList?.totalPages || 0}
                  current={currentPage}
                  onChange={(page) => {
                    setCurrentPage(page);
                    window.scrollTo({ top: 0, behavior: 'smooth' });
                  }}
                />
              </div>
            )}
          </div>

          {view === 'home' || view === 'category' || view === 'tag' || view === 'search' ? (
            <aside className="md:col-span-3 space-y-6">
              <motion.div initial={{ opacity: 0, x: 20 }} animate={{ opacity: 1, x: 0 }}>
                <SiteStatsCard stats={STATIC_STATS} />
              </motion.div>
              <motion.div initial={{ opacity: 0, x: 20 }} animate={{ opacity: 1, x: 0 }} transition={{ delay: 0.1 }}>
                <CalendarCard currentDate={currentMonth} items={calendarItems} onMonthChange={setCurrentMonth} />
              </motion.div>
            </aside>
          ) : null}
        </div>
      </main>

      <motion.button
        initial={{ opacity: 0, scale: 0.8 }}
        animate={{ opacity: 1, scale: 1 }}
        onClick={() => window.scrollTo({ top: 0, behavior: 'smooth' })}
        className="fixed bottom-10 right-10 w-12 h-12 bg-white rounded-xl shadow-lg border border-gray-100 flex items-center justify-center text-accent-green hover:bg-gray-50 active:scale-95 transition-all z-[100]"
      >
        <ChevronUp size={24} />
      </motion.button>
    </div>
  );
}
