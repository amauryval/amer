import type { RoleRight } from '@/api/schema'
import { t } from '@/i18n/text'

export const rightOptions = (): { value: RoleRight; label: string }[] => [
    { value: 'read', label: t('channels.rightRead') },
    { value: 'write', label: t('channels.rightWrite') }
]

export const rightOf = (value: string): RoleRight => (value === 'write' ? 'write' : 'read')

export const holdsRole = (names: string[], name: string): boolean =>
    names.some((other) => other.toLowerCase() === name.toLowerCase())
