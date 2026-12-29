import { describe, expect, it } from 'vitest'
import type { Problem } from '@/api/problems'
import type { Settings } from '@/api/settings'
import {
    changesOf,
    draftOf,
    fingerprintOf,
    type SettingsDraft
} from '@/views/settings/settingsDraft'

const saved: Settings = { max_file_mb: 50, archive_every: 1, archive_at: '03:00', rate_limit: 300 }
const typed = (given: Partial<SettingsDraft> = {}): SettingsDraft => ({
    ...draftOf(saved),
    ...given
})

describe('draftOf', () => {
    it('reads a limit of 0 as off, with no number', () => {
        expect(draftOf({ ...saved, rate_limit: 0 })).toEqual({
            max_file_mb: '50',
            archive_every: '1',
            archive_at: '03:00',
            limited: false,
            rate_limit: ''
        })
    })

    it('reads a positive limit as on, with its number', () => {
        expect(draftOf(saved)).toEqual({
            max_file_mb: '50',
            archive_every: '1',
            archive_at: '03:00',
            limited: true,
            rate_limit: '300'
        })
    })
})

describe('fingerprintOf', () => {
    it('ignores the number of a limit that is off', () => {
        expect(fingerprintOf(typed({ limited: false, rate_limit: '80' }))).toBe(
            fingerprintOf(typed({ limited: false, rate_limit: '' }))
        )
    })
})

describe('changesOf', () => {
    it('sends nothing when nothing changed', () => {
        expect(changesOf(saved, draftOf(saved))).toEqual({ values: {}, problems: [] })
    })

    it('reads a size spelt with leading zeros as the same number', () => {
        expect(changesOf(saved, typed({ max_file_mb: '050' }))).toEqual({
            values: {},
            problems: []
        })
    })

    it('sends the size changed as a number', () => {
        expect(changesOf(saved, typed({ max_file_mb: '80' }))).toEqual({
            values: { max_file_mb: 80 },
            problems: []
        })
    })

    it('sends the days between two archives changed as a number, alone', () => {
        expect(changesOf(saved, typed({ archive_every: '2' }))).toEqual({
            values: { archive_every: 2 },
            problems: []
        })
    })

    it('sends the time changed', () => {
        expect(changesOf(saved, typed({ archive_at: '04:30' }))).toEqual({
            values: { archive_at: '04:30' },
            problems: []
        })
    })

    it('sends a limit of 0 when the switch is off', () => {
        expect(changesOf(saved, typed({ limited: false }))).toEqual({
            values: { rate_limit: 0 },
            problems: []
        })
    })

    it('sends the limit typed, trimmed, when the switch is on', () => {
        expect(changesOf(saved, typed({ limited: true, rate_limit: ' 120 ' }))).toEqual({
            values: { rate_limit: 120 },
            problems: []
        })
    })

    it.each<[string, Partial<SettingsDraft>, Problem]>([
        [
            'an empty size',
            { max_file_mb: '' },
            { path: 'max_file_mb', code: 'required', params: {} }
        ],
        [
            'a size that is not a number',
            { max_file_mb: 'abc' },
            { path: 'max_file_mb', code: 'type', params: { type: 'integer' } }
        ],
        [
            'a size that is not whole',
            { max_file_mb: '1.5' },
            { path: 'max_file_mb', code: 'type', params: { type: 'integer' } }
        ],
        [
            'an empty number of days',
            { archive_every: '' },
            { path: 'archive_every', code: 'required', params: {} }
        ],
        [
            'a number of days that is not whole',
            { archive_every: '1,5' },
            { path: 'archive_every', code: 'type', params: { type: 'integer' } }
        ],
        [
            'a number of days spelt as a word',
            { archive_every: 'deux' },
            { path: 'archive_every', code: 'type', params: { type: 'integer' } }
        ],
        ['an empty time', { archive_at: '' }, { path: 'archive_at', code: 'required', params: {} }],
        [
            'an empty limit while on',
            { rate_limit: '' },
            { path: 'rate_limit', code: 'required', params: {} }
        ],
        [
            'a limit of 0 while on',
            { rate_limit: '0' },
            { path: 'rate_limit', code: 'min', params: { min: 60 } }
        ]
    ])('refuses %s, and sends nothing of it', (_name, given, problem) => {
        expect(changesOf(saved, typed(given))).toEqual({ values: {}, problems: [problem] })
    })
})
