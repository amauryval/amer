import { addressOf } from './address'
import { getJson } from './http'

export interface Session {
    logged_in: boolean
    authorized: boolean
    roles?: string[]
    user?: { provider: string; id: string }
    profile?: { username?: string; name?: string; email?: string }
}

export const LOGOUT_URL = addressOf('/api/auth/logout')

// `returnTo` is an address of the router, which holds the prefix already.
export const loginUrl = (returnTo: string): string =>
    addressOf(`/api/auth/login?return_to=${encodeURIComponent(returnTo)}`)

export const getSession = (): Promise<Session> => getJson('/api/auth/session')

export const displayName = ({ profile, user }: Session): string =>
    profile?.name || profile?.username || profile?.email || user?.id || ''

export const isSimulated = ({ user }: Session): boolean => user?.provider === 'demo'
