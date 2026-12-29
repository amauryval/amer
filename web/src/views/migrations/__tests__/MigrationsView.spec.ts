import type { VueWrapper } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { Migration } from '@/api/migrations'
import { jsonResponse } from '@/test/fixtures'
import {
    aMigration,
    aMigrationList,
    migrationReads,
    setupMigrationsPage,
    SQL
} from '@/test/migrations'
import { byLabel, dialog, isShown, NBSP, press, readsOf, screenText, sentOf } from '@/test/server'

const LATEST = '20261229-161205_items_rename_nom_to_titre.sql'
const ADDED = '20261228-100000_items_add_tags.sql'
const CREATED = '20261227-090000_items_create.sql'
const GATHER = 'Regrouper jusqu’ici'
const WAITING_ONE = `La prochaine mise à jour s’arrêtera sans elle${NBSP}: téléchargez-la pour la mettre dans le dépôt.`
const WAITING_SEVERAL = `La prochaine mise à jour s’arrêtera sans elles${NBSP}: téléchargez chacune pour la mettre dans le dépôt.`
const GATHER_QUESTION =
    'Les 2 dernières migrations deviennent un seul fichier. Aucune autre instance ne doit les avoir déjà appliquées.'

const madeHereMissing = (name: string) => aMigration({ name, origin: 'admin', missing: true })

const gatherable = aMigrationList({
    written: true,
    applied: [
        aMigration({ name: LATEST }),
        aMigration({ name: ADDED, origin: 'admin' }),
        aMigration({ name: CREATED })
    ]
})

const titlesOf = (wrapper: VueWrapper, selector: string) =>
    wrapper.findAll(selector).map((element) => element.text())

const rowText = (wrapper: VueWrapper) => wrapper.get('article').text()

describe('the migrations page', () => {
    const openMigrations = setupMigrationsPage()

    it('says no migration is given, and lists none', async () => {
        const { wrapper } = await openMigrations([
            aMigrationList({ given: false, applied: [aMigration()] })
        ])

        expect(screenText()).toContain('Aucune migration donnée')
        expect(screenText()).not.toContain('Aucune migration appliquée')
        expect(titlesOf(wrapper, 'article h3')).toEqual([])
    })

    it('says no migration is applied when none is', async () => {
        await openMigrations([aMigrationList()])

        expect(screenText()).toContain('Aucune migration appliquée')
        expect(screenText()).not.toContain('Aucune migration donnée')
    })

    it('shows the migrations to report first, the others in the order given', async () => {
        const { wrapper } = await openMigrations([
            aMigrationList({
                applied: [
                    aMigration({ name: LATEST }),
                    madeHereMissing(ADDED),
                    aMigration({ name: CREATED })
                ]
            })
        ])

        expect(titlesOf(wrapper, 'section h2')).toEqual(['À rapporter dans le dépôt', 'Appliquées'])
        expect(titlesOf(wrapper, 'article h3')).toEqual([
            'items_add_tags',
            'items_rename_nom_to_titre',
            'items_create'
        ])
    })

    it('shows no group without a migration to report', async () => {
        const { wrapper } = await openMigrations([aMigrationList({ applied: [aMigration()] })])

        expect(titlesOf(wrapper, 'section h2')).toEqual(['Appliquées'])
    })

    it.each<[string, Migration[], string]>([
        ['one', [madeHereMissing(ADDED)], WAITING_ONE],
        ['several', [madeHereMissing(ADDED), madeHereMissing(CREATED)], WAITING_SEVERAL]
    ])(
        'tells the next update stops without the migrations to report, %s',
        async (_, applied, text) => {
            await openMigrations([aMigrationList({ applied })])

            expect(screenText()).toContain(text)
        }
    )

    it.each<[string, Partial<Migration>, string]>([
        ['made here', { origin: 'admin' }, 'Faite ici'],
        ['from the application', { origin: 'file' }, 'De l’application']
    ])('says where a migration was made, %s', async (_, given, text) => {
        const { wrapper } = await openMigrations([aMigrationList({ applied: [aMigration(given)] })])

        expect(rowText(wrapper)).toContain(text)
    })

    it.each<[string, Partial<Migration>, boolean]>([
        ['missing', { missing: true }, true],
        ['present', { missing: false }, false]
    ])('tells whether a migration is absent from the application, %s', async (_, given, shown) => {
        const { wrapper } = await openMigrations([aMigrationList({ applied: [aMigration(given)] })])

        expect(rowText(wrapper).includes('Absente de l’application')).toBe(shown)
    })

    it('tells what a migration opened to the public', async () => {
        const { wrapper } = await openMigrations([
            aMigrationList({ applied: [aMigration({ opened: ['items', 'items.titre'] })] })
        ])

        expect(rowText(wrapper)).toContain(`Ouvert au public${NBSP}: items, items.titre`)
    })

    it('tells nothing opened by a migration that opened nothing', async () => {
        const { wrapper } = await openMigrations([aMigrationList({ applied: [aMigration()] })])

        expect(rowText(wrapper)).not.toContain('Ouvert au public')
    })

    it('shows the slug of a migration, its full name in the title', async () => {
        const { wrapper } = await openMigrations([
            aMigrationList({ applied: [aMigration({ name: LATEST })] })
        ])

        expect(wrapper.get('article h3').text()).toBe('items_rename_nom_to_titre')
        expect(wrapper.get('article h3').attributes('title')).toBe(LATEST)
    })

    it('links a migration to its SQL, to download', async () => {
        await openMigrations([aMigrationList({ applied: [aMigration({ name: LATEST })] })])

        expect(byLabel('Télécharger').getAttribute('href')).toBe(`/api/migrations/${LATEST}`)
        expect(byLabel('Télécharger').getAttribute('download')).toBe(LATEST)
    })

    it('shows the SQL of a migration in a window titled by its file name', async () => {
        const { asked } = await openMigrations([
            aMigrationList({ applied: [aMigration({ name: LATEST })] })
        ])
        await press('Lire le SQL')

        expect(dialog()?.textContent).toContain(LATEST)
        expect(dialog()?.textContent).toContain(SQL)
        expect(readsOf(asked, `/api/migrations/${LATEST}`)).toBe(1)
    })

    it('tells why the SQL of a migration cannot be read', async () => {
        await openMigrations(
            [aMigrationList({ applied: [aMigration()] })],
            undefined,
            jsonResponse({ code: 'internal' }, 500)
        )
        await press('Lire le SQL')

        expect(dialog()?.textContent).toContain('Le serveur a rencontré une erreur.')
    })

    it('offers to gather every migration but the latest, when the instance writes them', async () => {
        await openMigrations([gatherable])

        expect(document.querySelectorAll(`[aria-label="${GATHER}"]`)).toHaveLength(2)
    })

    it('offers no gathering when the instance writes none', async () => {
        await openMigrations([aMigrationList({ applied: gatherable.applied })])

        expect(isShown(GATHER)).toBe(false)
    })

    it('asks before a gathering, and sends nothing when cancelled', async () => {
        const { asked } = await openMigrations([gatherable, gatherable])
        await press(GATHER)

        expect(dialog()?.textContent).toContain(GATHER_QUESTION)
        await press('Annuler')

        expect(sentOf(asked)).toEqual([])
        expect(migrationReads(asked)).toBe(1)
    })

    it('gathers up to the migration clicked, then reads the list again', async () => {
        const { asked } = await openMigrations([gatherable, gatherable])
        await press(GATHER)
        await press('Confirmer')

        expect(asked.find(({ method }) => method === 'POST')?.body).toEqual({ from: ADDED })
        expect(screenText()).toContain('Migrations regroupées.')
        expect(migrationReads(asked)).toBe(2)
    })

    it('counts the migrations gathered in the whole list, waiting ones included', async () => {
        await openMigrations([
            aMigrationList({
                written: true,
                applied: [
                    aMigration({ name: LATEST }),
                    madeHereMissing(ADDED),
                    aMigration({ name: CREATED })
                ]
            })
        ])
        await press(GATHER)

        expect(dialog()?.textContent).toContain(GATHER_QUESTION)
    })

    it('tells a gathering refused as not writable, then reads the list again', async () => {
        const { asked } = await openMigrations(
            [gatherable, gatherable],
            jsonResponse({ code: 'not_writable' }, 409)
        )
        await press(GATHER)
        await press('Confirmer')

        expect(screenText()).toContain('Les migrations ne sont pas écrites par cette instance.')
        expect(migrationReads(asked)).toBe(2)
    })
})
