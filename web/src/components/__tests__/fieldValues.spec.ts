import { describe, expect, it } from 'vitest'
import { parseExactJson } from '@/api/json'
import type { FieldType } from '@/api/schema'
import { parseValue, toText } from '@/components/fieldValues'

const typed: [FieldType, string, unknown][] = [
    ['text', '', null],
    ['text', ' a ', ' a '],
    ['integer', '12', 12],
    ['integer', ' +12 ', 12],
    ['decimal', '-1.5', -1.5],
    ['decimal', '1e3', 1000],
    ['boolean', 'true', true],
    ['boolean', 'false', false],
    ['date', '2026-01-31', '2026-01-31'],
    ['json', '{"a":[1]}', { a: [1] }],
    ['json', 'null', null],
    ['geometry', '', null],
    ['geometry', '{"type":"Point","coordinates":[2,48]}', { type: 'Point', coordinates: [2, 48] }]
]

const refused: [FieldType, string][] = [
    ['integer', '1.5'],
    ['integer', 'x'],
    ['decimal', '1,5'],
    ['decimal', '1e999'],
    ['boolean', 'yes'],
    ['json', '{a}'],
    ['geometry', '{type}']
]

describe('parseValue', () => {
    it.each(typed)('reads a %s typed %j', (type, text, value) => {
        expect(parseValue(type, text)).toEqual({ ok: true, value })
    })

    it.each(refused)('refuses a %s typed %j', (type, text) => {
        expect(parseValue(type, text)).toEqual({ ok: false })
    })

    it('keeps an integer beyond what a number holds', () => {
        const parsed = parseValue('integer', '9007199254740993')

        expect(JSON.stringify(parsed)).toBe('{"ok":true,"value":9007199254740993}')
    })
})

describe('toText', () => {
    it.each<[FieldType, unknown, string]>([
        ['text', null, ''],
        ['text', undefined, ''],
        ['boolean', false, 'false'],
        ['decimal', 1.5, '1.5'],
        ['json', { a: 1 }, '{"a":1}'],
        ['json', 'a', '"a"'],
        [
            'geometry',
            { type: 'Point', coordinates: [2, 48] },
            '{"type":"Point","coordinates":[2,48]}'
        ],
        ['integer', parseExactJson('9007199254740993'), '9007199254740993']
    ])('writes a %s', (type, value, text) => {
        expect(toText(type, value)).toBe(text)
    })
})
