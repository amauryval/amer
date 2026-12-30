import { describe, expect, it } from 'vitest'
import { MAIN_API, type Api } from '@/api/apis'
import { aMainApi, aNamedApi, aVersion, servedTable } from '@/test/apis'
import { makeSchema, makeTable } from '@/test/server'
import { buildApiTree, type TreeApi } from '../apiTree'

const DAY = 24 * 3600 * 1000
const NOW = Date.parse('2026-12-30T12:00:00Z')
const daysAgo = (days: number) => new Date(NOW - days * DAY).toISOString()

const PUBLIC = { fields: ['titre'], where: {} }
const schema = makeSchema({
    items: makeTable({ api: true, public: PUBLIC }),
    comments: makeTable({ api: true, public: PUBLIC }),
    alpha: makeTable({ api: true, public: PUBLIC }),
    zeta: makeTable({ api: true, public: PUBLIC }),
    secret: makeTable({ api: true }),
    archive: makeTable({ api: false })
})

const build = (...apis: Api[]) => buildApiTree(schema, apis, NOW)
const versionNamed = (apis: TreeApi[], name: string) =>
    apis.flatMap((api) => api.versions).find((one) => one.name === name)

describe('buildApiTree', () => {
    describe('the order', () => {
        it('lists the main API first, then the named ones as the server gives them', () => {
            const tree = build(
                aMainApi({ versions: [] }),
                aNamedApi({ current_used_at: daysAgo(1) })
            )

            expect(tree.apis.map((api) => api.name)).toEqual([MAIN_API, 'shop'])
        })

        it('lists the current version first, then the former ones, the latest first', () => {
            const tree = build(
                aMainApi({
                    current: 'v3',
                    current_used_at: daysAgo(1),
                    versions: [
                        aVersion({ name: 'v1', last_used_at: daysAgo(1) }),
                        aVersion({ name: 'v2', last_used_at: daysAgo(1) })
                    ]
                })
            )

            expect(tree.apis[0].versions.map((one) => [one.name, one.current])).toEqual([
                ['v3', true],
                ['v2', false],
                ['v1', false]
            ])
        })

        it('names each table as the version serves it, beside the real one', () => {
            const tree = build(
                aMainApi({
                    current_used_at: daysAgo(1),
                    versions: [
                        aVersion({
                            name: 'v1',
                            last_used_at: daysAgo(1),
                            tables: [servedTable('items', [], 'articles')]
                        })
                    ]
                })
            )

            expect(
                versionNamed(tree.apis, 'v1')?.tables.map((one) => [one.name, one.table])
            ).toEqual([['articles', 'items']])
        })
    })

    describe('the tables served nowhere', () => {
        it('lists them sorted by name, leaving out those a former version serves', () => {
            const tree = build(
                aMainApi({
                    tables: [servedTable('items')],
                    current_used_at: daysAgo(1),
                    versions: [
                        aVersion({
                            name: 'v1',
                            last_used_at: daysAgo(1),
                            tables: [servedTable('zeta')]
                        })
                    ]
                })
            )

            expect(tree.unserved.map((one) => one.table)).toEqual([
                'alpha',
                'archive',
                'comments',
                'secret'
            ])
        })

        it('has none when every table is served', () => {
            const tree = build(
                aMainApi({
                    tables: Object.keys(schema.tables).map((name) => servedTable(name)),
                    current_used_at: daysAgo(1),
                    versions: []
                })
            )

            expect(tree.unserved).toEqual([])
        })

        it('tells the access of each and whether its API is off', () => {
            const tree = build(
                aMainApi({
                    tables: [servedTable('items')],
                    current_used_at: daysAgo(1),
                    versions: []
                })
            )

            expect(tree.unserved.find((one) => one.table === 'alpha')).toMatchObject({
                access: 'public',
                apiOff: false
            })
            expect(tree.unserved.find((one) => one.table === 'archive')).toMatchObject({
                access: 'closed',
                apiOff: true
            })
        })
    })

    describe('the warnings', () => {
        it('flags a deprecated version used less than 30 days ago', () => {
            const tree = build(
                aMainApi({
                    current_used_at: daysAgo(1),
                    versions: [
                        aVersion({
                            name: 'v1',
                            deprecated_at: daysAgo(60),
                            last_used_at: daysAgo(29)
                        })
                    ]
                })
            )

            expect(versionNamed(tree.apis, 'v1')?.warnings).toEqual(['deprecatedUsed'])
        })

        it('does not flag a deprecated version used 31 days ago', () => {
            const tree = build(
                aMainApi({
                    current_used_at: daysAgo(1),
                    versions: [
                        aVersion({
                            name: 'v1',
                            deprecated_at: daysAgo(60),
                            last_used_at: daysAgo(31)
                        })
                    ]
                })
            )

            expect(versionNamed(tree.apis, 'v1')?.warnings).toEqual([])
        })

        it('does not flag a version that is not deprecated, however recent its use', () => {
            const tree = build(
                aMainApi({
                    current_used_at: daysAgo(1),
                    versions: [aVersion({ name: 'v1', last_used_at: daysAgo(1) })]
                })
            )

            expect(versionNamed(tree.apis, 'v1')?.warnings).toEqual([])
        })

        it('flags a former version of the main API never used', () => {
            const tree = build(aMainApi({ current_used_at: daysAgo(1), versions: [aVersion()] }))

            expect(versionNamed(tree.apis, 'v1')?.warnings).toEqual(['neverUsed'])
        })

        it('never flags the current version of the main API, used or not', () => {
            const tree = build(aMainApi({ current_used_at: null, versions: [] }))

            expect(tree.apis[0].versions[0].warnings).toEqual([])
        })

        it('flags a named API never used once, on the API and not on its versions', () => {
            const tree = build(
                aMainApi({ current_used_at: daysAgo(1), versions: [] }),
                aNamedApi({ versions: [aVersion({ name: 'v1' })] })
            )
            const shop = tree.apis.find((api) => api.name === 'shop')

            expect(shop?.warnings).toEqual(['neverUsed'])
            expect(shop?.versions.flatMap((one) => one.warnings)).toEqual([])
        })

        it('flags the former versions of a used named API that are never used', () => {
            const tree = build(
                aMainApi({ current_used_at: daysAgo(1), versions: [] }),
                aNamedApi({ current_used_at: daysAgo(1), versions: [aVersion({ name: 'v1' })] })
            )
            const shop = tree.apis.find((api) => api.name === 'shop')

            expect(shop?.warnings).toEqual([])
            expect(versionNamed(tree.apis, 'v1')?.warnings).toEqual(['neverUsed'])
        })

        it('flags a table that the version lets read and nobody may read', () => {
            const tree = build(
                aMainApi({
                    current_used_at: daysAgo(1),
                    versions: [
                        aVersion({
                            name: 'v1',
                            last_used_at: daysAgo(1),
                            tables: [servedTable('secret')]
                        })
                    ]
                })
            )

            expect(versionNamed(tree.apis, 'v1')?.tables[0].warnings).toEqual(['unreadable'])
        })

        it('does not flag a table that the version only lets create', () => {
            const tree = build(
                aMainApi({
                    current_used_at: daysAgo(1),
                    versions: [
                        aVersion({
                            name: 'v1',
                            last_used_at: daysAgo(1),
                            tables: [servedTable('secret', [], 'secret', ['create'])]
                        })
                    ]
                })
            )

            expect(versionNamed(tree.apis, 'v1')?.tables[0].warnings).toEqual([])
        })
    })

    describe('the attention', () => {
        it('counts a table once however many versions serve it', () => {
            const tree = build(
                aMainApi({
                    current: 'v3',
                    current_used_at: daysAgo(1),
                    tables: [servedTable('secret')],
                    versions: [
                        aVersion({
                            name: 'v1',
                            last_used_at: daysAgo(1),
                            tables: [servedTable('secret')]
                        })
                    ]
                })
            )

            expect(tree.attention.map((one) => [one.warning, one.count])).toEqual([
                ['unreadable', 1]
            ])
        })

        it('counts each kind of attention, in the order of the warnings', () => {
            const tree = build(
                aMainApi({
                    current: 'v3',
                    current_used_at: daysAgo(1),
                    tables: [servedTable('secret')],
                    versions: [
                        aVersion({
                            name: 'v1',
                            deprecated_at: daysAgo(60),
                            last_used_at: daysAgo(2)
                        }),
                        aVersion({ name: 'v2' })
                    ]
                })
            )

            expect(tree.attention.map((one) => [one.warning, one.count])).toEqual([
                ['deprecatedUsed', 1],
                ['neverUsed', 1],
                ['unreadable', 1]
            ])
        })

        it('has none when nothing asks for attention', () => {
            const tree = build(aMainApi({ current_used_at: daysAgo(1), versions: [] }))

            expect(tree.attention).toEqual([])
        })
    })

    describe('the last use', () => {
        it('gives an API the latest use of its versions', () => {
            const tree = build(
                aMainApi({
                    current: 'v3',
                    current_used_at: daysAgo(5),
                    versions: [
                        aVersion({ name: 'v1', last_used_at: daysAgo(2) }),
                        aVersion({ name: 'v2', last_used_at: daysAgo(9) })
                    ]
                })
            )

            expect(tree.apis[0].lastUsedAt).toBe(daysAgo(2))
        })

        it('gives an API no use when none of its versions was used', () => {
            const tree = build(aNamedApi({ versions: [aVersion()] }))

            expect(tree.apis[0].lastUsedAt).toBeNull()
        })
    })
})
