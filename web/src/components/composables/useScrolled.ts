// Whether content has scrolled under what sticks at the top of the pane holding this template ref.
import { onMounted, onUnmounted, ref, useTemplateRef } from 'vue'

export function useScrolled(name: string) {
    const element = useTemplateRef<HTMLElement>(name)
    const scrolled = ref(false)
    let pane: Element | null = null
    const read = () => (scrolled.value = (pane?.scrollTop ?? 0) > 0)

    onMounted(() => {
        pane = element.value?.closest('.pane') ?? null
        pane?.addEventListener('scroll', read, { passive: true })
        read()
    })
    onUnmounted(() => pane?.removeEventListener('scroll', read))

    return scrolled
}
