import { flushPromises, mount } from '@vue/test-utils'
import { vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, RouterView } from 'vue-router'
import type { Places } from '@/api/diagram'
import type { Schema, TableDescription } from '@/api/schema'
import ConfirmModal from '@/components/ConfirmModal.vue'
import ToastContainer from '@/components/ToastContainer.vue'
import { createAppRouter } from '@/router'
import { jsonResponse, makeStatus } from './fixtures'

export const makeTable = (table: Partial<TableDescription> = {}): TableDescription => ({
    fields: [{ name: 'title', type: 'text' }],
    indexes: [],
    api: false,
    public: null,
    roles: {},
    realtime: false,
    records: 0,
    component: '',
    ...table
})

export const makeSchema = (
    tables: Record<string, TableDescription> = {},
    schema: Partial<Schema> = {}
): Schema => ({ version: 3, tables, functions: {}, ...schema })

export interface Asked {
    method: string
    url: string
    body: unknown
}

type Answer = (asked: Asked) => Response | Promise<Response> | undefined

// A server whose answers the test gives, the schema and the status being served by default.
export const serveSchema = (schema: Schema, answer: Answer = () => undefined) => {
    const asked: Asked[] = []
    const served: { schema: Schema; cards: Places } = { schema, cards: {} }
    vi.stubGlobal(
        'fetch',
        vi.fn(async (url: string, init: RequestInit = {}) => {
            const body: unknown = typeof init.body === 'string' ? JSON.parse(init.body) : undefined
            const request = { method: init.method ?? 'GET', url, body }
            asked.push(request)
            const given = await answer(request)
            if (given) return given
            if (url === '/api/schema') return jsonResponse(served.schema)
            if (url === '/api/diagram') {
                if (request.method === 'PUT') served.cards = (body as { cards: Places }).cards
                return jsonResponse({ cards: served.cards })
            }
            if (url === '/api/status') return jsonResponse(makeStatus())
            return jsonResponse({ code: 'not_found' }, 404)
        })
    )
    const changes = () => asked.filter(({ method }) => method !== 'GET')
    return { asked, changes, served }
}

export const openPage = async (path: string) => {
    const router = createAppRouter(createMemoryHistory())
    await router.push(path)
    const page = defineComponent({
        render: () => [h(RouterView), h(ConfirmModal), h(ToastContainer)]
    })
    const wrapper = mount(page, { global: { plugins: [router] }, attachTo: document.body })
    await flushPromises()
    return { router, wrapper }
}

// What is on the screen, the dialogs included.
export const byLabel = (label: string, within: ParentNode = document) => {
    const found = [...within.querySelectorAll('[aria-label]')].find(
        (element) => element.getAttribute('aria-label') === label
    )
    if (!(found instanceof HTMLElement)) throw new Error(`nothing is labelled ${label}`)
    return found
}

export const isShown = (label: string) =>
    [...document.querySelectorAll('[aria-label]')].some(
        (element) => element.getAttribute('aria-label') === label
    )

export const press = async (label: string) => {
    byLabel(label).click()
    await flushPromises()
}

export const type = async (label: string, text: string, within: ParentNode = document) => {
    const input = byLabel(label, within)
    if (
        !(input instanceof HTMLInputElement) &&
        !(input instanceof HTMLTextAreaElement) &&
        !(input instanceof HTMLSelectElement)
    ) {
        throw new Error(`${label} is no input`)
    }
    input.value = text
    input.dispatchEvent(new Event(input instanceof HTMLSelectElement ? 'change' : 'input'))
    await flushPromises()
}

export const dialog = () => document.querySelector('[role="dialog"]')

export const screenText = () => document.body.textContent ?? ''

export const isPlan = ({ url }: Asked) => url.includes('dry_run=true')

export const plan = (given: object = {}) =>
    jsonResponse({ changes: true, lost: {}, problems: [], ...given })

// The plan of a change is accepted, the change itself made.
export const accept = (asked: Asked) => {
    if (asked.method === 'GET') return undefined
    return isPlan(asked) ? plan() : jsonResponse({ version: 4 })
}

export const openSchema = async (path: string, schema: Schema, answer: Answer = accept) => {
    const server = serveSchema(schema, answer)
    const { router, wrapper } = await openPage(path)
    return { ...server, router, wrapper }
}

export const NBSP = '\u00a0'

export const menuLabelOf = (table: string) => `Actions sur la table «${NBSP}${table}${NBSP}»`

export const openMenu = (table: string) => press(menuLabelOf(table))

export const menuItems = () =>
    [...document.querySelectorAll('[role="menuitem"]')].map((item) => item.textContent?.trim())

export const pressInMenu = async (table: string, item: string) => {
    await openMenu(table)
    const entry = [...document.querySelectorAll<HTMLElement>('[role="menuitem"]')].find(
        (element) => element.textContent?.trim() === item
    )
    if (!entry) throw new Error(`no menu item ${item}`)
    entry.click()
    await flushPromises()
}

export const readsOf = (asked: Asked[], url: string) =>
    asked.filter((request) => request.method === 'GET' && request.url === url).length

export const sentOf = (asked: Asked[]) =>
    asked.filter(({ method }) => method !== 'GET').map(({ method, url }) => `${method} ${url}`)

export const enter = async (label: string) => {
    byLabel(label).dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
}

export const suggestions = () =>
    [...document.querySelectorAll('datalist option')].map((option) => option.getAttribute('value'))

export const refusedBy = (problems: object[]) => (asked: Asked) =>
    isPlan(asked) ? jsonResponse({ changes: true, lost: {}, problems }) : undefined

export const chooseRow = async (name: string) => {
    const row = [...document.querySelectorAll('button')].find((button) =>
        [...button.querySelectorAll('span')].some((span) => span.textContent === name)
    )
    if (!row) throw new Error(`no row ${name}`)
    row.click()
    await flushPromises()
}

// The input of a checkbox or a radio, named by the text of its label.
export const inputLabelled = (text: string, within: ParentNode = document) => {
    const found = [...within.querySelectorAll('label')].find(
        (label) => label.textContent.trim() === text
    )
    const input = found?.querySelector('input')
    if (!input) throw new Error(`nothing labelled ${text}`)
    return input
}

export const setChecked = async (text: string, checked = true, within: ParentNode = document) => {
    const input = inputLabelled(text, within)
    input.checked = checked
    input.dispatchEvent(new Event('change'))
    await flushPromises()
}

export const selectOf = (label: string) => {
    const select = byLabel(label)
    if (!(select instanceof HTMLSelectElement)) throw new Error(`${label} is no select`)
    return select
}

export const optionOf = (label: string, option: string) => {
    const found = [...selectOf(label).options].find(
        (choice) => choice.textContent.trim() === option
    )
    if (!found) throw new Error(`no option ${option}`)
    return found
}

// Picks an option of a select by its text.
export const pick = (label: string, option: string) => type(label, optionOf(label, option).value)
