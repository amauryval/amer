// The way back from what is chosen to the list, which the first header of a detail carries.
import { computed, inject, onScopeDispose, provide, shallowRef, type InjectionKey } from 'vue'

interface ListReturn {
    close: () => void
    holders: { value: readonly symbol[] }
}

const LIST_RETURN: InjectionKey<ListReturn> = Symbol('list-return')

export const provideListReturn = (close: () => void) =>
    provide(LIST_RETURN, { close, holders: shallowRef<readonly symbol[]>([]) })

export function useListReturn() {
    const found = inject(LIST_RETURN, null)
    const holder = Symbol()
    if (found) found.holders.value = [...found.holders.value, holder]
    onScopeDispose(() => {
        if (!found) return
        found.holders.value = found.holders.value.filter((other) => other !== holder)
    })
    const offered = computed(() => found?.holders.value[0] === holder)
    return { offered, close: () => found?.close() }
}
