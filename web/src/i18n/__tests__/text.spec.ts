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
        ],
        [
            'the shape a field takes',
            { path: 'a', code: 'shape', params: { shape: 'polygon' } },
            ['Attendu\u00a0: une géométrie de forme « Polygone », simple ou multiple.']
        ],
        [
            'the shape of a collection',
            { path: 'a', code: 'shape', params: { shape: 'geometrycollection' } },
            ['Attendu\u00a0: une collection de géométries (GeometryCollection).']
        ],
        [
            'the records in place with another shape',
            {
                path: 'fields.x',
                code: 'shape',
                params: { records: 2, shape: 'geometrycollection' }
            },
            ['2 enregistrements contiennent une autre forme que « Collection ».']
        ],
        [
            'the one record in place with another shape',
            {
                path: 'fields.x',
                code: 'shape',
                params: { records: 1, shape: 'geometrycollection' }
            },
            ['1 enregistrement contient une autre forme que « Collection ».']
        ],
        [
            'the records in place that take a file no more',
            { path: 'fields.x', code: 'accept', params: { records: 2 } },
            ['2 enregistrements contiennent un fichier que ce champ ne prendrait plus.']
        ],
        [
            'a value that is no GeoJSON geometry',
            { path: 'a', code: 'type', params: { type: 'geometry' } },
            [
                'La valeur doit être une géométrie GeoJSON\u00a0: deux ou trois nombres par position, des anneaux fermés, pas de collection dans une collection.'
            ]
        ]
    ])('gives %s', (_name, problem, expected) => {
        expect(problemTexts(problem)).toEqual(expected)
    })
})
