// The records around that the maps of a form changed, saved with its record.
import { computed, shallowRef, watch, type Ref } from 'vue'
import type { FormDraft } from './recordValues'

export interface Held {
    id: string
    version: number
    // The GeoJSON of the field.
    text: string
}

export interface HeldWrite {
    id: string
    version: number
    values: Record<string, string>
}

// By field, with the text the map left in it: another one forgets them.
type Drawn = Record<string, { text: string; held: Held[] }>

export function useHeldChanges(draft: Ref<FormDraft | null>) {
    const drawn = shallowRef<Drawn>({})

    const keep = (field: string, held: Held[]) => {
        const text = draft.value?.[field]
        if (typeof text !== 'string') return
        drawn.value = { ...drawn.value, [field]: { text, held } }
    }

    const held = (field: string): Held[] => drawn.value[field]?.held ?? []

    watch(draft, (now) => {
        const kept = Object.entries(drawn.value).filter(
            ([field, { text }]) => now?.[field] === text
        )
        if (kept.length < Object.keys(drawn.value).length) drawn.value = Object.fromEntries(kept)
    })

    // One write by record, whatever the number of its fields changed.
    const writes = computed((): HeldWrite[] => {
        const byId = new Map<string, HeldWrite>()
        for (const [field, { held: records }] of Object.entries(drawn.value)) {
            for (const { id, version, text } of records) {
                const known = byId.get(id)
                byId.set(id, {
                    id,
                    version: Math.min(version, known?.version ?? version),
                    values: { ...known?.values, [field]: text }
                })
            }
        }
        return [...byId.values()]
    })

    const forget = () => (drawn.value = {})

    // For a form shown again with what was typed kept.
    const taken = () => drawn.value
    const restore = (kept: Drawn) => (drawn.value = kept)

    return { keep, held, writes, forget, taken, restore }
}
