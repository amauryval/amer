import type { VueWrapper } from '@vue/test-utils'
import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, vi } from 'vitest'
import type { ApiVersion, VersionField, VersionList, VersionTable } from '@/api/versions'
import { jsonResponse } from '@/test/fixtures'
import {
    type Asked,
    byLabel,
    makeSchema,
    makeTable,
    openPage,
    readsOf,
    serveSchema
} from '@/test/server'

export const aSchema = () =>
    makeSchema({
        items: makeTable({
            api: true,
            fields: [
                { name: 'titre', type: 'text', required: true },
                { name: 'nom', type: 'text' }
            ]
        }),
        comments: makeTable({
            api: true,
            fields: [
                { name: 'texte', type: 'text' },
                { name: 'statut', type: 'text', required: true, default: 'brouillon' }
            ]
        }),
        archive: makeTable({ api: false, fields: [{ name: 'titre', type: 'text' }] })
    })

export const aVersion = (given: Partial<ApiVersion> = {}): ApiVersion => ({
    name: 'v1',
    on: true,
    last_used_at: null,
    deprecated_at: null,
    tables: [],
    ...given
})

export const aVersionList = (given: Partial<VersionList> = {}): VersionList => {
    const versions = given.versions ?? [aVersion()]
    return {
        version: 3,
        current: `v${versions.length + 1}`,
        current_used_at: null,
        versions,
        ...given
    }
}

export const listWith = (tables: VersionTable[] = [], given: Partial<ApiVersion> = {}) =>
    aVersionList({ versions: [aVersion({ tables, ...given })] })

export const servedTable = (
    table: string,
    fields: VersionField[] = [],
    name = table
): VersionTable => ({ name, table, fields })

export const servedField = (field: string, name = field): VersionField => ({ name, field })

export const versionReads = (asked: Asked[]) => readsOf(asked, '/api/versions')

export const serveVersions = (
    replies: VersionList[],
    answer: (asked: Asked) => Response | undefined = () => undefined
) => {
    let reads = 0
    return serveSchema(aSchema(), (request) => {
        const given = answer(request)
        if (given) return given
        if (request.method === 'POST')
            return jsonResponse({ name: 'v1', current: 'v2', version: 4 }, 201)
        if (request.method !== 'GET') return jsonResponse({ version: 4 })
        if (request.url !== '/api/versions') return undefined
        const reply = replies[Math.min(reads, replies.length - 1)]
        reads += 1
        return jsonResponse(reply)
    })
}

export const setupVersionsPage = () => {
    let mounted: VueWrapper | undefined

    beforeEach(() => {
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    return async (
        path: string,
        replies: VersionList[],
        answer?: (asked: Asked) => Response | undefined
    ) => {
        const server = serveVersions(replies, answer)
        const { router, wrapper } = await openPage(path)
        mounted = wrapper
        return { ...server, router, wrapper }
    }
}

export const rowOf = (name: string) =>
    [...document.querySelectorAll('button')]
        .map((button) => button.textContent.trim())
        .find((text) => text.startsWith(name)) ?? ''

export const rowNames = () =>
    [...document.querySelectorAll('button')].flatMap(
        (button) => button.textContent.trim().match(/^v\d+/) ?? []
    )

export const valueOf = (label: string) => {
    const input = byLabel(label)
    if (!(input instanceof HTMLInputElement)) throw new Error(`${label} is no input`)
    return input.value
}

export const openTable = async (name: string) => {
    const header = [...document.querySelectorAll('button[aria-expanded]')].find((button) =>
        button.textContent.trim().startsWith(name)
    )
    if (!(header instanceof HTMLElement)) throw new Error(`no table ${name}`)
    header.click()
    await flushPromises()
}
