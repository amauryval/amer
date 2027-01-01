import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Problem } from '@/api/problems'
import { numericDefaults, type Settings } from '@/api/settings'
import { IGN_PHOTOS, IGN_PLAN, OPENFREEMAP } from '@/components/mapStyles'
import { t } from '@/i18n/text'
import type { MessageKey } from '@/i18n/keys'
import { NAV_ENTRIES } from '@/router'
import { jsonResponse } from '@/test/fixtures'
import type { Answer } from '@/test/records'
import {
    type Asked,
    byLabel,
    dialog,
    isShown,
    makeSchema,
    openPage,
    press,
    readsOf,
    screenText,
    serveSchema,
    type
} from '@/test/server'
import { forgetMaxFileBytes, maxFileBytes } from '@/views/records/fileLimit'

const SAVED: Settings = {
    ...numericDefaults,
    map_view: '',
    max_file_mb: 50,
    archive_every: 1,
    archive_at: '03:00',
    rate_limit: 300,
    map_style: OPENFREEMAP
}
const MAX = 'Taille maximale d’un fichier'
const DAYS = 'Nombre de jours entre deux archives'
const ARCHIVE = 'Heure de l’archive'
const LIMITED = 'Limiter les demandes générales'
const RATE = 'Demandes par minute et par adresse'
const KEEP_DAYS = 'Jours avec une archive automatique à conserver'
const BACKGROUND = 'Fond de carte'
const ADDRESS = 'Adresse du fond de carte'
const HOSTED = 'https://example.org/style.json'
const ADDRESS_ERROR =
    'Une adresse https complète, avec un nom d’hôte simple, sans espace ni identifiant de connexion.'
const SAVE = 'Enregistrer'
const PATH = '/api/settings'

const accepting: Answer = ({ method, body }) =>
    method === 'PATCH' ? jsonResponse({ ...SAVED, ...(body as Partial<Settings>) }) : undefined

const valueOf = (label: string) => (byLabel(label) as HTMLInputElement).value
const isOn = (label: string) => (byLabel(label) as HTMLInputElement).checked
const saveDisabled = () => (byLabel(SAVE) as HTMLButtonElement).disabled
const fieldOf = (label: string) => byLabel(label).closest('fieldset')?.textContent ?? ''
const describedBy = (label: string) => {
    const id = byLabel(label).getAttribute('aria-describedby')
    return id ? document.getElementById(id)?.textContent : null
}
const sent = (body: object) => ({ method: 'PATCH', url: PATH, body })

const setupSettings = () => {
    let mounted: VueWrapper | undefined

    beforeEach(() => forgetMaxFileBytes())
    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    return async (answer: Answer = () => undefined, current: Settings = SAVED) => {
        const server = serveSchema(
            makeSchema(),
            (asked: Asked) =>
                answer(asked) ??
                (asked.method === 'GET' && asked.url === PATH ? jsonResponse(current) : undefined)
        )
        const { router, wrapper } = await openPage('/settings')
        mounted = wrapper
        return { ...server, router }
    }
}

describe('SettingsView', () => {
    const open = setupSettings()

    it('is the navigation entry before the documentation, under « Réglages »', () => {
        expect(NAV_ENTRIES.at(-1)?.name).toBe('help')
        expect(NAV_ENTRIES.at(-2)?.name).toBe('settings')
        expect(t('settings.title')).toBe('Réglages')
    })

    describe('the read', () => {
        it('shows the message of a failed read, and reads again on retry', async () => {
            let fails = true
            const { asked } = await open(({ method, url }) =>
                fails && method === 'GET' && url === PATH
                    ? jsonResponse({ code: 'internal' }, 500)
                    : undefined
            )
            expect(screenText()).toContain('Le serveur a rencontré une erreur.')

            fails = false
            await press('Réessayer')
            expect(readsOf(asked, PATH)).toBe(2)
            expect(valueOf(MAX)).toBe('50')
        })

        it('fills the fields with the saved values', async () => {
            await open()

            expect(valueOf(MAX)).toBe('50')
            expect(valueOf(DAYS)).toBe('1')
            expect(valueOf(ARCHIVE)).toBe('03:00')
            expect(isOn(LIMITED)).toBe(true)
            expect(valueOf(RATE)).toBe('300')
        })

        it('shows the switch off and no number field for a limit of 0', async () => {
            await open(undefined, { ...SAVED, rate_limit: 0 })

            expect(isOn(LIMITED)).toBe(false)
            expect(isShown(RATE)).toBe(false)
        })

        it.each<[string, MessageKey]>([
            [MAX, 'settings.maxFileHint'],
            [DAYS, 'settings.cadenceHint'],
            [ARCHIVE, 'settings.cadenceHint'],
            [RATE, 'settings.rateLimitHint']
        ])('ties the hint of the field %s to it', async (label, key) => {
            await open()

            expect(describedBy(label)).toBe(t(key))
        })
    })

    describe('saving', () => {
        it('is disabled until a value changes', async () => {
            await open()
            expect(saveDisabled()).toBe(true)

            await type(MAX, '80')
            expect(saveDisabled()).toBe(false)
        })

        it('has no change when the switch goes off and on again on the saved number', async () => {
            await open(undefined, { ...SAVED, rate_limit: 120 })
            await press(LIMITED)
            await press(LIMITED)

            expect(valueOf(RATE)).toBe('120')
            expect(saveDisabled()).toBe(true)
        })

        it('saves with Ctrl+S', async () => {
            const { changes } = await open(accepting)
            await type(MAX, '80')
            document.body.dispatchEvent(
                new KeyboardEvent('keydown', { key: 's', ctrlKey: true, bubbles: true })
            )
            await flushPromises()

            expect(changes()).toEqual([sent({ max_file_mb: 80 })])
        })

        it('sends only the size changed, as a number', async () => {
            const { changes } = await open(accepting)
            await type(MAX, '80')
            await press(SAVE)

            expect(changes()).toEqual([sent({ max_file_mb: 80 })])
        })

        it('previews a decrease in archive retention before saving', async () => {
            const outdated = '20260101T030000Z-night.zip'
            const { asked } = await open((request) =>
                request.url === '/api/settings/retention'
                    ? jsonResponse({ disk: [outdated], storage: [], storage_error: false })
                    : accepting(request)
            )
            await type(KEEP_DAYS, '2')
            await press(SAVE)

            expect(screenText()).toContain(outdated)
            expect(asked.filter(({ method }) => method === 'PATCH')).toEqual([])
            const confirm = [...document.querySelectorAll('button')].find(
                (button) => button.textContent?.trim() === 'Enregistrer la conservation'
            )
            expect(confirm).toBeDefined()
            confirm?.click()
            await flushPromises()
            expect(asked.filter(({ method }) => method === 'PATCH')).toEqual([
                sent({ archive_keep_days: 2 })
            ])
        })

        it('refreshes the archive preview after the proposal changes', async () => {
            const { asked } = await open((request) =>
                request.url === '/api/settings/retention'
                    ? jsonResponse({ disk: [], storage: [], storage_error: true })
                    : accepting(request)
            )
            await type(KEEP_DAYS, '2')
            await press(SAVE)
            expect(screenText()).toContain('Le stockage distant est inaccessible.')

            await type(KEEP_DAYS, '3')
            expect(screenText()).not.toContain('Enregistrer la conservation')
            await press(SAVE)
            expect(asked.filter(({ url }) => url === '/api/settings/retention')).toEqual([
                { method: 'POST', url: '/api/settings/retention', body: { archive_keep_days: 2 } },
                { method: 'POST', url: '/api/settings/retention', body: { archive_keep_days: 3 } }
            ])
            expect(asked.filter(({ method }) => method === 'PATCH')).toEqual([])
        })

        it('saves a tile quota while the general request limit is off', async () => {
            const { changes } = await open(accepting, { ...SAVED, rate_limit: 0 })
            const details = [...document.querySelectorAll('details')].find(
                (element) =>
                    element.querySelector('summary')?.textContent?.trim() === 'Limites par adresse'
            )
            expect(details).toBeDefined()
            if (details) details.open = true

            await type('Tuiles et descriptions par minute', '2400')
            await press(SAVE)
            expect(changes()).toEqual([sent({ tile_rate: 2400 })])
        })

        it('sends a limit of 0 when the switch goes off', async () => {
            const { changes } = await open(accepting)
            await press(LIMITED)
            await press(SAVE)

            expect(changes()).toEqual([sent({ rate_limit: 0 })])
        })

        it('proposes 300 when the switch goes on, and sends it', async () => {
            const { changes } = await open(accepting, { ...SAVED, rate_limit: 0 })
            await press(LIMITED)
            expect(valueOf(RATE)).toBe('300')

            await press(SAVE)
            expect(changes()).toEqual([sent({ rate_limit: 300 })])
        })

        it('refills from the answer, disables save, and says the change applies now', async () => {
            await open(accepting)
            await type(MAX, '80')
            await press(SAVE)

            expect(valueOf(MAX)).toBe('80')
            expect(saveDisabled()).toBe(true)
            expect(screenText()).toContain(t('settings.saved'))
        })

        it('reads the file size limit again once saved', async () => {
            const { asked } = await open(accepting)
            await maxFileBytes()
            await type(MAX, '80')
            await press(SAVE)
            await maxFileBytes()

            expect(readsOf(asked, '/api/status')).toBe(2)
        })

        it('says there is nothing to save when only the spelling of the number changed', async () => {
            const { changes } = await open(accepting)
            await type(MAX, '050')
            await press(SAVE)

            expect(changes()).toEqual([])
            expect(screenText()).toContain('Rien à enregistrer.')
        })
    })

    describe('refusals before sending', () => {
        it('says an empty field is required, under it, and sends nothing', async () => {
            const { changes } = await open(accepting)
            await type(MAX, '')
            await press(SAVE)

            expect(fieldOf(MAX)).toContain('Obligatoire.')
            expect(changes()).toEqual([])
        })

        it.each([['abc'], ['1.5']])(
            'says %s is not an integer, under the field, and sends nothing',
            async (text) => {
                const { changes } = await open(accepting)
                await type(MAX, text)
                await press(SAVE)

                expect(fieldOf(MAX)).toContain(
                    'Ce n’est pas une valeur du type «\u00a0Nombre entier\u00a0».'
                )
                expect(changes()).toEqual([])
            }
        )

        it('says a limit switched on cannot be 0, and sends nothing', async () => {
            const { changes } = await open(accepting)
            await type(RATE, '0')
            await press(SAVE)

            expect(fieldOf(RATE)).toContain('Au minimum 60.')
            expect(document.activeElement).toBe(byLabel(RATE))
            expect(changes()).toEqual([])
        })
    })

    describe('refusals of the server', () => {
        it('shows a refused field under it, until it is typed again', async () => {
            const problems = [{ path: 'max_file_mb', code: 'max', params: { max: 10240 } }]
            const { changes } = await open(({ method }) =>
                method === 'PATCH'
                    ? jsonResponse({ code: 'invalid', params: { problems } }, 400)
                    : undefined
            )
            await type(MAX, '20000')
            await press(SAVE)
            expect(fieldOf(MAX)).toContain('Au maximum 10240.')
            expect(changes()).toHaveLength(1)

            await type(MAX, '60')
            expect(fieldOf(MAX)).not.toContain('Au maximum 10240.')
        })

        it('shows another failure in an alert above the form', async () => {
            await open(({ method }) =>
                method === 'PATCH' ? jsonResponse({ code: 'internal' }, 500) : undefined
            )
            await type(MAX, '80')
            await press(SAVE)

            expect(document.querySelector('[role="alert"]')?.textContent).toContain(
                'Le serveur a rencontré une erreur.'
            )
        })
    })

    describe('the map background', () => {
        const refusing =
            (problems: Problem[]): Answer =>
            ({ method }) =>
                method === 'PATCH'
                    ? jsonResponse({ code: 'invalid', params: { problems } }, 400)
                    : undefined

        it('shows the saved choice, with no address for a named background', async () => {
            await open()

            expect(valueOf(BACKGROUND)).toBe('openFreeMap')
            expect(isShown(ADDRESS)).toBe(false)
        })

        it('fills the address with the saved one when it is none of the named', async () => {
            await open(undefined, { ...SAVED, map_style: HOSTED })

            expect(valueOf(BACKGROUND)).toBe('other')
            expect(valueOf(ADDRESS)).toBe(HOSTED)
        })

        it('shows the address only for « Autre adresse »', async () => {
            await open()
            await type(BACKGROUND, 'other')

            expect(byLabel(BACKGROUND).textContent).toContain(t('settings.backgrounds.other'))
            expect(isShown(ADDRESS)).toBe(true)

            await type(BACKGROUND, 'none')
            expect(isShown(ADDRESS)).toBe(false)
        })

        it('shows the hint that the provider sees the address of the device', async () => {
            await open()

            expect(describedBy(BACKGROUND)).toBe(t('settings.backgroundHint'))
        })

        it.each<[string, string]>([
            ['ignPlan', IGN_PLAN],
            ['ignPhotos', IGN_PHOTOS]
        ])('sends only the map style %s, with its address', async (choice, address) => {
            const { changes } = await open(accepting)
            await type(BACKGROUND, choice)
            await press(SAVE)

            expect(changes()).toEqual([sent({ map_style: address })])
        })

        it('sends the address typed for other', async () => {
            const { changes } = await open(accepting)
            await type(BACKGROUND, 'other')
            await type(ADDRESS, HOSTED)
            await press(SAVE)

            expect(changes()).toEqual([sent({ map_style: HOSTED })])
        })

        it('sends an empty address for none', async () => {
            const { changes } = await open(accepting)
            await type(BACKGROUND, 'none')
            await press(SAVE)

            expect(changes()).toEqual([sent({ map_style: '' })])
        })

        it('says an empty address is required, under it, and sends nothing', async () => {
            const { changes } = await open(accepting)
            await type(BACKGROUND, 'other')
            await press(SAVE)

            expect(fieldOf(ADDRESS)).toContain('Obligatoire.')
            expect(changes()).toEqual([])
        })

        it('says an address not starting with https:// is refused, and sends nothing', async () => {
            const { changes } = await open(accepting)
            await type(BACKGROUND, 'other')
            await type(ADDRESS, 'http://example.org/style.json')
            await press(SAVE)

            expect(fieldOf(ADDRESS)).toContain(ADDRESS_ERROR)
            expect(changes()).toEqual([])
        })

        it('shows a server refusal of the address as the sentence, never its expression', async () => {
            const pattern = '^https://\\S+$'
            const { changes } = await open(
                refusing([{ path: 'map_style', code: 'pattern', params: { pattern } }])
            )
            await type(BACKGROUND, 'other')
            await type(ADDRESS, HOSTED)
            await press(SAVE)

            expect(fieldOf(ADDRESS)).toContain(ADDRESS_ERROR)
            expect(fieldOf(ADDRESS)).not.toContain(pattern)
            expect(changes()).toHaveLength(1)
        })

        it('shows a server refusal of the type of the address under it', async () => {
            await open(refusing([{ path: 'map_style', code: 'type', params: { type: 'url' } }]))
            await type(BACKGROUND, 'other')
            await type(ADDRESS, HOSTED)
            await press(SAVE)

            expect(fieldOf(ADDRESS)).toContain('Ce n’est pas une valeur du type')
        })
    })

    describe('The archives are said as a sentence, every so many days at an hour.', () => {
        const sentence = () => {
            const fieldset = byLabel(DAYS).closest('fieldset') as HTMLFieldSetElement
            const copy = fieldset.cloneNode(true) as HTMLFieldSetElement
            const values = [...fieldset.querySelectorAll('input')].map((input) => input.value)
            copy.querySelectorAll('input').forEach((input, position) => {
                input.replaceWith(` ${values[position] ?? ''} `)
            })
            return [...copy.querySelectorAll('div > span')]
                .map((span) => span.textContent)
                .join(' ')
                .replace(/\s+/g, ' ')
                .trim()
        }

        it('reads the row as every so many days at an hour, in the server time', async () => {
            await open()

            expect(sentence()).toContain('Tous les 1 jours à 03:00 heure du serveur')
        })

        it('sends the number of days as a number, alone when it alone changed', async () => {
            const { changes } = await open(accepting)
            await type(DAYS, '2')
            await press(SAVE)

            expect(changes()).toEqual([sent({ archive_every: 2 })])
        })

        it.each<[string, string, string]>([
            ['an empty number', '', 'Obligatoire.'],
            [
                'a number not whole',
                '1,5',
                'Ce n’est pas une valeur du type «\u00a0Nombre entier\u00a0».'
            ],
            ['a word', 'deux', 'Ce n’est pas une valeur du type «\u00a0Nombre entier\u00a0».']
        ])('says %s is refused under the row, and sends nothing', async (_, text, message) => {
            const { changes } = await open(accepting)
            await type(DAYS, text)
            await press(SAVE)

            expect(fieldOf(DAYS)).toContain(`Nombre de jours\u00a0: ${message}`)
            expect(changes()).toEqual([])
        })

        it('shows the server refusal of the number of days under the row, marks only that input', async () => {
            const problems = [{ path: 'archive_every', code: 'max', params: { max: 30 } }]
            const { changes } = await open(({ method }) =>
                method === 'PATCH'
                    ? jsonResponse({ code: 'invalid', params: { problems } }, 400)
                    : undefined
            )
            await type(DAYS, '31')
            await press(SAVE)

            expect(fieldOf(DAYS)).toContain('Nombre de jours\u00a0: Au maximum 30.')
            expect(byLabel(DAYS).getAttribute('aria-invalid')).toBe('true')
            expect(byLabel(ARCHIVE).getAttribute('aria-invalid')).toBe('false')
            expect(changes()).toHaveLength(1)
        })
    })

    describe('leaving', () => {
        it('restores the saved values with the undo', async () => {
            await open()
            await type(MAX, '80')
            await press('Annuler les modifications')

            expect(valueOf(MAX)).toBe('50')
            expect(saveDisabled()).toBe(true)
        })

        it('asks before leaving what is not saved', async () => {
            const { router } = await open()
            await type(MAX, '80')
            void router.push('/state')
            await flushPromises()

            expect(dialog()?.textContent).toContain(t('confirm.discard'))
            expect(router.currentRoute.value.fullPath).toBe('/settings')
        })
    })
})
