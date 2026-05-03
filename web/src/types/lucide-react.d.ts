declare module 'lucide-react' {
  import type { FC, SVGProps } from 'react'

  export interface LucideProps extends SVGProps<SVGSVGElement> {
    size?: string | number
    strokeWidth?: string | number
    absoluteStrokeWidth?: boolean
  }

  export type LucideIcon = FC<LucideProps>

  export const AlertCircle: LucideIcon
  export const AlertTriangle: LucideIcon
  export const ArrowLeftRight: LucideIcon
  export const ArrowRight: LucideIcon
  export const ArrowRightLeft: LucideIcon
  export const BarChart3: LucideIcon
  export const CheckCircle2: LucideIcon
  export const ChevronDown: LucideIcon
  export const ChevronRight: LucideIcon
  export const ClipboardCopy: LucideIcon
  export const ClipboardList: LucideIcon
  export const Clock3: LucideIcon
  export const Copy: LucideIcon
  export const CreditCard: LucideIcon
  export const FileClock: LucideIcon
  export const Landmark: LucideIcon
  export const LayoutDashboard: LucideIcon
  export const Loader2: LucideIcon
  export const LockKeyhole: LucideIcon
  export const LogIn: LucideIcon
  export const LogOut: LucideIcon
  export const Pencil: LucideIcon
  export const Plus: LucideIcon
  export const Power: LucideIcon
  export const ReceiptText: LucideIcon
  export const RefreshCw: LucideIcon
  export const Save: LucideIcon
  export const Search: LucideIcon
  export const Send: LucideIcon
  export const Settings2: LucideIcon
  export const ShieldAlert: LucideIcon
  export const ShieldCheck: LucideIcon
  export const Trash2: LucideIcon
  export const User: LucideIcon
  export const UserPlus: LucideIcon
  export const UsersRound: LucideIcon
  export const WalletCards: LucideIcon
  export const X: LucideIcon
}
