// A foreign key added from the diagram, saved as the page of its table would.
import { computed, ref } from 'vue'
import type { Problem } from '@/api/problems'
import type { Schema } from '@/api/schema'
import { linkTo, newLink, OWN_TABLE } from '@/views/tables/draft'
import { fingerprint } from '@/views/tables/tableDefinition'
import { useTableChange } from '@/views/tables/useTableChange'
import { useTableDraft } from '@/views/tables/useTableDraft'

export function useNewLink(schema: () => Schema | null, read: () => Promise<void>) {
    const state = useTableDraft(schema)
    const source = ref<string | null>(null)
    const key = ref<number | null>(null)
    const opened = ref('')

    const field = computed(
        () => state.draft.value?.fields.find((one) => one.key === key.value) ?? null
    )
    const dirty = computed(
        () => !!state.draft.value && fingerprint(state.draft.value) !== opened.value
    )
    const problems = computed(() => state.placed.value.fields.get(key.value ?? 0) ?? {})

    // What is told of anything but the key: none is left out.
    const elsewhere = computed((): Problem[] => {
        const { name, fields, indexes, other } = state.placed.value
        const all = [
            ...name,
            ...other,
            ...[...fields.values()].flatMap((places) =>
                Object.values(places).flatMap((list) => list ?? [])
            ),
            ...[...indexes.values()].flat()
        ]
        const ours = new Set(Object.values(problems.value).flatMap((list) => list ?? []))
        return [...new Set(all)].filter((problem) => !ours.has(problem))
    })

    const cancel = () => {
        source.value = null
        key.value = null
        state.open(null)
    }

    // The choice is a table, OWN_TABLE or ''.
    const start = (name: string, choice: string) => {
        state.open({ isNew: false, name })
        const draft = state.draft.value
        if (!draft) return cancel()
        const link = newLink()
        linkTo(link, choice, name)
        draft.fields.push(link)
        source.value = name
        key.value = link.key
        opened.value = fingerprint(draft)
    }

    const open = (name: string, target: string) => {
        if (source.value === null) start(name, target)
    }

    const reopen = () => {
        if (source.value === null) return
        const target = field.value?.table ?? ''
        const kept = schema()?.tables[target] ? target : ''
        start(source.value, field.value?.own ? OWN_TABLE : kept)
    }

    const readAgain = async () => {
        await read()
        reopen()
    }

    const change = useTableChange({
        state,
        schema,
        read,
        reopen,
        show: async () => cancel()
    })

    return {
        source,
        field,
        dirty,
        problems,
        elsewhere,
        failure: state.failure,
        change,
        open,
        cancel,
        readAgain
    }
}
