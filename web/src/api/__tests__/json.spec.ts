import { describe, expect, it } from 'vitest'
import { parseExactJson } from '@/api/json'

describe('parseExactJson', () => {
    it.each([
        '{"a":9007199254740993}',
        '{"a":[-9223372036854775808,1,1.5,"9007199254740993"]}',
        '{"a":{"b":9223372036854775807}}'
    ])('writes back %s as it was read', (text) => {
        expect(JSON.stringify(parseExactJson(text))).toBe(text)
    })

    it('reads the other numbers as numbers', () => {
        expect(parseExactJson('{"a":42,"b":-1.5,"c":1e3}')).toEqual({ a: 42, b: -1.5, c: 1000 })
    })
})
