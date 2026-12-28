import type { RoleRight } from '@/api/schema'
import { t } from '@/i18n/text'

export const rightOptions = (): { value: RoleRight; label: string }[] => [
    { value: 'read', label: t('channels.rightRead') },
    { value: 'write', label: t('channels.rightWrite') }
]

export const rightOf = (value: string): RoleRight => (value === 'write' ? 'write' : 'read')

export const holdsRole = (names: string[], name: string): boolean =>
    names.some((other) => other.toLowerCase() === name.toLowerCase())

// The names offered: each one already named elsewhere, once, unless the list holds it.
export const roleSuggestions = (named: string[], taken: string[]): string[] => {
    const found: string[] = []
    for (const name of named) {
        if (!holdsRole([...taken, ...found], name)) found.push(name)
    }
    return found.sort((a, b) => a.localeCompare(b))
}
