import { describe, expect, it, vi } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import { item, recordsSchema, setupRecords, type Answer } from '@/test/records'
import { byLabel, dialog, isShown, press, screenText, type } from '@/test/server'
import { recentChanges } from '../recentChanges'
import type { Held } from '../useHeldChanges'

const stroke = vi.hoisted(() => ({ next: null as null | { text: string; held: Held[] } }))

vi.mock('../map/RecordMap.vue', () => ({ default: { render: () => null } }))

vi.mock('../map/edit/EditMap.vue', async () => {
    const { defineComponent, h, inject } = await import('vue')
    const { DRAWING } = await import('../map/edit/context')
    return {
        __esModule: true,
        default: defineComponent({
            props: {
                modelValue: { type: String, default: '' },
                field: { type: Object, required: true }
            },
            emits: ['update:modelValue', 'close'],
            setup(props, { emit }) {
                const drawing = inject(DRAWING, null)
                const button = (label: string, onClick: () => void) =>
                    h('button', { type: 'button', 'aria-label': label, onClick }, label)
                return () =>
                    h('div', [
                        button('Tracer le dessin', () => {
                            const next = stroke.next
                            if (!next || !drawing) return
                            emit('update:modelValue', next.text)
                            drawing.keep(props.field.name, next.held)
                        }),
                        button('Commencer un tracé', () => {
                            if (drawing) drawing.form.sketching.value = true
                        }),
                        button('Agrandir la carte', () => {
                            if (drawing) drawing.form.full.value = true
                        }),
                        button('Garder le cadre', () => {
                            if (drawing)
                                drawing.form.place.value = { zoom: 3, latitude: 48, longitude: 2 }
                        }),
                        button('Quitter la carte', () => emit('close')),
                        h('p', drawing?.form.full.value ? 'Carte agrandie' : 'Carte réduite'),
                        h('p', drawing?.form.place.value ? 'Cadre gardé' : 'Cadre libre')
                    ])
            }
        })
    }
})

const BATCH = '/api/batch?as=admin'
const OWN_POINT = { type: 'Point', coordinates: [3, 4] }
const AROUND_POINT = { type: 'Point', coordinates: [1, 2] }
const OWN = JSON.stringify(OWN_POINT)
const AROUND = JSON.stringify(AROUND_POINT)

const geo = recordsSchema([
    { name: 'title', type: 'text', required: true },
    { name: 'place', type: 'geometry' }
])

const areas = recordsSchema([
    { name: 'title', type: 'text', required: true },
    { name: 'place', type: 'geometry' },
    { name: 'area', type: 'geometry' }
])

const around = (id: string, version: number): Held => ({ id, version, text: AROUND })
const many = (count: number) => Array.from({ length: count }, (_, index) => around(`r${index}`, 1))

const batched: Answer = (asked) =>
    asked.method === 'POST' && asked.url.startsWith(BATCH)
        ? jsonResponse({
              items: [
                  item({ title: 'mine', _version: 2 }),
                  item({ id: 'b', _version: 5 }),
                  item({ id: 'c', _version: 3 })
              ]
          })
        : undefined

const refusing =
    (status: number, body: object): Answer =>
    ({ method, url }) =>
        method === 'POST' && url.startsWith(BATCH) ? jsonResponse(body, status) : undefined

const conflictOf = (write: number) => ({
    code: 'conflict',
    params: { current: item({ title: 'theirs', _version: 5 }) },
    write
})

const savedToasts = () => screenText().split('Modifications enregistrées.').length - 1

const openMap = async () => {
    if (isShown('Tracer le dessin')) return
    await press('Dessiner sur la carte')
    await vi.waitFor(() => expect(isShown('Tracer le dessin')).toBe(true))
}

const drawAround = async (held: Held[], text = OWN) => {
    await openMap()
    stroke.next = { text, held }
    await press('Tracer le dessin')
}

describe('the records around a save', () => {
    const open = setupRecords()

    it('counts none without a record held', async () => {
        await open('/records/items/a', undefined, geo)

        expect(screenText()).not.toContain('autre enregistrement')
    })

    it('counts the records held, in the singular and the plural', async () => {
        await open('/records/items/a', undefined, geo)

        await drawAround([around('b', 4)])
        expect(screenText()).toContain('1 autre enregistrement sera modifié')
        await drawAround([around('b', 4), around('c', 2)])
        expect(screenText()).toContain('2 autres enregistrements seront modifiés')
    })

    it('saves the record and the records around in one batch', async () => {
        const { changes } = await open('/records/items/a', batched, geo)
        await type('title (obligatoire)', 'mine')
        await drawAround([around('b', 4)])

        await press('Enregistrer')

        expect(changes()).toEqual([
            {
                method: 'POST',
                url: BATCH,
                body: {
                    writes: [
                        {
                            op: 'update',
                            table: 'items',
                            id: 'a',
                            _version: 1,
                            values: { title: 'mine', place: OWN_POINT }
                        },
                        {
                            op: 'update',
                            table: 'items',
                            id: 'b',
                            _version: 4,
                            values: { place: AROUND_POINT }
                        }
                    ]
                }
            }
        ])
        expect(screenText()).toContain('Modifications enregistrées.')
        expect(recentChanges('items').ids).toEqual(expect.arrayContaining(['a', 'b']))
    })

    it('creates the record in one batch with the records around', async () => {
        const { changes } = await open('/new-record/items', batched, geo)
        await type('title (obligatoire)', 'mine')
        await drawAround([around('b', 4)])

        await press('Enregistrer')

        expect(changes()).toEqual([
            {
                method: 'POST',
                url: BATCH,
                body: {
                    writes: [
                        {
                            op: 'create',
                            table: 'items',
                            values: { title: 'mine', place: OWN_POINT }
                        },
                        {
                            op: 'update',
                            table: 'items',
                            id: 'b',
                            _version: 4,
                            values: { place: AROUND_POINT }
                        }
                    ]
                }
            }
        ])
        expect(screenText()).toContain('Enregistrement créé.')
    })

    it('sends the record alone, as a PATCH, when no record is held', async () => {
        const { changes } = await open(
            '/records/items/a',
            ({ method }) =>
                method === 'PATCH'
                    ? jsonResponse({ item: item({ title: 'mine', _version: 2 }) })
                    : undefined,
            geo
        )
        await type('title (obligatoire)', 'mine')

        await press('Enregistrer')

        expect(changes()).toEqual([
            {
                method: 'PATCH',
                url: '/api/table/items/a?as=admin',
                body: { title: 'mine', _version: 1 }
            }
        ])
    })

    it('refuses more than 99 records around, and sends nothing', async () => {
        const { changes } = await open('/records/items/a', undefined, geo)
        await drawAround(many(100))

        await press('Enregistrer')

        expect(changes()).toEqual([])
        expect(screenText()).toContain('100 autres enregistrements seraient modifiés')
    })

    it('sends 99 records around with the record', async () => {
        const { changes } = await open('/records/items/a', batched, geo)
        await drawAround(many(99))

        await press('Enregistrer')

        expect(changes()).toHaveLength(1)
        expect(changes()[0]?.url).toBe(BATCH)
        expect(changes()[0]?.body).toHaveProperty('writes.length', 100)
    })

    it.each([
        ['a conflict', 409, conflictOf(1)],
        ['a record gone', 404, { code: 'not_found', write: 1 }]
    ])('says a record around changed when the batch meets %s', async (_name, status, body) => {
        const { changes } = await open('/records/items/a', refusing(status, body), geo)
        await type('title (obligatoire)', 'mine')
        await drawAround([around('b', 4)])

        const before = savedToasts()
        await press('Enregistrer')

        expect(screenText()).toContain('Un enregistrement alentour a changé entre-temps')
        expect(savedToasts()).toBe(before)
        expect(byLabel('title (obligatoire)')).toHaveProperty('value', 'mine')
        expect(screenText()).toContain('1 autre enregistrement sera modifié')
        expect(changes()).toHaveLength(1)
    })

    it('shows the usual conflict dialog when the record itself is refused, and keeping what was typed sends the batch again', async () => {
        let refused = true
        const { changes } = await open(
            '/records/items/a',
            (asked) =>
                asked.method !== 'POST'
                    ? undefined
                    : refused
                      ? jsonResponse(conflictOf(0), 409)
                      : batched(asked),
            geo
        )
        await type('title (obligatoire)', 'mine')
        await drawAround([around('b', 4)])
        await press('Enregistrer')

        expect(dialog()).not.toBeNull()
        expect(screenText()).not.toContain('Un enregistrement alentour a changé entre-temps')
        refused = false
        await press('Garder ma saisie')

        expect(changes()[1]).toEqual({
            method: 'POST',
            url: BATCH,
            body: {
                writes: [
                    {
                        op: 'update',
                        table: 'items',
                        id: 'a',
                        _version: 5,
                        values: { title: 'mine', place: OWN_POINT }
                    },
                    {
                        op: 'update',
                        table: 'items',
                        id: 'b',
                        _version: 4,
                        values: { place: AROUND_POINT }
                    }
                ]
            }
        })
        expect(dialog()).toBeNull()
    })

    it('shows the problems of the record under its field', async () => {
        await open(
            '/records/items/a',
            refusing(400, {
                code: 'invalid',
                params: { problems: [{ path: 'writes[0].title', code: 'required' }] }
            }),
            geo
        )
        await type('title (obligatoire)', 'mine')
        await drawAround([around('b', 4)])

        await press('Enregistrer')

        expect(screenText()).toContain('Obligatoire.')
        expect(screenText()).not.toContain('Un enregistrement alentour est refusé')
    })

    it('says the problems of a record around apart', async () => {
        await open(
            '/records/items/a',
            refusing(400, {
                code: 'invalid',
                params: { problems: [{ path: 'writes[2].place', code: 'required' }] }
            }),
            geo
        )
        await type('title (obligatoire)', 'mine')
        await drawAround([around('b', 4), around('c', 2)])

        const before = savedToasts()
        await press('Enregistrer')

        expect(screenText()).toContain(
            'Un enregistrement alentour est refusé, rien n’a été enregistré'
        )
        expect(savedToasts()).toBe(before)
    })

    it('forgets the records around when the form is undone', async () => {
        await open('/records/items/a', undefined, geo)
        await drawAround([around('b', 4)])

        await press('Annuler les modifications')

        expect(screenText()).not.toContain('autre enregistrement')
    })

    it('forgets the records around when another text is typed in the field', async () => {
        await open('/records/items/a', undefined, geo)
        await drawAround([around('b', 4)])

        await type('place', '{"type":"Point","coordinates":[9,9]}')

        expect(screenText()).not.toContain('autre enregistrement')
    })

    it('makes the form dirty with the records around alone', async () => {
        await open('/records/items/a', undefined, geo)

        await drawAround([around('b', 4)], '')

        expect(byLabel('Enregistrer')).toHaveProperty('disabled', false)
    })

    it('opens the map of a field by itself when the address names it', async () => {
        await open('/records/items/a?view=map&field=place', undefined, geo)

        await vi.waitFor(() => expect(isShown('Tracer le dessin')).toBe(true))
    })

    it('keeps the map of a field closed when the record is opened from the list', async () => {
        await open('/records/items/a', undefined, geo)

        expect(isShown('Fermer la carte')).toBe(false)
        expect(isShown('Dessiner sur la carte')).toBe(true)
    })

    it('does not save the form while a drawing is not ended', async () => {
        await open('/records/items/a', batched, geo)
        await type('title (obligatoire)', 'mine')
        await openMap()

        await press('Commencer un tracé')

        expect(byLabel('Enregistrer')).toHaveProperty('disabled', true)
        expect(screenText()).toContain('Terminez ou annulez le tracé pour enregistrer.')
    })

    it('keeps the enlarged map and its place through a save and an undo', async () => {
        await open('/records/items/a', batched, geo)
        await type('title (obligatoire)', 'mine')
        await openMap()
        await press('Agrandir la carte')
        await press('Garder le cadre')

        await press('Enregistrer')

        expect(screenText()).toContain('Carte agrandie')
        expect(screenText()).toContain('Cadre gardé')

        await type('title (obligatoire)', 'other')
        await press('Annuler les modifications')

        expect(screenText()).toContain('Carte agrandie')
        expect(screenText()).toContain('Cadre gardé')
    })

    it('puts the map back as it was made, when it is closed', async () => {
        await open('/records/items/a', undefined, geo)
        await openMap()
        await press('Agrandir la carte')
        await press('Garder le cadre')

        await press('Quitter la carte')
        await openMap()

        expect(screenText()).toContain('Carte réduite')
        expect(screenText()).toContain('Cadre libre')
    })

    it('does not keep the enlarged map when another field opens its map', async () => {
        await open('/records/items/a', undefined, areas)
        await openMap()
        await press('Agrandir la carte')
        await press('Garder le cadre')

        await press('Dessiner sur la carte')

        expect(screenText()).toContain('Carte réduite')
        expect(screenText()).toContain('Cadre libre')
    })

    it('does not keep the enlarged map when the record changes', async () => {
        const { router } = await open('/records/items/a', undefined, geo)
        await openMap()
        await press('Agrandir la carte')
        await press('Garder le cadre')

        await router.push('/records/items/b')
        await vi.waitFor(() => expect(isShown('Dessiner sur la carte')).toBe(true))
        await openMap()

        expect(screenText()).toContain('Carte réduite')
        expect(screenText()).toContain('Cadre libre')
    })
})
