import { describe, expect, it } from 'vitest'
import { nextTick, ref } from 'vue'
import type { FormDraft } from '../recordValues'
import { useHeldChanges, type Held } from '../useHeldChanges'

const hold = (id: string, version: number, text: string): Held => ({ id, version, text })

const setupHeld = () => {
    const draft = ref<FormDraft | null>({ a: 'A', b: 'B' })
    return { draft, ...useHeldChanges(draft) }
}

describe('useHeldChanges', () => {
    it('keeps the records held by the field they were drawn in', () => {
        const { keep, held } = setupHeld()

        keep('a', [hold('r1', 1, 'TA')])

        expect(held('a')).toEqual([hold('r1', 1, 'TA')])
        expect(held('b')).toEqual([])
    })

    it('keeps nothing for a field without text', () => {
        const { keep, held, writes } = setupHeld()

        keep('c', [hold('r1', 1, 'TC')])

        expect(held('c')).toEqual([])
        expect(writes.value).toEqual([])
    })

    it('writes a record once, with its fields at the lowest version', () => {
        const { keep, writes } = setupHeld()

        keep('a', [hold('r1', 3, 'TA')])
        keep('b', [hold('r1', 2, 'TB'), hold('r2', 1, 'TB2')])

        expect(writes.value).toEqual([
            { id: 'r1', version: 2, values: { a: 'TA', b: 'TB' } },
            { id: 'r2', version: 1, values: { b: 'TB2' } }
        ])
    })

    it('forgets the records of a field whose text changed, and only them', async () => {
        const { draft, keep, held, writes } = setupHeld()
        keep('a', [hold('r1', 1, 'TA')])
        keep('b', [hold('r2', 1, 'TB')])

        draft.value = { ...draft.value, a: 'other' }
        await nextTick()

        expect(held('a')).toEqual([])
        expect(held('b')).toEqual([hold('r2', 1, 'TB')])
        expect(writes.value).toEqual([{ id: 'r2', version: 1, values: { b: 'TB' } }])
    })

    it('forgets every record with forget', () => {
        const { keep, forget, writes } = setupHeld()
        keep('a', [hold('r1', 1, 'TA')])

        forget()

        expect(writes.value).toEqual([])
    })

    it('gives the records taken, and holds them again once restored', () => {
        const { keep, forget, taken, restore, writes } = setupHeld()
        keep('a', [hold('r1', 1, 'TA')])
        const kept = taken()

        forget()
        restore(kept)

        expect(writes.value).toEqual([{ id: 'r1', version: 1, values: { a: 'TA' } }])
    })
})
