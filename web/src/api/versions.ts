import { addressOf } from './address'
import { getJson, sendJson } from './http'

// `name` is the name the version gives, `field` and `table` the real ones.
export interface VersionField {
    name: string
    field: string
}

export interface VersionTable {
    name: string
    table: string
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

export type Retirement = 'deprecate' | 'delete'

export interface VersionList {
    // The version of the schema a change is made from.
    version: number
    // The name of the one following the tables.
    current: string
    current_used_at: string | null
    // The frozen ones, by number.
    versions: ApiVersion[]
}

export const versionAddress = (name: string) => addressOf(`/api/${name}`)

// What is copied: the address another program reaches it at.
export const versionUrl = (name: string) => `${window.location.origin}${versionAddress(name)}`

export const nextVersion = (current: string) => `v${Number(current.slice(1)) + 1}`

const adminUrl = (name: string) => `/api/versions/${encodeURIComponent(name)}`

export const getVersions = (signal?: AbortSignal): Promise<VersionList> =>
    getJson('/api/versions', signal)

// Freezes the current one: `name` is its name, `current` that of the next.
export const freezeVersion = (version: number) =>
    sendJson<{ name: string; current: string; version: number }>('POST', '/api/versions', {
        version
    })

export const replaceVersion = (
    name: string,
    version: number,
    { on, deprecated, tables }: VersionContent
) => sendJson<{ version: number }>('PUT', adminUrl(name), { version, on, deprecated, tables })

export const removeVersion = (name: string, version: number) =>
    sendJson<{ version: number }>('DELETE', `${adminUrl(name)}?version=${version}`)

// Retires every frozen version before `keep`: `versions` are their names.
export const retireVersions = (version: number, keep: string, how: Retirement) =>
    sendJson<{ version: number; versions: string[] }>('POST', '/api/versions/retire', {
        version,
        keep,
        how
    })
