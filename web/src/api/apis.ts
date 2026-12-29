// The APIs of the instance, `main` and the named ones, each with its versions.
import { addressOf } from './address'
import { getJson, sendJson } from './http'

export const MAIN_API = 'main'

export const OPERATIONS = ['read', 'create', 'update', 'delete'] as const

export type Operation = (typeof OPERATIONS)[number]

// `name` is the name the API gives, `field` and `table` the real ones.
export interface VersionField {
    name: string
    field: string
}

export interface VersionTable {
    name: string
    table: string
    allows: Operation[]
    fields: VersionField[]
}

export interface VersionContent {
    on: boolean
    deprecated: boolean
    tables: VersionTable[]
}

export interface ApiVersion {
    name: string
    on: boolean
    tables: VersionTable[]
    last_used_at: string | null
    deprecated_at: string | null
}

export interface Api {
    name: string
    current: string
    current_used_at: string | null
    // What the current version serves; for `main`, the tables whose API is on, all their fields.
    tables: VersionTable[]
    // The frozen ones, by number.
    versions: ApiVersion[]
}

export interface ApiList {
    // The version of the schema a change is made from.
    version: number
    // `main` first, then by name.
    apis: Api[]
}

export type Retirement = 'deprecate' | 'delete'

const root = (api: string) => (api === MAIN_API ? '' : `/${api}`)

// Without `version`, the address following the current one.
export const apiAddress = (api: string, version = '') =>
    addressOf(`${root(api)}/api${version && `/${version}`}`)

// What is copied: the address another program reaches it at.
export const wholeUrl = (address: string) => `${window.location.origin}${address}`

export const socketUrl = (api: string, version: string) => {
    const origin = window.location.origin.replace(/^http/, 'ws')
    return `${origin}${addressOf(`${root(api)}/ws`)}?version=${version}`
}

export const nextVersion = (current: string) => `v${Number(current.slice(1)) + 1}`

const apiUrl = (api: string) => `/api/apis/${encodeURIComponent(api)}`

const versionUrl = (api: string, name: string) =>
    `${apiUrl(api)}/versions/${encodeURIComponent(name)}`

interface Changed {
    version: number
}

export const getApis = (signal?: AbortSignal): Promise<ApiList> => getJson('/api/apis', signal)

export const createApi = (version: number, name: string, tables: VersionTable[]) =>
    sendJson<Changed & { name: string }>('POST', '/api/apis', { version, name, tables })

// What `main` allows on each table given, by its real name; a table left out stays as it is.
export const replaceAllowed = (version: number, allows: Record<string, Operation[]>) =>
    sendJson<Changed>('PUT', apiUrl(MAIN_API), { version, allows })

export const renameApi = (api: string, version: number, name: string) =>
    sendJson<Changed>('PUT', `${apiUrl(api)}/name`, { version, name })

// What the current version of a named API serves.
export const replaceApi = (api: string, version: number, tables: VersionTable[]) =>
    sendJson<Changed>('PUT', apiUrl(api), { version, tables })

export const removeApi = (api: string, version: number) =>
    sendJson<Changed>('DELETE', `${apiUrl(api)}?version=${version}`)

// Freezes the current version: `name` is its name, `current` that of the next.
export const freezeVersion = (api: string, version: number) =>
    sendJson<Changed & { name: string; current: string }>('POST', `${apiUrl(api)}/versions`, {
        version
    })

export const replaceVersion = (
    api: string,
    name: string,
    version: number,
    { on, deprecated, tables }: VersionContent
) => sendJson<Changed>('PUT', versionUrl(api, name), { version, on, deprecated, tables })

export const removeVersion = (api: string, name: string, version: number) =>
    sendJson<Changed>('DELETE', `${versionUrl(api, name)}?version=${version}`)

// Retires every frozen version before `keep`: `versions` are their names.
export const retireVersions = (api: string, version: number, keep: string, how: Retirement) =>
    sendJson<Changed & { versions: string[] }>('POST', `${apiUrl(api)}/versions/retire`, {
        version,
        keep,
        how
    })
