import { describe, expect, it } from 'vitest'
import type { FileColumn } from '@/api/dataFiles'
import type { FieldDefinition, FieldType } from '@/api/schema'
import { SIZES } from '@/views/records/recordGrid'
import { dataColumns, dataRows, fieldsOf, filterFields, sortNames } from '../dataColumns'

const setupField = (name: string, type: FieldType): FieldDefinition => ({ name, type })

const setupColumn = (name: string, type: FieldType, srid?: number | null): FileColumn => ({
    name,
    type,
    found: type,
    ...(srid !== undefined && { srid })
})

const FIELDS: FieldDefinition[] = [
    setupField('', 'text'),
    setupField('n', 'integer'),
    setupField('d', 'decimal'),
    setupField('t', 'text'),
    setupField('j', 'json')
]

describe('fieldsOf', () => {
    it('gives a geometry its srid when it is a number', () => {
        expect(fieldsOf([setupColumn('a', 'geometry', 2154)])).toEqual([
            { name: 'a', type: 'geometry', srid: 2154 }
        ])
    })

    it('gives no srid to a geometry without an EPSG code', () => {
        expect(fieldsOf([setupColumn('a', 'geometry', null)])[0]).not.toHaveProperty('srid')
    })

    it('gives no srid to a column that has none', () => {
        expect(fieldsOf([setupColumn('a', 'text')])[0]).not.toHaveProperty('srid')
    })
})

describe('filterFields', () => {
    it('does not offer a name with a bracket', () => {
        const fields = [
            setupField('a[0]', 'text'),
            setupField('b]', 'text'),
            setupField('c', 'text')
        ]

        expect(filterFields(fields).map(({ name }) => name)).toEqual(['c'])
    })

    it('does not offer a field left without operator, a required geometry', () => {
        const fields: FieldDefinition[] = [
            setupField('j', 'json'),
            { name: 'g', type: 'geometry', required: true }
        ]

        expect(filterFields(fields).map(({ name }) => name)).toEqual(['j'])
    })
})

describe('sortNames', () => {
    it('lists the names a sort can write, of the sortable types alone', () => {
        const fields = [
            setupField('', 'text'),
            setupField('a,b', 'text'),
            setupField('-c', 'text'),
            setupField('d', 'json'),
            setupField('e', 'geometry'),
            setupField('f', 'text'),
            setupField('g', 'integer')
        ]

        expect(sortNames(fields)).toEqual(['f', 'g'])
    })
})

describe('dataColumns', () => {
    it('titles a column named nothing "(sans nom)", not as an identifier', () => {
        expect(dataColumns(FIELDS)[0]).toMatchObject({
            id: '',
            label: '(sans nom)',
            ident: false,
            sortable: false
        })
    })

    it('makes numeric the integer and the decimal columns', () => {
        expect(dataColumns(FIELDS).map(({ numeric }) => numeric)).toEqual([
            false,
            true,
            true,
            false,
            false
        ])
    })

    it('makes sortable the columns the sort can name', () => {
        const sortable = dataColumns(FIELDS)
            .filter(({ sortable }) => sortable)
            .map(({ id }) => id)

        expect(sortable).toEqual(['n', 'd', 't'])
    })

    it('gives each column its label, type and size', () => {
        expect(dataColumns(FIELDS)[1]).toMatchObject({
            id: 'n',
            label: 'n',
            type: 'integer',
            size: SIZES.integer,
            ident: true,
            numeric: true,
            sortable: true
        })
    })
})

describe('dataRows', () => {
    it('keys each row by its rank', () => {
        const rows = dataRows([setupField('a', 'text')], [{ a: 'x' }, { a: 'y' }])

        expect(rows.map(({ id }) => id)).toEqual(['0', '1'])
    })

    it('shows the value of a name with a dot or a space', () => {
        const record = JSON.parse('{"a.b":"x","c d":"y"}')
        const [row] = dataRows([setupField('a.b', 'text'), setupField('c d', 'text')], [record])

        expect(row?.cells).toEqual({
            'a.b': { kind: 'text', text: 'x' },
            'c d': { kind: 'text', text: 'y' }
        })
    })

    it('shows the own value of a name the object inherits', () => {
        const record = JSON.parse('{"constructor":"z","__proto__":"w"}')
        const [row] = dataRows(
            [setupField('constructor', 'text'), setupField('__proto__', 'text')],
            [record]
        )

        expect(row?.cells.constructor).toEqual({ kind: 'text', text: 'z' })
        expect(row?.cells['__proto__']).toEqual({ kind: 'text', text: 'w' })
    })

    it('gives an empty cell to a row lacking a name the object inherits', () => {
        const [row] = dataRows(
            [setupField('constructor', 'text'), setupField('__proto__', 'text')],
            [{}]
        )

        expect(row?.cells.constructor).toEqual({ kind: 'empty' })
        expect(row?.cells['__proto__']).toEqual({ kind: 'empty' })
    })
})
