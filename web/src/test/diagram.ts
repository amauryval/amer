import { flushPromises } from '@vue/test-utils'
import { byLabel } from './server'

let under: Element | null = null

export const pointer = (name: string, at: number) =>
    Object.assign(new MouseEvent(name, { bubbles: true, clientX: at, clientY: at }), {
        pointerId: 1
    })

export const card = (name: string) => document.querySelector(`[data-table="${name}"]`)

export const stubDrops = () => {
    under = null
    Object.defineProperty(document, 'elementFromPoint', {
        configurable: true,
        value: () => under
    })
}

export const unstubDrops = () => {
    Reflect.deleteProperty(document, 'elementFromPoint')
}

export const dropOn = (element: Element | null) => {
    under = element
}

export const pull = async (handle: string, onto: Element | null, end = 'pointerup') => {
    byLabel(handle).dispatchEvent(pointer('pointerdown', 0))
    window.dispatchEvent(pointer('pointermove', 90))
    dropOn(onto)
    window.dispatchEvent(pointer('pointermove', 100))
    window.dispatchEvent(pointer(end, 100))
    await flushPromises()
}
