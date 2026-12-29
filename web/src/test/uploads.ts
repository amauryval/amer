import { flushPromises } from '@vue/test-utils'
import { vi } from 'vitest'
import { jsonResponse, makeStatus } from './fixtures'
import type { FileAnswer } from './files'

export const LIMIT = 10

export class FakeRequest {
    method = ''
    url = ''
    headers: Record<string, string> = {}
    body: unknown = null
    status = 0
    responseText = ''
    upload: { onprogress: ((event: ProgressEvent) => void) | null } = { onprogress: null }
    onload: (() => void) | null = null
    onerror: (() => void) | null = null
    onabort: (() => void) | null = null
    onloadend: (() => void) | null = null

    open(method: string, url: string) {
        this.method = method
        this.url = url
    }

    setRequestHeader(name: string, value: string) {
        this.headers[name] = value
    }

    send(body: unknown) {
        this.body = body
    }

    abort() {
        this.onabort?.()
        this.onloadend?.()
    }
}

export const serveUploads = (): FakeRequest[] => {
    const requests: FakeRequest[] = []
    vi.stubGlobal(
        'XMLHttpRequest',
        class extends FakeRequest {
            constructor() {
                super()
                requests.push(this)
            }
        }
    )
    return requests
}

export const progress = (request: FakeRequest, loaded: number, total: number) =>
    request.upload.onprogress?.({ lengthComputable: true, loaded, total } as ProgressEvent)

export const answer = (request: FakeRequest, status: number, responseText = '') => {
    request.status = status
    request.responseText = responseText
    request.onload?.()
    request.onloadend?.()
}

export const fail = (request: FakeRequest) => {
    request.onerror?.()
    request.onloadend?.()
}

export const withLimit =
    (other: FileAnswer = () => undefined): FileAnswer =>
    (asked) =>
        asked.url === '/api/status'
            ? jsonResponse({ ...makeStatus(), files: { max_bytes: LIMIT } })
            : other(asked)

export const sized = (name: string, size: number, type = 'image/jpeg') =>
    new File(['x'.repeat(size)], name, { type })

export const input = () => {
    const found = document.querySelector<HTMLInputElement>('input[type="file"]')
    if (!found) throw new Error('no file input')
    return found
}

export const fieldset = () => {
    const control = document.querySelector(
        'input[type="file"], [aria-label="Ajouter un fichier"], [aria-label="Ajouter des fichiers"], [aria-label="Ajouter un lien"]'
    )
    const found = control?.closest<HTMLElement>('fieldset')
    if (!found) throw new Error('no file fieldset')
    return found
}

export const choose = async (files: File[]) => {
    const picked = input()
    Object.defineProperty(picked, 'files', { value: files, configurable: true })
    picked.dispatchEvent(new Event('change'))
    await flushPromises()
}

export const drop = async (files: File[], target: Element = fieldset()) => {
    const event = new Event('drop', { bubbles: true, cancelable: true })
    Object.defineProperty(event, 'dataTransfer', { value: { files, types: ['Files'] } })
    target.dispatchEvent(event)
    await flushPromises()
    return event
}

export const dragOver = async (target: Element) => {
    const event = new Event('dragover', { bubbles: true, cancelable: true })
    Object.defineProperty(event, 'dataTransfer', { value: { types: ['Files'] } })
    target.dispatchEvent(event)
    await flushPromises()
    return event
}
