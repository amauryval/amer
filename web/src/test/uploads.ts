import { vi } from 'vitest'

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
