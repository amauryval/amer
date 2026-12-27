import { describe, expect, it } from 'vitest'
import { errorText, NAME_PATTERN, problemTexts } from '@/i18n/text'

describe('errorText', () => {
    it.each([
        ['unreachable', 'Le serveur ne répond pas.'],
        ['unavailable', 'Le service ne répond pas pour le moment.'],
        ['internal', 'Le serveur a rencontré une erreur.'],
        ['host_refused', 'L’instance ne répond pas à cette adresse.'],
        ['teapot', 'Une erreur est survenue.']
    ])('gives the message of the code %s', (code, message) => {
        expect(errorText(code)).toBe(message)
    })
})

describe('problemTexts', () => {
    it.each([
        [
            'the format of a name in words',
            { path: 'fields.A', code: 'pattern', params: { pattern: NAME_PATTERN } },
            [expect.stringContaining('en commençant par une lettre')]
        ],
        [
            'another format as it is',
            { path: 'a', code: 'pattern', params: { pattern: '[a-z]+' } },
            [expect.stringContaining('[a-z]+')]
        ],
        [
            'the name of a type',
            { path: 'a', code: 'type', params: { type: 'integer' } },
            [expect.stringContaining('Nombre entier')]
        ],
        [
            'the allowed values',
            { path: 'a', code: 'values', params: { values: ['x', 2] } },
            [expect.stringContaining('x, 2')]
        ],
        [
            'the records in place that break it',
            { path: 'a', code: 'required', params: { records: 1 } },
            ['Obligatoire.', '1 enregistrement ne le respecte pas.']
        ],
        [
            'a general message for a code it does not know',
            { path: 'a', code: 'teapot', params: {} },
            ['Une erreur est survenue.']
        ]
    ])('gives %s', (_name, problem, expected) => {
        expect(problemTexts(problem)).toEqual(expected)
    })
})
