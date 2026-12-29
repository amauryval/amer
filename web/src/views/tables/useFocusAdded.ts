import { nextTick, useTemplateRef } from 'vue'

// Changes the list of this template ref, and brings the keyboard to a line of it: the last one,
// added, unless the change answers the key of another.
export function useFocusAdded(name: string, toTop = false) {
    const list = useTemplateRef<HTMLElement>(name)

    return async (change: () => unknown, keyed?: number) => {
        change()
        await nextTick()
        const line = keyed === undefined ? 'li:last-child' : `li[data-key="${keyed}"]`
        const found = list.value?.querySelector(`:scope > ${line}`)
        found?.querySelector<HTMLElement>('input, select')?.focus({ preventScroll: toTop })
        if (toTop) found?.scrollIntoView?.({ block: 'start' })
    }
}
