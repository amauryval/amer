import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Places } from '@/api/diagram'
import { jsonResponse } from '@/test/fixtures'
import {
    isShown,
    makeSchema,
    makeTable,
    openPage,
    press,
    screenText,
    serveSchema
} from '@/test/server'

const KEPT: Places = { items: { x: 40, y: 40 } }
const UNREAD = 'La place des cartes n’a pas pu être lue : elles ne se déplacent pas pour le moment.'

type Answer = Parameters<typeof serveSchema>[1]

const unread =
    (failing: () => boolean): Answer =>
    ({ method, url }) =>
        failing() && method === 'GET' && url === '/api/diagram'
            ? jsonResponse({ code: 'unavailable' }, 500)
            : undefined

describe('the places of the cards', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const setup = async (cards: Places = {}, answer?: Answer) => {
        const server = serveSchema(makeSchema({ items: makeTable(), tags: makeTable() }), answer)
        server.served.cards = cards
        mounted = (await openPage('/diagram')).wrapper
        return server
    }

    it('offers to arrange the cards only while some are kept', async () => {
        await setup()
        expect(isShown('Ranger')).toBe(false)
    })

    it('offers to arrange the cards while some are kept', async () => {
        await setup(KEPT)
        expect(isShown('Ranger')).toBe(true)
    })

    it('arranges the cards once asked and confirmed, keeping none', async () => {
        const server = await setup(KEPT)
        await press('Ranger')
        expect(screenText()).toContain('Ranger les cartes ? Leur disposition actuelle sera perdue.')
        await press('Confirmer')

        expect(server.changes()).toMatchObject([
            { method: 'PUT', url: '/api/diagram', body: { cards: {} } }
        ])
        expect(isShown('Ranger')).toBe(false)
    })

    it('keeps the cards when the arrangement is refused', async () => {
        const server = await setup(KEPT)
        await press('Ranger')
        await press('Annuler')

        expect(server.changes()).toEqual([])
        expect(isShown('Ranger')).toBe(true)
    })

    it('says the cards cannot be read, and offers no arrangement', async () => {
        await setup(
            KEPT,
            unread(() => true)
        )

        expect(screenText()).toContain(UNREAD)
        expect(isShown('Réessayer')).toBe(true)
        expect(isShown('Ranger')).toBe(false)
    })

    it('reads the cards again from « Réessayer », once they can be read', async () => {
        let failing = true
        await setup(
            KEPT,
            unread(() => failing)
        )
        failing = false
        await press('Réessayer')

        expect(screenText()).not.toContain(UNREAD)
        expect(isShown('Ranger')).toBe(true)
    })
})
