import type { VueWrapper } from '@vue/test-utils'
import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, vi } from 'vitest'
import {
    MAIN_API,
    OPERATIONS,
    type Api,
    type ApiList,
    type ApiVersion,
    type Operation,
    type VersionField,
    type VersionTable
} from '@/api/apis'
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

export const servedField = (field: string, name = field): VersionField => ({ name, field })

export const servedTable = (
    table: string,
    fields: VersionField[] = [],
    name = table,
    allows: Operation[] = [...OPERATIONS]
): VersionTable => ({ name, table, allows, fields })

export const aVersion = (given: Partial<ApiVersion> = {}): ApiVersion => ({
    name: 'v1',
    on: true,
    last_used_at: null,
    deprecated_at: null,
    tables: [],
    ...given
})

export const mainTables = () => [
    servedTable('items', [servedField('titre'), servedField('nom')]),
    servedTable('comments', [servedField('texte'), servedField('statut')])
]

export const aMainApi = (given: Partial<Api> = {}): Api => ({
    name: MAIN_API,
    current: 'v2',
    current_used_at: null,
    tables: mainTables(),
    versions: [aVersion()],
    ...given
})

export const aNamedApi = (given: Partial<Api> = {}): Api => ({
    name: 'shop',
    current: 'v2',
    current_used_at: null,
    tables: [servedTable('items')],
    versions: [],
    ...given
})

export const anApiList = (apis: Api[] = [aMainApi()], given: Partial<ApiList> = {}): ApiList => ({
    version: 3,
    apis,
    ...given
})

export const listWith = (tables: VersionTable[] = [], given: Partial<ApiVersion> = {}) =>
    anApiList([aMainApi({ versions: [aVersion({ tables, ...given })] })])

export const withShop = (given: Partial<Api> = {}) => anApiList([aMainApi(), aNamedApi(given)])

export const shopWith = (tables: VersionTable[] = [], given: Partial<ApiVersion> = {}) =>
    withShop({ versions: [aVersion({ tables, ...given })] })

export const listReads = (asked: Asked[]) => readsOf(asked, '/api/apis')

export const serveApis = (
    lists: ApiList[],
    answer: (asked: Asked) => Response | undefined = () => undefined,
    schema: ReturnType<typeof aSchema> = aSchema()
) => {
    let reads = 0
    return serveSchema(schema, (request) => {
        const given = answer(request)
        if (given) return given
        if (request.method === 'POST')
            return jsonResponse({ name: 'v1', current: 'v2', version: 4 }, 201)
        if (request.method !== 'GET') return jsonResponse({ version: 4 })
        if (request.url !== '/api/apis') return undefined
        const reply = lists[Math.min(reads, lists.length - 1)]
        reads += 1
        return jsonResponse(reply)
    })
}

export const setupApisPage = () => {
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
        lists: ApiList[],
        answer?: (asked: Asked) => Response | undefined,
        schema?: ReturnType<typeof aSchema>
    ) => {
        const server = serveApis(lists, answer, schema)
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

export const stubClipboard = () => {
    const writeText = vi.fn(() => Promise.resolve())
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    return writeText
}

export const boxOf = (label: string) => {
    const box = document.querySelector<HTMLInputElement>(
        `input[type="checkbox"][aria-label="${label}"]`
    )
    if (!box) throw new Error(`no box ${label}`)
    return box
}

export const tick = async (label: string) => {
    boxOf(label).click()
    await flushPromises()
}

export const errorOf = (label: string) => byLabel(label).closest('fieldset')?.textContent ?? ''

export const refusing =
    (problems: object[], method = 'PUT') =>
    (asked: Asked) =>
        asked.method === method
            ? jsonResponse({ code: 'invalid', params: { problems } }, 400)
            : undefined
