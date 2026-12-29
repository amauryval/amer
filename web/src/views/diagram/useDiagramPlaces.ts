// The places of the cards, kept in the instance, and the diagram they give.
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { getDiagram, putDiagram, type Place, type Places } from '@/api/diagram'
import type { Schema } from '@/api/schema'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import { layoutDiagram } from './layout'

const NO_SCHEMA: Schema = { version: 0, tables: {}, functions: {} }
const NO_SIZE = { width: 0, height: 0 }

export function useDiagramPlaces(schema: () => Schema | null) {
    const places = shallowRef<Places>({})
    const readable = ref(true)
    const loaded = ref(false)
    const { pushToast } = useToast()

    // The drawing never shrinks under a card being moved: its frame would scroll, and the card with it.
    const least = shallowRef(NO_SIZE)

    const diagram = computed(() => {
        const drawn = layoutDiagram(schema() ?? NO_SCHEMA, places.value)
        return {
            ...drawn,
            width: Math.max(drawn.width, least.value.width),
            height: Math.max(drawn.height, least.value.height)
        }
    })
    const kept = computed(() => Object.keys(places.value).length > 0)

    // An answer older than what was done here is not applied.
    let revision = 0
    let moving = false
    let before: Places = {}
    let waiting: Places | null = null
    let sending = false
    let unkept = false
    let underWay: AbortController | null = null

    const read = async () => {
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        const at = revision
        try {
            const answer = await getDiagram(controller.signal)
            if (underWay !== controller) return
            readable.value = true
            if (at === revision && !moving && !sending && !unkept) places.value = answer
        } catch {
            if (underWay !== controller) return
            readable.value = false
        }
        loaded.value = true
    }

    // One sending at a time, then only the last of those asked meanwhile.
    const send = async (given: Places) => {
        waiting = given
        if (sending) return
        sending = true
        while (waiting) {
            const next: Places = waiting
            const at = revision
            waiting = null
            try {
                const answer = await putDiagram(next)
                unkept = false
                if (!waiting && !moving && at === revision) places.value = answer
            } catch {
                unkept = true
                pushToast(t('diagram.notKept'), 'failed')
            }
        }
        sending = false
    }

    const begin = () => {
        moving = true
        before = places.value
    }

    // Every card stays where it is drawn: none moves because another does.
    const move = (name: string, place: Place) => {
        revision += 1
        const { cards, width, height } = diagram.value
        least.value = { width, height }
        const drawn = cards.map((card) => [card.name, { x: card.x, y: card.y }])
        places.value = { ...Object.fromEntries(drawn), [name]: place }
    }

    const settle = () => {
        moving = false
        least.value = NO_SIZE
    }

    const keep = () => {
        settle()
        void send(places.value)
    }

    const drop = () => {
        settle()
        places.value = before
        void read()
    }

    const arrange = () => {
        revision += 1
        places.value = {}
        void send({})
    }

    onMounted(read)
    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { diagram, kept, readable, loaded, read, begin, move, keep, drop, arrange }
}

export type DiagramPlaces = ReturnType<typeof useDiagramPlaces>
