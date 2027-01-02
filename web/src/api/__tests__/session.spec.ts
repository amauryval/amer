import { describe, expect, it } from 'vitest'
import { displayName, isSimulated, loginUrl, type Session } from '@/api/session'

const USER = { provider: 'github', id: '7' }
const EMAIL = 'ada@example.test'

describe('loginUrl', () => {
    it('encodes the address to return to, base and query included', () => {
        expect(loginUrl('/admin/nope?a=1')).toBe(
            '/api/auth/login?return_to=%2Fadmin%2Fnope%3Fa%3D1'
        )
    })
})

describe('displayName', () => {
    it.each<[string, Session, string]>([
        [
            'the profile name',
            {
                logged_in: true,
                authorized: true,
                user: USER,
                profile: { name: 'Ada', username: 'ada', email: EMAIL }
            },
            'Ada'
        ],
        [
            'the username',
            {
                logged_in: true,
                authorized: true,
                user: USER,
                profile: { username: 'ada', email: EMAIL }
            },
            'ada'
        ],
        [
            'the email',
            { logged_in: true, authorized: true, user: USER, profile: { email: EMAIL } },
            EMAIL
        ],
        ['the user id', { logged_in: true, authorized: true, user: USER }, '7']
    ])('gives %s when it is there', (_, session, name) => {
        expect(displayName(session)).toBe(name)
    })
})

describe('isSimulated', () => {
    it.each([
        ['demo', true],
        ['github', false]
    ])('is true only for the demo provider, given %s', (provider, simulated) => {
        expect(
            isSimulated({ logged_in: true, authorized: true, user: { provider, id: '1' } })
        ).toBe(simulated)
    })

    it('is false without a user', () => {
        expect(isSimulated({ logged_in: false, authorized: false })).toBe(false)
    })
})
