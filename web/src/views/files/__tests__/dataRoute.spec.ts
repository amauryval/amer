import { createMemoryHistory } from 'vue-router'
import { describe, expect, it } from 'vitest'
import { createAppRouter } from '@/router'
import { dataParams, dataRoute, wayBack } from '../dataRoute'

const setupRouter = () => createAppRouter(createMemoryHistory())

const router = setupRouter()

describe('dataRoute', () => {
    it('names the data page of a file, with its id and the way back', () => {
        expect(dataRoute('f1', '/help')).toEqual({
            name: 'file-data',
            params: { id: 'f1' },
            query: { from: '/help' }
        })
    })
})

describe('wayBack', () => {
    it('goes back to a page of the administration', () => {
        expect(wayBack(router, '/help')).toBe('/help')
    })

    it.each([
        [undefined],
        [null],
        [['/help']],
        ['help'],
        ['//help'],
        ['/nope/x'],
        ['/files/f1/data']
    ])('goes back to the records for %s', (from) => {
        expect(wayBack(router, from)).toEqual({ name: 'records' })
    })
})

describe('dataParams', () => {
    it('keeps the view, the field, the place and the way back', () => {
        expect(
            dataParams({
                view: 'map',
                field: 'place',
                at: '5.00/46.000000/2.000000',
                from: '/help'
            })
        ).toEqual({
            view: 'map',
            field: 'place',
            at: '5.00/46.000000/2.000000',
            from: '/help'
        })
    })

    it('drops the sort and the filters', () => {
        expect(dataParams({ sort: '-a', q: 'x', view: 'map', from: '/help' })).toEqual({
            view: 'map',
            from: '/help'
        })
    })

    it('keeps no way back when none is named', () => {
        expect(dataParams({ view: 'map' })).not.toHaveProperty('from')
    })
})
