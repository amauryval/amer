import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError } from '@/api/http'
import { getSchema, type Schema } from '@/api/schema'
import { searchGroups, type SearchResult } from './searchResults'

// The search, opened by Ctrl+K or its button: what it finds, and the result chosen among them.
export function useSearchPalette() {
    const router = useRouter()
    const isOpen = ref(false)
    const query = ref('')
    const active = ref(0)
    const schema = shallowRef<Schema | null>(null)
    let underWay: AbortController | null = null

    // Each result with its place among all of them, which the arrows walk.
    const groups = computed(() => {
        let position = 0
        return searchGroups(schema.value, query.value).map((group) => ({
            ...group,
            results: group.results.map((result) => ({ ...result, position: position++ }))
        }))
    })
    const results = computed(() => groups.value.flatMap((group) => group.results))

    watch(query, () => (active.value = 0))

    // A schema that cannot be read leaves the pages.
    const readSchema = async () => {
        const controller = new AbortController()
        underWay = controller
        try {
            const answer = await getSchema(controller.signal)
            if (underWay === controller) schema.value = answer
        } catch (error) {
            if (!(error instanceof ApiError) && !controller.signal.aborted) throw error
        }
    }

    const stopReading = () => {
        underWay?.abort()
        underWay = null
    }

    const open = () => {
        query.value = ''
        active.value = 0
        schema.value = null
        isOpen.value = true
        void readSchema()
    }

    const close = () => {
        stopReading()
        isOpen.value = false
    }

    const move = (step: 1 | -1) => {
        const count = results.value.length
        if (count > 0) active.value = (active.value + step + count) % count
    }

    const choose = (result: SearchResult | undefined = results.value[active.value]) => {
        if (!result) return
        close()
        void router.push(result.to)
    }

    const onShortcut = (event: KeyboardEvent) => {
        if (event.key.toLowerCase() !== 'k' || !(event.ctrlKey || event.metaKey)) return
        if (!isOpen.value && document.querySelector('[role="dialog"]')) return
        event.preventDefault()
        if (isOpen.value) close()
        else open()
    }

    onMounted(() => window.addEventListener('keydown', onShortcut))
    onBeforeUnmount(() => {
        window.removeEventListener('keydown', onShortcut)
        stopReading()
    })

    return { isOpen, query, active, groups, open, close, move, choose }
}
