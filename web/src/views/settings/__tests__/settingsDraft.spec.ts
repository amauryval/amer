import { describe, expect, it } from 'vitest'
import type { Problem } from '@/api/problems'
import { numericDefaults, type Settings } from '@/api/settings'
import { IGN_PHOTOS, IGN_PLAN, OPENFREEMAP } from '@/components/mapStyles'
import {
    type Background,
    changesOf,
    draftOf,
    fingerprintOf,
    type SettingsDraft
} from '@/views/settings/settingsDraft'

const HOSTED = 'https://example.org/style.json'
const saved: Settings = {
    ...numericDefaults,
    map_view: '',
    max_file_mb: 50,
    archive_every: 1,
    archive_at: '03:00',
    rate_limit: 300,
    map_style: OPENFREEMAP
}
const typed = (given: Partial<SettingsDraft> = {}): SettingsDraft => ({
    ...draftOf(saved),
    ...given
})

describe('draftOf', () => {
    it('reads a limit of 0 as off, with no number', () => {
        expect(draftOf({ ...saved, rate_limit: 0 })).toMatchObject({
            max_file_mb: '50',
            archive_every: '1',
            archive_at: '03:00',
            limited: false,
            rate_limit: '',
            background: 'openFreeMap',
            address: ''
        })
    })

    it('reads a positive limit as on, with its number', () => {
        expect(draftOf(saved)).toMatchObject({
            max_file_mb: '50',
            archive_every: '1',
            archive_at: '03:00',
            limited: true,
            rate_limit: '300',
            background: 'openFreeMap',
            address: ''
        })
    })

    it.each<[string, string, Background]>([
        ['openFreeMap', OPENFREEMAP, 'openFreeMap'],
        ['ignPlan', IGN_PLAN, 'ignPlan'],
        ['ignPhotos', IGN_PHOTOS, 'ignPhotos'],
        ['none', '', 'none']
    ])(
        'reads the address of %s as its choice, with no address typed',
        (_name, map_style, choice) => {
            expect(draftOf({ ...saved, map_style })).toMatchObject({
                background: choice,
                address: ''
            })
        }
    )

    it('reads another address as the choice other, with that address', () => {
        expect(draftOf({ ...saved, map_style: HOSTED })).toMatchObject({
            background: 'other',
            address: HOSTED
        })
    })
})

describe('fingerprintOf', () => {
    it('ignores the number of a limit that is off', () => {
        expect(fingerprintOf(typed({ limited: false, rate_limit: '80' }))).toBe(
            fingerprintOf(typed({ limited: false, rate_limit: '' }))
        )
    })

    it('ignores the address typed unless the choice is other', () => {
        expect(fingerprintOf(typed({ background: 'ignPlan', address: HOSTED }))).toBe(
            fingerprintOf(typed({ background: 'ignPlan', address: '' }))
        )
    })

    it('tells apart the addresses typed for other', () => {
        expect(fingerprintOf(typed({ background: 'other', address: HOSTED }))).not.toBe(
            fingerprintOf(typed({ background: 'other', address: 'https://example.org/b.json' }))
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

    it('sends the background changed, as its address', () => {
        expect(changesOf(saved, typed({ background: 'ignPlan' }))).toEqual({
            values: { map_style: IGN_PLAN },
            problems: []
        })
    })

    it('sends none as an empty address', () => {
        expect(changesOf(saved, typed({ background: 'none' }))).toEqual({
            values: { map_style: '' },
            problems: []
        })
    })

    it('sends the address typed for other, trimmed', () => {
        expect(changesOf(saved, typed({ background: 'other', address: ` ${HOSTED} ` }))).toEqual({
            values: { map_style: HOSTED },
            problems: []
        })
    })

    it('sends nothing for the saved address typed for other, trimmed', () => {
        expect(
            changesOf(saved, typed({ background: 'other', address: ` ${OPENFREEMAP} ` }))
        ).toEqual({ values: {}, problems: [] })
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
        ],
        [
            'an empty address for another background',
            { background: 'other', address: '' },
            { path: 'map_style', code: 'required', params: {} }
        ],
        [
            'an address not starting with https://',
            { background: 'other', address: 'http://example.org/style.json' },
            { path: 'map_style', code: 'pattern', params: {} }
        ]
    ])('refuses %s, and sends nothing of it', (_name, given, problem) => {
        expect(changesOf(saved, typed(given))).toEqual({ values: {}, problems: [problem] })
    })
})
