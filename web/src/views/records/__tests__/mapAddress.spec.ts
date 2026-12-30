import { describe, expect, it } from 'vitest'
import type { FieldDefinition, TableDefinition } from '@/api/schema'
import {
    mapFieldOf,
    mapParams,
    placeOf,
    viewOf,
    withField,
    withPlace,
    withView
} from '../mapAddress'

const TITLE: FieldDefinition = { name: 'title', type: 'text' }
const PLACE: FieldDefinition = { name: 'place', type: 'geometry' }
const ROUTE: FieldDefinition = { name: 'route', type: 'geometry' }

const setupTable = (...fields: FieldDefinition[]): TableDefinition => ({
    fields,
    indexes: [],
    api: false,
    public: null,
    roles: {},
    realtime: false
})

describe('viewOf', () => {
    it('shows the list when the table has no geometry field, even asked for the map', () => {
        expect(viewOf({ view: 'map' }, setupTable(TITLE))).toBe('list')
    })

    it('shows the map when asked for it and the table has a geometry field', () => {
        expect(viewOf({ view: 'map' }, setupTable(TITLE, PLACE))).toBe('map')
    })

    it('shows the list by default', () => {
        expect(viewOf({}, setupTable(TITLE, PLACE))).toBe('list')
    })
})

describe('mapFieldOf', () => {
    it('takes the field named in the query', () => {
        expect(mapFieldOf({ field: 'route' }, setupTable(PLACE, ROUTE))).toEqual(ROUTE)
    })

    it('takes the first geometry field when the query names none', () => {
        expect(mapFieldOf({}, setupTable(TITLE, PLACE, ROUTE))).toEqual(PLACE)
    })

    it('takes the first geometry field when the query names an unknown one', () => {
        expect(mapFieldOf({ field: 'missing' }, setupTable(TITLE, PLACE, ROUTE))).toEqual(PLACE)
    })

    it('gives no field without a geometry field', () => {
        expect(mapFieldOf({}, setupTable(TITLE))).toBeUndefined()
        expect(mapFieldOf({}, undefined)).toBeUndefined()
    })
})

describe('placeOf', () => {
    it('reads the zoom, the latitude and the longitude of the address', () => {
        expect(placeOf({ at: '5.00/46.000000/2.000000' })).toEqual({
            zoom: 5,
            latitude: 46,
            longitude: 2
        })
    })

    it.each([[''], ['1/2'], ['a/1/1'], ['1//2'], ['1/91/2'], ['1/2/181'], ['25/1/1'], ['-1/1/1']])(
        'reads no place from "%s"',
        (at) => {
            expect(placeOf({ at })).toBeNull()
        }
    )

    it('reads no place without an address', () => {
        expect(placeOf({})).toBeNull()
    })
})

describe('withPlace', () => {
    it('writes the zoom with 2 decimals and the coordinates with 6, keeping the rest of the query', () => {
        expect(
            withPlace({ view: 'map', field: 'place' }, { zoom: 5, latitude: 46, longitude: 2 })
        ).toEqual({ view: 'map', field: 'place', at: '5.00/46.000000/2.000000' })
    })

    it('rounds the zoom to 2 decimals and the coordinates to 6', () => {
        expect(withPlace({}, { zoom: 4.5, latitude: 46.1234567, longitude: 2 })).toEqual({
            at: '4.50/46.123457/2.000000'
        })
    })
})

describe('withView', () => {
    it('removes the view for the list', () => {
        expect(withView({ view: 'map', field: 'place' }, 'list')).toEqual({ field: 'place' })
    })

    it('sets the view for the map', () => {
        expect(withView({ field: 'place' }, 'map')).toEqual({ field: 'place', view: 'map' })
    })
})

describe('withField', () => {
    it('sets the field and drops the place, which belongs to the former field', () => {
        expect(
            withField({ view: 'map', field: 'place', at: '5.00/46.000000/2.000000' }, 'route')
        ).toEqual({ view: 'map', field: 'route' })
    })
})

describe('mapParams', () => {
    it('keeps only the view, the field and the place', () => {
        expect(
            mapParams({
                view: 'map',
                field: 'place',
                at: '5.00/46.000000/2.000000',
                q: 'x',
                limit: '3'
            })
        ).toEqual({ view: 'map', field: 'place', at: '5.00/46.000000/2.000000' })
    })
})
