import { describe, expect, it } from 'vitest'
import { errorText } from '@/i18n/text'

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
