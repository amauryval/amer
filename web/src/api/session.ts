import { getJson } from './http'

export interface Session {
    logged_in: boolean
    authorized: boolean
    roles?: string[]
    user?: { provider: string; id: string }
    profile?: { username?: string; name?: string; email?: string }
}

export const LOGOUT_URL = '/api/auth/logout'

export const loginUrl = (returnTo: string): string =>
    `/api/auth/login?return_to=${encodeURIComponent(returnTo)}`

export const getSession = (): Promise<Session> => getJson('/api/auth/session')

export const displayName = ({ profile, user }: Session): string =>
    profile?.name || profile?.username || profile?.email || user?.id || ''

export const isSimulated = ({ user }: Session): boolean => user?.provider === 'demo'
