// Who may call a function, as it is chosen and saved.
import type { Problem } from '@/api/problems'
import type { FunctionAccess, FunctionDescription } from '@/api/schema'
import { t } from '@/i18n/text'
import { holdsRole } from './roleRights'

// From the narrowest to the widest, each one holding those before it.
export const CALLERS = ['admin', 'roles', 'users', 'anyone'] as const

export type Caller = (typeof CALLERS)[number]

export interface FunctionDraft {
    name: string
    caller: Caller
    // Kept while another caller is chosen.
    roles: string[]
    saved: FunctionAccess
    missing: boolean
}

export const callerOf = ({ public: open, users, roles }: FunctionAccess): Caller => {
    if (open) return 'anyone'
    if (users) return 'users'
    return roles.length > 0 ? 'roles' : 'admin'
}

export const accessOf = (caller: Caller, roles: string[]): FunctionAccess => ({
    public: caller === 'anyone',
    users: caller === 'users',
    roles: caller === 'roles' ? roles : []
})

export const functionDraft = (name: string, found: FunctionDescription): FunctionDraft => ({
    name,
    caller: callerOf(found),
    roles: [...found.roles],
    saved: { public: found.public, users: found.users, roles: found.roles },
    missing: found.missing ?? false
})

export const lacksRole = ({ caller, roles }: FunctionDraft): boolean =>
    caller === 'roles' && roles.length === 0

export const functionFingerprint = ({ caller, roles }: FunctionDraft): string =>
    JSON.stringify([caller, [...accessOf(caller, roles).roles].sort((a, b) => a.localeCompare(b))])

export const withdrawnCallers = (before: FunctionAccess, after: FunctionAccess): string[] => {
    const was = callerOf(before)
    const now = callerOf(after)
    if (was === 'roles') {
        if (CALLERS.indexOf(now) > CALLERS.indexOf(was)) return []
        return before.roles
            .filter((name) => !holdsRole(after.roles, name))
            .map((name) => t('review.withdrawnRole', { name }))
    }
    if (CALLERS.indexOf(now) >= CALLERS.indexOf(was)) return []
    const visitors = was === 'anyone' ? [t('review.withdrawnVisitors')] : []
    if (now === 'users') return visitors
    const users = now === 'roles' ? 'review.withdrawnUnlisted' : 'review.withdrawnUsers'
    return [...visitors, t(users)]
}

export const callerBadge = (caller: Caller): { text: string; tone: string } => {
    const badges = {
        admin: { text: t('channels.badgeAdmin'), tone: 'badge-ghost' },
        roles: { text: t('channels.badgeRoles'), tone: 'badge-info' },
        users: { text: t('channels.badgeUsers'), tone: 'badge-info' },
        anyone: { text: t('channels.badgeAnyone'), tone: 'badge-success' }
    }
    return badges[caller]
}

export interface FunctionPlaced {
    roles: Map<string, Problem[]>
    other: Problem[]
}

export const nothingPlacedOnFunction = (): FunctionPlaced => ({ roles: new Map(), other: [] })

export const placeFunctionProblems = (
    problems: Problem[],
    { caller, roles }: FunctionDraft
): FunctionPlaced => {
    const placed = nothingPlacedOnFunction()
    for (const problem of problems) {
        const [, role = ''] = /^roles\.(.+)$/s.exec(problem.path) ?? []
        if (caller === 'roles' && roles.includes(role)) {
            placed.roles.set(role, [...(placed.roles.get(role) ?? []), problem])
        } else placed.other.push(problem)
    }
    return placed
}
