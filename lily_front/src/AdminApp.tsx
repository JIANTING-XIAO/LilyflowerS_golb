import {
  BarChart3,
  Eye,
  FileText,
  FolderOpen,
  LogOut,
  MessageSquare,
  PencilLine,
  Plus,
  Search,
  Tag,
  TrendingUp,
  Type,
} from 'lucide-react'
import type { ReactNode } from 'react'
import { useEffect, useMemo, useRef, useState } from 'react'
import ReactMarkdown from 'react-markdown'

type ApiEnvelope<T> = {
  code: number
  message: string
  data: T
}

type LoginResponse = {
  token: string
  user: {
    id: number
    username: string
    nickname: string
    role: string
  }
}

type CategoryItem = {
  id: number
  name: string
  slug: string
  description?: string
  sort?: number
  articleCount?: number
}

type TagItem = {
  id: number
  name: string
  slug: string
  articleCount?: number
}

type AdminArticleTag = {
  id: number
  name: string
  slug: string
}

type AdminArticleItem = {
  id: number
  title: string
  slug: string
  summary: string
  content: string
  coverImage?: string
  categoryId: number
  category: string
  tags: AdminArticleTag[]
  status: string
  isSticky: boolean
  allowComment: boolean
  wordCount: number
  publishedAt: string
}

type AdminArticleListResponse = {
  list: AdminArticleItem[]
}

type SaveArticleRequest = {
  title: string
  slug: string
  summary: string
  content: string
  coverImage: string
  categoryId: number
  tagIds: number[]
  status: string
  isSticky: boolean
  allowComment: boolean
  publishedAt: string
}

type AIDraftGenerateRequest = {
  topic: string
  categoryId: number
  tagIds: number[]
  keywords: string[]
  tone: string
  audience: string
  outline: string[]
  summaryHint: string
  coverImage: string
  allowComment?: boolean
}

type AIDraftGenerateResponse = {
  article: AdminArticleItem
  provider: string
  model: string
  promptPreview: string
}

type DashboardResponse = {
  summary: {
    publishedArticleCount: number
    draftArticleCount: number
    revokedCommentCount: number
    totalCommentCount: number
    totalArticleViews: number
    totalVisitors: number
    todayVisitors: number
  }
  dailyVisitors: {
    date: string
    uniqueVisitors: number
    requestCount: number
  }[]
  topArticles: {
    id: number
    title: string
    viewCount: number
  }[]
}

type AdminCommentItem = {
  id: number
  articleId: number
  articleTitle: string
  nickname: string
  email?: string
  website?: string
  content: string
  status: string
  createdAt: string
}

type AdminCommentListResponse = {
  list: AdminCommentItem[]
}

type TabKey = 'dashboard' | 'articles' | 'comments' | 'categories' | 'tags'
type EditorMode = 'edit' | 'preview' | 'split'

type DraftTypography = {
  fontFamily: string
  fontSize: string
  fontWeight: string
}

const API_BASE = import.meta.env.VITE_API_BASE_URL ?? 'http://127.0.0.1:8080'
const TOKEN_KEY = 'lily_admin_token'

const emptyArticleForm: SaveArticleRequest & { id?: number } = {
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
}

const typographyOptions = {
  families: [
    { value: '"Noto Sans SC", sans-serif', label: '思源黑体' },
    { value: '"Microsoft YaHei", sans-serif', label: '微软雅黑' },
    { value: 'Georgia, serif', label: 'Georgia' },
    { value: '"Courier New", monospace', label: 'Courier New' },
  ],
  sizes: [
    { value: '14px', label: '14px' },
    { value: '16px', label: '16px' },
    { value: '18px', label: '18px' },
    { value: '20px', label: '20px' },
    { value: '24px', label: '24px' },
  ],
  weights: [
    { value: '400', label: '常规' },
    { value: '500', label: '中等' },
    { value: '700', label: '加粗' },
    { value: '800', label: '特粗' },
  ],
}

async function fetchApi<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, options)
  const json = (await response.json()) as ApiEnvelope<T>
  if (!response.ok || json.code !== 0) {
    throw new Error(json.message || `Request failed: ${response.status}`)
  }
  return json.data
}

function authHeaders(token: string | null) {
  return {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  }
}

function Card({ title, subtitle, children }: { title: string; subtitle?: string; children: ReactNode }) {
  return (
    <section className="rounded-3xl border border-emerald-100 bg-white/90 shadow-sm p-6">
      <div className="mb-5">
        <h2 className="text-xl font-bold text-slate-900">{title}</h2>
        {subtitle ? <p className="text-sm text-slate-500 mt-1">{subtitle}</p> : null}
      </div>
      {children}
    </section>
  )
}

function EmptyHint({ children }: { children: ReactNode }) {
  return (
    <div className="rounded-2xl border border-dashed border-slate-200 bg-slate-50/80 p-6 text-sm text-slate-400">
      {children}
    </div>
  )
}

export default function AdminApp() {
  const [tab, setTab] = useState<TabKey>('dashboard')
  const [token, setToken] = useState<string | null>(() => localStorage.getItem(TOKEN_KEY))
  const [loginForm, setLoginForm] = useState({ username: 'admin', password: 'admin123' })
  const [dashboard, setDashboard] = useState<DashboardResponse | null>(null)
  const [articles, setArticles] = useState<AdminArticleItem[]>([])
  const [comments, setComments] = useState<AdminCommentItem[]>([])
  const [categories, setCategories] = useState<CategoryItem[]>([])
  const [tags, setTags] = useState<TagItem[]>([])
  const [articleForm, setArticleForm] = useState<SaveArticleRequest & { id?: number }>(emptyArticleForm)
  const [aiDraftForm, setAIDraftForm] = useState<AIDraftGenerateRequest>({
    topic: '',
    categoryId: 0,
    tagIds: [],
    keywords: [],
    tone: '偏实战、偏总结',
    audience: '有一定开发基础的读者',
    outline: [],
    summaryHint: '',
    coverImage: '',
    allowComment: true,
  })
  const [categoryForm, setCategoryForm] = useState<Partial<CategoryItem>>({})
  const [tagForm, setTagForm] = useState<Partial<TagItem>>({})
  const [commentStatus, setCommentStatus] = useState('')
  const [articleKeyword, setArticleKeyword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [generatingDraft, setGeneratingDraft] = useState(false)
  const [editorMode, setEditorMode] = useState<EditorMode>('split')
  const [draftTypography, setDraftTypography] = useState<DraftTypography>({
    fontFamily: typographyOptions.families[0].value,
    fontSize: typographyOptions.sizes[1].value,
    fontWeight: typographyOptions.weights[0].value,
  })
  const editorRef = useRef<HTMLTextAreaElement | null>(null)

  const safeToken = token

  const maxVisitors = useMemo(
    () => Math.max(...(dashboard?.dailyVisitors.map((item) => item.uniqueVisitors) ?? [1])),
    [dashboard],
  )

  const previewTitle = articleForm.title.trim() || '未命名草稿'
  const previewSummary = articleForm.summary.trim() || '这里会显示文章摘要预览。'
  const previewContent = articleForm.content.trim() || '## 开始写作\n\n在这里输入 Markdown 内容，右侧会实时预览排版和封面效果。'

  const draftPreviewStyle = useMemo(
    () => ({
      fontFamily: draftTypography.fontFamily,
      fontSize: draftTypography.fontSize,
      fontWeight: draftTypography.fontWeight,
    }),
    [draftTypography],
  )

  const loadDashboard = async (currentToken: string) => {
    const data = await fetchApi<DashboardResponse>('/api/admin/dashboard', {
      headers: authHeaders(currentToken),
    })
    setDashboard(data)
  }

  const loadArticles = async (currentToken: string, keyword = '') => {
    const params = new URLSearchParams({ page: '1', pageSize: '100' })
    if (keyword.trim()) {
      params.set('q', keyword.trim())
    }
    const data = await fetchApi<AdminArticleListResponse>(`/api/admin/articles?${params.toString()}`, {
      headers: authHeaders(currentToken),
    })
    setArticles(data.list)
  }

  const loadComments = async (currentToken: string, status = '') => {
    const params = new URLSearchParams({ page: '1', pageSize: '100' })
    if (status) {
      params.set('status', status)
    }
    const data = await fetchApi<AdminCommentListResponse>(`/api/admin/comments?${params.toString()}`, {
      headers: authHeaders(currentToken),
    })
    setComments(data.list)
  }

  const loadCategories = async (currentToken: string) => {
    const data = await fetchApi<CategoryItem[]>('/api/admin/categories', {
      headers: authHeaders(currentToken),
    })
    setCategories(data)
  }

  const loadTags = async (currentToken: string) => {
    const data = await fetchApi<TagItem[]>('/api/admin/tags', {
      headers: authHeaders(currentToken),
    })
    setTags(data)
  }

  const bootstrap = async (currentToken: string) => {
    setError(null)
    await Promise.all([
      loadDashboard(currentToken),
      loadArticles(currentToken),
      loadComments(currentToken),
      loadCategories(currentToken),
      loadTags(currentToken),
    ])
  }

  useEffect(() => {
    if (!safeToken) return
    void bootstrap(safeToken).catch((err) => {
      setError(err instanceof Error ? err.message : '后台数据加载失败')
    })
  }, [safeToken])

  const login = async () => {
    try {
      setSaving(true)
      setError(null)
      const data = await fetchApi<LoginResponse>('/api/admin/login', {
        method: 'POST',
        headers: authHeaders(null),
        body: JSON.stringify(loginForm),
      })
      localStorage.setItem(TOKEN_KEY, data.token)
      setToken(data.token)
    } catch (err) {
      setError(err instanceof Error ? err.message : '登录失败')
    } finally {
      setSaving(false)
    }
  }

  const logout = () => {
    localStorage.removeItem(TOKEN_KEY)
    setToken(null)
  }

  const saveArticle = async () => {
    if (!safeToken) return
    try {
      setSaving(true)
      setError(null)
      const path = articleForm.id ? `/api/admin/articles/${articleForm.id}` : '/api/admin/articles'
      const method = articleForm.id ? 'PUT' : 'POST'
      await fetchApi(path, {
        method,
        headers: authHeaders(safeToken),
        body: JSON.stringify(articleForm),
      })
      setArticleForm(emptyArticleForm)
      await Promise.all([loadArticles(safeToken, articleKeyword), loadDashboard(safeToken)])
    } catch (err) {
      setError(err instanceof Error ? err.message : '文章保存失败')
    } finally {
      setSaving(false)
    }
  }

  const deleteArticle = async (id: number) => {
    if (!safeToken) return
    try {
      await fetchApi(`/api/admin/articles/${id}`, {
        method: 'DELETE',
        headers: authHeaders(safeToken),
      })
      await Promise.all([loadArticles(safeToken, articleKeyword), loadDashboard(safeToken)])
    } catch (err) {
      setError(err instanceof Error ? err.message : '文章删除失败')
    }
  }

  const applyArticleToEditor = (article: AdminArticleItem) => {
    setArticleForm({
      id: article.id,
      title: article.title,
      slug: article.slug,
      summary: article.summary,
      content: article.content,
      coverImage: article.coverImage || '',
      categoryId: article.categoryId,
      tagIds: article.tags.map((item) => item.id),
      status: article.status,
      isSticky: article.isSticky,
      allowComment: article.allowComment,
      publishedAt: article.publishedAt,
    })
    window.requestAnimationFrame(() => {
      editorRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' })
      editorRef.current?.focus()
    })
  }

  const generateAIDraft = async () => {
    if (!safeToken) return
    try {
      setGeneratingDraft(true)
      setError(null)
      const payload: AIDraftGenerateRequest = {
        ...aiDraftForm,
        keywords: aiDraftForm.keywords.filter((item) => item.trim()),
        outline: aiDraftForm.outline.filter((item) => item.trim()),
      }
      const data = await fetchApi<AIDraftGenerateResponse>('/api/admin/articles/ai-draft', {
        method: 'POST',
        headers: authHeaders(safeToken),
        body: JSON.stringify(payload),
      })
      applyArticleToEditor(data.article)
      await Promise.all([loadArticles(safeToken, articleKeyword), loadDashboard(safeToken)])
    } catch (err) {
      setError(err instanceof Error ? err.message : 'AI 草稿生成失败')
    } finally {
      setGeneratingDraft(false)
    }
  }

  const reviewComment = async (id: number, status: string) => {
    if (!safeToken) return
    try {
      await fetchApi(`/api/admin/comments/${id}/review`, {
        method: 'PUT',
        headers: authHeaders(safeToken),
        body: JSON.stringify({ status }),
      })
      await Promise.all([loadComments(safeToken, commentStatus), loadDashboard(safeToken)])
    } catch (err) {
      setError(err instanceof Error ? err.message : '评论状态更新失败')
    }
  }

  const saveCategory = async () => {
    if (!safeToken) return
    try {
      const path = categoryForm.id ? `/api/admin/categories/${categoryForm.id}` : '/api/admin/categories'
      const method = categoryForm.id ? 'PUT' : 'POST'
      await fetchApi(path, {
        method,
        headers: authHeaders(safeToken),
        body: JSON.stringify({
          name: categoryForm.name,
          slug: categoryForm.slug,
          description: categoryForm.description || '',
          sort: categoryForm.sort ?? 0,
        }),
      })
      setCategoryForm({})
      await loadCategories(safeToken)
    } catch (err) {
      setError(err instanceof Error ? err.message : '分类保存失败')
    }
  }

  const deleteCategory = async (id: number) => {
    if (!safeToken) return
    try {
      await fetchApi(`/api/admin/categories/${id}`, {
        method: 'DELETE',
        headers: authHeaders(safeToken),
      })
      await loadCategories(safeToken)
    } catch (err) {
      setError(err instanceof Error ? err.message : '分类删除失败')
    }
  }

  const saveTag = async () => {
    if (!safeToken) return
    try {
      const path = tagForm.id ? `/api/admin/tags/${tagForm.id}` : '/api/admin/tags'
      const method = tagForm.id ? 'PUT' : 'POST'
      await fetchApi(path, {
        method,
        headers: authHeaders(safeToken),
        body: JSON.stringify({ name: tagForm.name, slug: tagForm.slug }),
      })
      setTagForm({})
      await loadTags(safeToken)
    } catch (err) {
      setError(err instanceof Error ? err.message : '标签保存失败')
    }
  }

  const deleteTag = async (id: number) => {
    if (!safeToken) return
    try {
      await fetchApi(`/api/admin/tags/${id}`, {
        method: 'DELETE',
        headers: authHeaders(safeToken),
      })
      await loadTags(safeToken)
    } catch (err) {
      setError(err instanceof Error ? err.message : '标签删除失败')
    }
  }

  const resetArticleForm = () => {
    setArticleForm(emptyArticleForm)
  }

  const focusEditor = () => {
    window.requestAnimationFrame(() => editorRef.current?.focus())
  }

  const insertAroundSelection = (prefix: string, suffix = prefix) => {
    const textarea = editorRef.current
    if (!textarea) return

    const start = textarea.selectionStart
    const end = textarea.selectionEnd
    const selected = articleForm.content.slice(start, end)
    const nextContent =
      articleForm.content.slice(0, start) + prefix + selected + suffix + articleForm.content.slice(end)

    setArticleForm((prev) => ({ ...prev, content: nextContent }))
    focusEditor()

    window.requestAnimationFrame(() => {
      textarea.selectionStart = start + prefix.length
      textarea.selectionEnd = end + prefix.length
    })
  }

  const insertBlock = (block: string) => {
    const textarea = editorRef.current
    if (!textarea) return
    const start = textarea.selectionStart
    const nextContent = articleForm.content.slice(0, start) + block + articleForm.content.slice(start)
    setArticleForm((prev) => ({ ...prev, content: nextContent }))
    focusEditor()
  }

  if (!token) {
    return (
      <div className="min-h-screen bg-[radial-gradient(circle_at_top,_#d7f7e8,_#f6faf8_55%,_#edf4f2)] flex items-center justify-center px-4">
        <div className="w-full max-w-md rounded-[28px] bg-white/95 border border-emerald-100 shadow-xl p-8">
          <p className="text-sm uppercase tracking-[0.35em] text-emerald-600 mb-3">Lily Admin</p>
          <h1 className="text-3xl font-black text-slate-900">博客后台</h1>
          <p className="text-sm text-slate-500 mt-3">登录后管理文章、评论、分类标签，并查看访问与阅读统计。</p>
          {error ? <div className="mt-4 rounded-2xl bg-red-50 text-red-600 text-sm px-4 py-3">{error}</div> : null}
          <div className="mt-6 space-y-4">
            <input
              className="w-full rounded-2xl border border-slate-200 px-4 py-3 outline-none focus:border-emerald-400"
              placeholder="用户名"
              value={loginForm.username}
              onChange={(e) => setLoginForm((prev) => ({ ...prev, username: e.target.value }))}
            />
            <input
              className="w-full rounded-2xl border border-slate-200 px-4 py-3 outline-none focus:border-emerald-400"
              placeholder="密码"
              type="password"
              value={loginForm.password}
              onChange={(e) => setLoginForm((prev) => ({ ...prev, password: e.target.value }))}
            />
            <button
              className="w-full rounded-2xl bg-emerald-600 text-white py-3 font-bold hover:opacity-90 disabled:opacity-60"
              onClick={() => void login()}
              disabled={saving}
            >
              {saving ? '登录中...' : '登录后台'}
            </button>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-[#f4f8f6] text-slate-900">
      <div className="max-w-7xl mx-auto px-4 py-8">
        <header className="rounded-[32px] bg-slate-900 text-white p-6 md:p-8 flex flex-col md:flex-row md:items-end md:justify-between gap-6">
          <div>
            <p className="text-xs uppercase tracking-[0.4em] text-emerald-300">Lily Blog Admin</p>
            <h1 className="text-3xl md:text-4xl font-black mt-3">内容与数据总控台</h1>
            <p className="text-sm text-slate-300 mt-3">独立管理页，集中处理文章、评论、分类标签和日常运营数据。</p>
          </div>
          <div className="flex flex-wrap gap-3">
            <a href="/" className="rounded-2xl border border-white/20 px-4 py-2 text-sm hover:bg-white/10">
              返回前台
            </a>
            <button onClick={logout} className="rounded-2xl bg-white text-slate-900 px-4 py-2 text-sm font-bold inline-flex items-center gap-2">
              <LogOut size={16} />
              退出
            </button>
          </div>
        </header>

        {error ? <div className="mt-6 rounded-2xl bg-red-50 text-red-600 text-sm px-4 py-3">{error}</div> : null}

        <div className="mt-6 grid grid-cols-1 lg:grid-cols-[240px_minmax(0,1fr)] gap-6">
          <aside className="rounded-[28px] bg-white border border-emerald-100 shadow-sm p-4 h-fit">
            <div className="space-y-2">
              {[
                ['dashboard', '总览', BarChart3],
                ['articles', '文章管理', FileText],
                ['comments', '评论管理', MessageSquare],
                ['categories', '分类管理', FolderOpen],
                ['tags', '标签管理', Tag],
              ].map(([key, label, Icon]) => {
                const active = tab === key
                const ItemIcon = Icon as typeof BarChart3
                return (
                  <button
                    key={key}
                    onClick={() => setTab(key as TabKey)}
                    className={`w-full flex items-center gap-3 rounded-2xl px-4 py-3 text-sm font-medium transition-colors ${active ? 'bg-emerald-600 text-white' : 'text-slate-600 hover:bg-emerald-50'}`}
                  >
                    <ItemIcon size={18} />
                    {label}
                  </button>
                )
              })}
            </div>
          </aside>

          <div className="space-y-6">
            {tab === 'dashboard' ? (
              <>
                <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                  {[
                    ['今日访客', dashboard?.summary.todayVisitors ?? 0, TrendingUp],
                    ['总访客数', dashboard?.summary.totalVisitors ?? 0, BarChart3],
                    ['文章总阅读', dashboard?.summary.totalArticleViews ?? 0, FileText],
                    ['已发布文章', dashboard?.summary.publishedArticleCount ?? 0, FileText],
                    ['草稿文章', dashboard?.summary.draftArticleCount ?? 0, FileText],
                    ['已撤销评论', dashboard?.summary.revokedCommentCount ?? 0, MessageSquare],
                  ].map(([label, value, Icon]) => {
                    const ItemIcon = Icon as typeof BarChart3
                    return (
                      <div key={String(label)} className="rounded-3xl bg-white border border-emerald-100 p-5 shadow-sm">
                        <div className="w-11 h-11 rounded-2xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
                          <ItemIcon size={20} />
                        </div>
                        <p className="text-sm text-slate-500 mt-4">{label}</p>
                        <p className="text-3xl font-black mt-2">{value}</p>
                      </div>
                    )
                  })}
                </div>

                <Card title="近 7 日访客趋势" subtitle="按唯一访客数统计，便于观察日常访问波动。">
                  <div className="grid grid-cols-7 gap-3 items-end h-56">
                    {(dashboard?.dailyVisitors ?? []).map((item) => (
                      <div key={item.date} className="flex flex-col items-center gap-3">
                        <div className="w-full flex items-end justify-center h-40">
                          <div
                            className="w-full max-w-[44px] rounded-t-2xl bg-gradient-to-t from-emerald-500 to-emerald-300"
                            style={{ height: `${Math.max((item.uniqueVisitors / maxVisitors) * 100, 8)}%` }}
                          />
                        </div>
                        <div className="text-center">
                          <p className="text-xs text-slate-400">{item.date.slice(5)}</p>
                          <p className="text-sm font-bold">{item.uniqueVisitors}</p>
                        </div>
                      </div>
                    ))}
                  </div>
                </Card>

                <Card title="热门文章" subtitle="按累计查看次数排序。">
                  <div className="space-y-3">
                    {(dashboard?.topArticles ?? []).map((article, index) => (
                      <div key={article.id} className="rounded-2xl border border-slate-100 px-4 py-4 flex items-center justify-between">
                        <div>
                          <p className="text-xs text-slate-400">TOP {index + 1}</p>
                          <p className="font-bold text-slate-800 mt-1">{article.title}</p>
                        </div>
                        <div className="text-right">
                          <p className="text-xs text-slate-400">查看次数</p>
                          <p className="text-lg font-black text-emerald-600">{article.viewCount}</p>
                        </div>
                      </div>
                    ))}
                  </div>
                </Card>
              </>
            ) : null}

            {tab === 'articles' ? (
              <>
                <Card title="AI 草稿生成" subtitle="输入主题和提示词后生成 Markdown 草稿，成功后会直接回填到下方编辑器。">
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <input
                      className="rounded-2xl border border-slate-200 px-4 py-3"
                      placeholder="主题，例如：Go 项目中如何接入 AI 草稿生成"
                      value={aiDraftForm.topic}
                      onChange={(e) => setAIDraftForm((prev) => ({ ...prev, topic: e.target.value }))}
                    />
                    <select
                      className="rounded-2xl border border-slate-200 px-4 py-3"
                      value={aiDraftForm.categoryId}
                      onChange={(e) => setAIDraftForm((prev) => ({ ...prev, categoryId: Number(e.target.value) }))}
                    >
                      <option value={0}>选择分类</option>
                      {categories.map((item) => (
                        <option key={item.id} value={item.id}>
                          {item.name}
                        </option>
                      ))}
                    </select>
                    <input
                      className="rounded-2xl border border-slate-200 px-4 py-3"
                      placeholder="写作语气，例如：偏实战、偏总结"
                      value={aiDraftForm.tone}
                      onChange={(e) => setAIDraftForm((prev) => ({ ...prev, tone: e.target.value }))}
                    />
                    <input
                      className="rounded-2xl border border-slate-200 px-4 py-3"
                      placeholder="目标读者，例如：有一定后端基础的开发者"
                      value={aiDraftForm.audience}
                      onChange={(e) => setAIDraftForm((prev) => ({ ...prev, audience: e.target.value }))}
                    />
                    <input
                      className="rounded-2xl border border-slate-200 px-4 py-3 md:col-span-2"
                      placeholder="关键词，使用中文逗号分隔"
                      value={aiDraftForm.keywords.join('，')}
                      onChange={(e) =>
                        setAIDraftForm((prev) => ({
                          ...prev,
                          keywords: e.target.value.split(/[，,]/).map((item) => item.trim()).filter(Boolean),
                        }))
                      }
                    />
                    <textarea
                      className="rounded-2xl border border-slate-200 px-4 py-3 md:col-span-2 min-h-28 resize-none"
                      placeholder="大纲，每行一个要点"
                      value={aiDraftForm.outline.join('\n')}
                      onChange={(e) =>
                        setAIDraftForm((prev) => ({
                          ...prev,
                          outline: e.target.value.split('\n').map((item) => item.trim()).filter(Boolean),
                        }))
                      }
                    />
                    <textarea
                      className="rounded-2xl border border-slate-200 px-4 py-3 md:col-span-2 min-h-24 resize-none"
                      placeholder="摘要提示，例如：强调这是一个半自动工作流"
                      value={aiDraftForm.summaryHint}
                      onChange={(e) => setAIDraftForm((prev) => ({ ...prev, summaryHint: e.target.value }))}
                    />
                    <input
                      className="rounded-2xl border border-slate-200 px-4 py-3 md:col-span-2"
                      placeholder="封面图 URL（可选）"
                      value={aiDraftForm.coverImage}
                      onChange={(e) => setAIDraftForm((prev) => ({ ...prev, coverImage: e.target.value }))}
                    />
                  </div>

                  <div className="mt-4 flex flex-wrap gap-2">
                    {tags.map((item) => {
                      const active = aiDraftForm.tagIds.includes(item.id)
                      return (
                        <button
                          key={item.id}
                          className={`rounded-full px-3 py-1 text-sm transition-colors ${active ? 'bg-emerald-600 text-white' : 'bg-emerald-50 text-emerald-700'}`}
                          onClick={() =>
                            setAIDraftForm((prev) => ({
                              ...prev,
                              tagIds: active ? prev.tagIds.filter((id) => id !== item.id) : [...prev.tagIds, item.id],
                            }))
                          }
                        >
                          #{item.name}
                        </button>
                      )
                    })}
                  </div>

                  <div className="mt-5 flex flex-wrap items-center gap-3">
                    <label className="flex items-center gap-2 text-sm text-slate-600">
                      <input
                        type="checkbox"
                        checked={Boolean(aiDraftForm.allowComment)}
                        onChange={(e) => setAIDraftForm((prev) => ({ ...prev, allowComment: e.target.checked }))}
                      />
                      生成的草稿默认允许评论
                    </label>
                    <button
                      className="rounded-2xl bg-slate-900 text-white px-5 py-3 font-bold disabled:opacity-60"
                      onClick={() => void generateAIDraft()}
                      disabled={generatingDraft || !aiDraftForm.topic.trim() || !aiDraftForm.categoryId}
                    >
                      {generatingDraft ? '生成中...' : '生成 AI 草稿'}
                    </button>
                  </div>
                </Card>
                <Card title="文章编辑器" subtitle="支持新增、编辑、置顶、评论开关与标签绑定。">
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <input className="rounded-2xl border border-slate-200 px-4 py-3" placeholder="标题" value={articleForm.title} onChange={(e) => setArticleForm((prev) => ({ ...prev, title: e.target.value }))} />
                    <input className="rounded-2xl border border-slate-200 px-4 py-3" placeholder="Slug" value={articleForm.slug} onChange={(e) => setArticleForm((prev) => ({ ...prev, slug: e.target.value }))} />
                    <input className="rounded-2xl border border-slate-200 px-4 py-3 md:col-span-2" placeholder="摘要" value={articleForm.summary} onChange={(e) => setArticleForm((prev) => ({ ...prev, summary: e.target.value }))} />
                    <input className="rounded-2xl border border-slate-200 px-4 py-3 md:col-span-2" placeholder="封面图 URL" value={articleForm.coverImage} onChange={(e) => setArticleForm((prev) => ({ ...prev, coverImage: e.target.value }))} />
                    <select className="rounded-2xl border border-slate-200 px-4 py-3" value={articleForm.categoryId} onChange={(e) => setArticleForm((prev) => ({ ...prev, categoryId: Number(e.target.value) }))}>
                      <option value={0}>选择分类</option>
                      {categories.map((item) => (
                        <option key={item.id} value={item.id}>
                          {item.name}
                        </option>
                      ))}
                    </select>
                    <input className="rounded-2xl border border-slate-200 px-4 py-3" type="datetime-local" value={articleForm.publishedAt ? articleForm.publishedAt.slice(0, 16) : ''} onChange={(e) => setArticleForm((prev) => ({ ...prev, publishedAt: e.target.value }))} />
                    <select className="rounded-2xl border border-slate-200 px-4 py-3" value={articleForm.status} onChange={(e) => setArticleForm((prev) => ({ ...prev, status: e.target.value }))}>
                      <option value="draft">草稿</option>
                      <option value="published">已发布</option>
                      <option value="private">私密</option>
                    </select>
                    <div className="flex items-center gap-6 rounded-2xl border border-slate-200 px-4 py-3">
                      <label className="flex items-center gap-2 text-sm">
                        <input type="checkbox" checked={articleForm.isSticky} onChange={(e) => setArticleForm((prev) => ({ ...prev, isSticky: e.target.checked }))} />
                        置顶
                      </label>
                      <label className="flex items-center gap-2 text-sm">
                        <input type="checkbox" checked={articleForm.allowComment} onChange={(e) => setArticleForm((prev) => ({ ...prev, allowComment: e.target.checked }))} />
                        允许评论
                      </label>
                    </div>
                  </div>

                  <div className="mt-5 rounded-3xl border border-emerald-100 bg-emerald-50/50 p-4 space-y-4">
                    <div className="flex flex-wrap items-center gap-3">
                      <div className="inline-flex rounded-2xl bg-white border border-emerald-100 p-1">
                        {[
                          ['edit', '仅编辑', PencilLine],
                          ['preview', '仅预览', Eye],
                          ['split', '分栏', Type],
                        ].map(([mode, label, Icon]) => {
                          const ItemIcon = Icon as typeof Eye
                          const active = editorMode === mode
                          return (
                            <button
                              key={mode}
                              onClick={() => setEditorMode(mode as EditorMode)}
                              className={`inline-flex items-center gap-2 rounded-xl px-3 py-2 text-sm ${active ? 'bg-emerald-600 text-white' : 'text-slate-600 hover:bg-emerald-50'}`}
                            >
                              <ItemIcon size={16} />
                              {label}
                            </button>
                          )
                        })}
                      </div>

                      <div className="flex flex-wrap gap-2">
                        <button className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm" onClick={() => insertAroundSelection('**')}>
                          加粗
                        </button>
                        <button className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm" onClick={() => insertAroundSelection('*')}>
                          斜体
                        </button>
                        <button className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm" onClick={() => insertBlock('## 标题\n')}>
                          二级标题
                        </button>
                        <button className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm" onClick={() => insertBlock('- 列表项\n')}>
                          列表
                        </button>
                        <button className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm" onClick={() => insertBlock('> 引用内容\n')}>
                          引用
                        </button>
                        <button className="rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm" onClick={() => insertBlock('```ts\n代码块\n```\n')}>
                          代码块
                        </button>
                      </div>
                    </div>

                    <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                      <label className="text-sm text-slate-600">
                        <span className="block mb-2 font-medium">后续输入字体</span>
                        <select
                          className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3"
                          value={draftTypography.fontFamily}
                          onChange={(e) => setDraftTypography((prev) => ({ ...prev, fontFamily: e.target.value }))}
                        >
                          {typographyOptions.families.map((item) => (
                            <option key={item.value} value={item.value}>
                              {item.label}
                            </option>
                          ))}
                        </select>
                      </label>
                      <label className="text-sm text-slate-600">
                        <span className="block mb-2 font-medium">后续输入字号</span>
                        <select
                          className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3"
                          value={draftTypography.fontSize}
                          onChange={(e) => setDraftTypography((prev) => ({ ...prev, fontSize: e.target.value }))}
                        >
                          {typographyOptions.sizes.map((item) => (
                            <option key={item.value} value={item.value}>
                              {item.label}
                            </option>
                          ))}
                        </select>
                      </label>
                      <label className="text-sm text-slate-600">
                        <span className="block mb-2 font-medium">后续输入字重</span>
                        <select
                          className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3"
                          value={draftTypography.fontWeight}
                          onChange={(e) => setDraftTypography((prev) => ({ ...prev, fontWeight: e.target.value }))}
                        >
                          {typographyOptions.weights.map((item) => (
                            <option key={item.value} value={item.value}>
                              {item.label}
                            </option>
                          ))}
                        </select>
                      </label>
                    </div>

                    <p className="text-xs text-slate-500">
                      提示：这里的字体、字号、粗细会作用于你接下来在编辑器里输入的文字和右侧预览效果，适合草稿排版预演；文章正文仍然按 Markdown 内容保存。
                    </p>
                  </div>

                  <div className={`mt-5 grid gap-4 ${editorMode === 'split' ? 'lg:grid-cols-2' : 'grid-cols-1'}`}>
                    {editorMode !== 'preview' ? (
                      <div className="space-y-3">
                        <div className="flex items-center justify-between">
                          <h3 className="font-bold text-slate-800">Markdown 编辑区</h3>
                          <span className="text-xs text-slate-400">{articleForm.content.length} 字符</span>
                        </div>
                        <textarea
                          ref={editorRef}
                          className="w-full rounded-3xl border border-slate-200 px-4 py-4 min-h-[420px] bg-white outline-none"
                          placeholder="正文内容（支持 Markdown）"
                          value={articleForm.content}
                          onChange={(e) => setArticleForm((prev) => ({ ...prev, content: e.target.value }))}
                          style={draftPreviewStyle}
                        />
                      </div>
                    ) : null}

                    {editorMode !== 'edit' ? (
                      <div className="space-y-4">
                        <div className="flex items-center justify-between">
                          <h3 className="font-bold text-slate-800">草稿预览</h3>
                          <span className="text-xs text-slate-400">封面 + 摘要 + Markdown</span>
                        </div>

                        <div className="overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-sm">
                          {articleForm.coverImage ? (
                            <img src={articleForm.coverImage} alt={previewTitle} className="h-56 w-full object-cover" />
                          ) : (
                            <div className="h-56 bg-gradient-to-br from-emerald-100 via-emerald-50 to-white flex items-center justify-center text-slate-400 text-sm">
                              封面预览区域
                            </div>
                          )}

                          <div className="p-6">
                            <h4 className="text-3xl font-black text-slate-900">{previewTitle}</h4>
                            <p className="mt-3 text-slate-500 leading-7">{previewSummary}</p>

                            <div className="mt-4 flex flex-wrap gap-2 text-xs text-slate-500">
                              <span className="rounded-full bg-emerald-50 px-3 py-1">{categories.find((item) => item.id === articleForm.categoryId)?.name || '未分类'}</span>
                              <span className="rounded-full bg-slate-100 px-3 py-1">{articleForm.status === 'published' ? '已发布' : articleForm.status === 'private' ? '私密' : '草稿'}</span>
                              {articleForm.isSticky ? <span className="rounded-full bg-amber-50 px-3 py-1 text-amber-700">置顶</span> : null}
                            </div>

                            <div className="mt-6 flex flex-wrap gap-2">
                              {tags
                                .filter((item) => articleForm.tagIds.includes(item.id))
                                .map((item) => (
                                  <span key={item.id} className="rounded-full bg-emerald-50 px-3 py-1 text-sm text-emerald-700">
                                    #{item.name}
                                  </span>
                                ))}
                            </div>

                            <article
                              className="prose prose-slate max-w-none mt-8"
                              style={draftPreviewStyle}
                            >
                              <ReactMarkdown>{previewContent}</ReactMarkdown>
                            </article>
                          </div>
                        </div>
                      </div>
                    ) : null}
                  </div>

                  <div className="mt-5 flex flex-wrap gap-3">
                    <button className="rounded-2xl bg-emerald-600 text-white px-5 py-3 font-bold" onClick={() => void saveArticle()}>
                      {articleForm.id ? '更新文章' : '创建文章'}
                    </button>
                    <button className="rounded-2xl border border-slate-200 px-5 py-3" onClick={resetArticleForm}>
                      清空表单
                    </button>
                  </div>
                </Card>

                <Card title="文章列表" subtitle="支持按关键词筛选并快速回填到编辑器。">
                  <div className="flex gap-3 mb-4">
                    <div className="flex-1 flex items-center gap-3 rounded-2xl border border-slate-200 px-4">
                      <Search size={18} className="text-slate-400" />
                      <input className="w-full py-3 outline-none" placeholder="搜索标题、摘要或正文" value={articleKeyword} onChange={(e) => setArticleKeyword(e.target.value)} />
                    </div>
                    <button className="rounded-2xl bg-slate-900 text-white px-5 py-3" onClick={() => safeToken && void loadArticles(safeToken, articleKeyword)}>
                      查询
                    </button>
                  </div>
                  <div className="space-y-3">
                    {articles.map((article) => (
                      <div key={article.id} className="rounded-2xl border border-slate-100 px-4 py-4 flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
                        <div>
                          <p className="font-bold text-slate-800">{article.title}</p>
                          <p className="text-sm text-slate-500 mt-1">{article.category} · {article.status} · 阅读 {article.wordCount} 字</p>
                        </div>
                        <div className="flex gap-2">
                          <button
                            className="rounded-xl border border-slate-200 px-4 py-2 text-sm"
                            onClick={() => applyArticleToEditor(article)}
                          >
                            编辑
                          </button>
                          <button className="rounded-xl border border-red-200 text-red-500 px-4 py-2 text-sm" onClick={() => void deleteArticle(article.id)}>
                            删除
                          </button>
                        </div>
                      </div>
                    ))}
                  </div>
                </Card>
              </>
            ) : null}

            {tab === 'comments' ? (
              <Card title="评论管理" subtitle="新评论默认直接显示，这里只保留已评论和撤销两种状态切换。">
                <div className="flex flex-wrap gap-2 mb-4">
                  {[
                    ['', '全部'],
                    ['approved', '已评论'],
                    ['revoked', '已撤销'],
                  ].map(([value, label]) => (
                    <button key={value || 'all'} onClick={() => { setCommentStatus(value); if (safeToken) void loadComments(safeToken, value) }} className={`rounded-full px-4 py-2 text-sm ${commentStatus === value ? 'bg-emerald-600 text-white' : 'bg-emerald-50 text-emerald-700'}`}>
                      {label}
                    </button>
                  ))}
                </div>
                <div className="space-y-4">
                  {comments.map((comment) => (
                    <div key={comment.id} className="rounded-2xl border border-slate-100 p-4">
                      <div className="flex flex-col lg:flex-row lg:items-start lg:justify-between gap-3">
                        <div>
                          <p className="font-bold text-slate-800">
                            {comment.nickname}
                            <span className="text-xs text-slate-400 ml-2">{comment.createdAt}</span>
                          </p>
                          <p className="text-sm text-slate-500 mt-1">文章：{comment.articleTitle || `#${comment.articleId}`} · 状态：{comment.status === 'revoked' ? '已撤销' : '已评论'}</p>
                          <p className="text-sm text-slate-600 mt-3 leading-7">{comment.content}</p>
                        </div>
                        <div className="flex gap-2 shrink-0">
                          <button className="rounded-xl bg-emerald-600 text-white px-4 py-2 text-sm" onClick={() => void reviewComment(comment.id, 'approved')}>
                            已评论
                          </button>
                          <button className="rounded-xl bg-red-500 text-white px-4 py-2 text-sm" onClick={() => void reviewComment(comment.id, 'revoked')}>
                            撤销
                          </button>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </Card>
            ) : null}

            {tab === 'categories' ? (
              <Card title="分类管理" subtitle="支持新增、编辑与删除。已被文章使用的分类不可直接删除。">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-5">
                  <input className="rounded-2xl border border-slate-200 px-4 py-3" placeholder="分类名称" value={categoryForm.name ?? ''} onChange={(e) => setCategoryForm((prev) => ({ ...prev, name: e.target.value }))} />
                  <input className="rounded-2xl border border-slate-200 px-4 py-3" placeholder="分类 slug" value={categoryForm.slug ?? ''} onChange={(e) => setCategoryForm((prev) => ({ ...prev, slug: e.target.value }))} />
                  <input className="rounded-2xl border border-slate-200 px-4 py-3 md:col-span-2" placeholder="描述" value={categoryForm.description ?? ''} onChange={(e) => setCategoryForm((prev) => ({ ...prev, description: e.target.value }))} />
                </div>
                <div className="flex gap-3 mb-6">
                  <button className="rounded-2xl bg-emerald-600 text-white px-5 py-3 font-bold inline-flex items-center gap-2" onClick={() => void saveCategory()}>
                    <Plus size={16} />
                    {categoryForm.id ? '更新分类' : '新增分类'}
                  </button>
                  <button className="rounded-2xl border border-slate-200 px-5 py-3" onClick={() => setCategoryForm({})}>
                    清空
                  </button>
                </div>
                <div className="space-y-3">
                  {categories.map((item) => (
                    <div key={item.id} className="rounded-2xl border border-slate-100 p-4 flex flex-col md:flex-row md:items-center md:justify-between gap-3">
                      <div>
                        <p className="font-bold text-slate-800">{item.name}</p>
                        <p className="text-sm text-slate-500 mt-1">{item.slug} · {item.articleCount ?? 0} 篇文章</p>
                      </div>
                      <div className="flex gap-2">
                        <button className="rounded-xl border border-slate-200 px-4 py-2 text-sm" onClick={() => setCategoryForm(item)}>
                          编辑
                        </button>
                        <button className="rounded-xl border border-red-200 text-red-500 px-4 py-2 text-sm" onClick={() => void deleteCategory(item.id)}>
                          删除
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </Card>
            ) : null}

            {tab === 'tags' ? (
              <Card title="标签管理" subtitle="标签已被文章使用时不能直接删除，避免破坏文章归类。">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-5">
                  <input className="rounded-2xl border border-slate-200 px-4 py-3" placeholder="标签名称" value={tagForm.name ?? ''} onChange={(e) => setTagForm((prev) => ({ ...prev, name: e.target.value }))} />
                  <input className="rounded-2xl border border-slate-200 px-4 py-3" placeholder="标签 slug" value={tagForm.slug ?? ''} onChange={(e) => setTagForm((prev) => ({ ...prev, slug: e.target.value }))} />
                </div>
                <div className="flex gap-3 mb-6">
                  <button className="rounded-2xl bg-emerald-600 text-white px-5 py-3 font-bold inline-flex items-center gap-2" onClick={() => void saveTag()}>
                    <Plus size={16} />
                    {tagForm.id ? '更新标签' : '新增标签'}
                  </button>
                  <button className="rounded-2xl border border-slate-200 px-5 py-3" onClick={() => setTagForm({})}>
                    清空
                  </button>
                </div>
                <div className="space-y-3">
                  {tags.map((item) => (
                    <div key={item.id} className="rounded-2xl border border-slate-100 p-4 flex flex-col md:flex-row md:items-center md:justify-between gap-3">
                      <div>
                        <p className="font-bold text-slate-800">#{item.name}</p>
                        <p className="text-sm text-slate-500 mt-1">{item.slug} · {item.articleCount ?? 0} 篇文章</p>
                      </div>
                      <div className="flex gap-2">
                        <button className="rounded-xl border border-slate-200 px-4 py-2 text-sm" onClick={() => setTagForm(item)}>
                          编辑
                        </button>
                        <button className="rounded-xl border border-red-200 text-red-500 px-4 py-2 text-sm" onClick={() => void deleteTag(item.id)}>
                          删除
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </Card>
            ) : null}
          </div>
        </div>
      </div>
    </div>
  )
}
