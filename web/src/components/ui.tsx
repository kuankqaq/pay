import { AlertCircle, CheckCircle2, Loader2, LucideIcon, Search } from 'lucide-react'
import { ButtonHTMLAttributes, ReactNode } from 'react'

type ButtonTone = 'primary' | 'secondary' | 'danger' | 'ghost'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  tone?: ButtonTone
  icon?: LucideIcon
  loading?: boolean
}

export function Button({ tone = 'secondary', icon: Icon, loading, children, className = '', disabled, ...props }: ButtonProps) {
  return (
    <button className={`btn btn-${tone} ${className}`} disabled={disabled || loading} {...props}>
      {loading ? <Loader2 className="icon spin" /> : Icon ? <Icon className="icon" /> : null}
      <span>{children}</span>
    </button>
  )
}

export function PageHeader({ title, description, action }: { title: string; description?: string; action?: ReactNode }) {
  return (
    <div className="page-header">
      <div>
        <h1>{title}</h1>
        {description && <p>{description}</p>}
      </div>
      {action && <div className="page-header-action">{action}</div>}
    </div>
  )
}

export function Panel({ title, description, children, action, className = '' }: {
  title?: string
  description?: string
  children: ReactNode
  action?: ReactNode
  className?: string
}) {
  return (
    <section className={`panel ${className}`}>
      {(title || description || action) && (
        <div className="panel-header">
          <div>
            {title && <h2>{title}</h2>}
            {description && <p>{description}</p>}
          </div>
          {action}
        </div>
      )}
      {children}
    </section>
  )
}

export function StatusBadge({ label, tone = 'neutral' }: { label: string; tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info' }) {
  return <span className={`badge badge-${tone}`}>{label}</span>
}

export function EmptyState({ title = '暂无数据', description, action }: { title?: string; description?: string; action?: ReactNode }) {
  return (
    <div className="empty-state">
      <Search className="empty-icon" />
      <strong>{title}</strong>
      {description && <p>{description}</p>}
      {action}
    </div>
  )
}

export function ErrorNotice({ message }: { message: string }) {
  return (
    <div className="notice notice-danger">
      <AlertCircle className="icon" />
      <span>{message}</span>
    </div>
  )
}

export function SuccessNotice({ message }: { message: string }) {
  return (
    <div className="notice notice-success">
      <CheckCircle2 className="icon" />
      <span>{message}</span>
    </div>
  )
}

export function LoadingBlock({ label = '正在加载...' }: { label?: string }) {
  return (
    <div className="loading-block">
      <Loader2 className="icon spin" />
      <span>{label}</span>
    </div>
  )
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="field">
      <span>{label}</span>
      {children}
    </label>
  )
}

export function Pagination({ page, total, size, onPageChange }: {
  page: number
  total: number
  size: number
  onPageChange: (page: number) => void
}) {
  const pages = Math.max(1, Math.ceil(total / size))
  return (
    <div className="pagination">
      <Button type="button" onClick={() => onPageChange(page - 1)} disabled={page <= 1}>上一页</Button>
      <span>第 {page} / {pages} 页，共 {total.toLocaleString('zh-CN')} 条</span>
      <Button type="button" onClick={() => onPageChange(page + 1)} disabled={page >= pages}>下一页</Button>
    </div>
  )
}

export function AuthShell({ eyebrow, title, description, children, footer }: {
  eyebrow: string
  title: string
  description: string
  children: ReactNode
  footer?: ReactNode
}) {
  return (
    <main className="auth-page">
      <section className="auth-card">
        <div className="brand-mark">PP</div>
        <p className="eyebrow">{eyebrow}</p>
        <h1>{title}</h1>
        <p className="auth-description">{description}</p>
        {children}
        {footer && <div className="auth-footer">{footer}</div>}
      </section>
    </main>
  )
}
