import {
    AmerError,
    createClient,
    createUserClient,
    playerUrl,
    type FileRecord,
    type Session,
    type UserTables
} from './client.gen'

const client = createClient({ base: 'http://x' })
const user = createUserClient({ base: 'http://x' })

export async function use() {
    const page = await client.list('notes', {
        filter: {
            status: 'draft',
            n: { gte: 1, in: [1, 2] },
            tags: { has: 'a' },
            done: true,
            data: { null: true }
        },
        sort: ['-n', 'title'],
        include: ['tags', 'main'],
        limit: 2
    })
    const labels: string[] = Object.values(page.included?.tags ?? {}).map((t) => t.label)
    const status: 'draft' | 'published' | null = page.items[0].status
    const one = await client.get('notes', 'a', { include: ['main'] })
    await client.export('notes', { format: 'csv', fields: ['title'], filter: { status: 'draft' } })
    const title: string = one.item.title
    await client.list('tags', { sort: '-id' })
    await client.list('notes', { filter: { title: { contains: 'a' } } })
    await client.list('notes', { search: 'a' })
    await client.list('notes', { search: 'a', searchIn: 'title' })
    await client.list('notes', { search: 'a', searchIn: ['title', 'status'] })
    // @ts-expect-error a text hidden to visitors is not searched
    await client.list('notes', { searchIn: 'secret' })
    // @ts-expect-error a non-text field is not searched
    await client.list('notes', { searchIn: 'n' })
    // @ts-expect-error the identifier is not searched
    await client.list('notes', { searchIn: 'id' })
    // @ts-expect-error an unknown field is not searched
    await client.list('notes', { searchIn: ['nope'] })
    await client.call('contact', { body: { a: 1 } })
    // @ts-expect-error hidden to visitors
    await client.call('hidden')
    // @ts-expect-error unknown table
    await client.list('nope')
    // @ts-expect-error unserved to visitors
    await client.list('private')
    // @ts-expect-error hidden field
    await client.list('notes', { filter: { secret: 'a' } })
    // @ts-expect-error hidden field in sort
    await client.list('notes', { sort: 'secret' })
    // @ts-expect-error no contains on an integer
    await client.list('notes', { filter: { n: { contains: 'a' } } })
    // @ts-expect-error no order on a boolean
    await client.list('notes', { filter: { done: { gt: true } } })
    // @ts-expect-error no sort on json
    await client.list('notes', { sort: 'data' })
    // @ts-expect-error not an allowed value
    await client.list('notes', { filter: { status: 'gone' } })
    // @ts-expect-error relation to a table no visitor reads
    await client.list('notes', { include: ['owner'] })
    // @ts-expect-error not a relation
    await client.get('notes', 'a', { include: ['title'] })
    // @ts-expect-error unknown function
    await client.call('other')
    // @ts-expect-error hidden field of a record
    page.items[0].secret
    return [labels, status, title, AmerError]
}

export async function files() {
    const page = await client.list('albums', { include: ['cover'] })
    const covers = Object.values(page.included?._files ?? {})
    const names: string[] = covers.map((f) => f.name)
    const widths: (number | null)[] = covers.map((f) => f.width)
    const urls: (string | null)[] = covers.map((f) => f.url)
    const player: string | null = playerUrl(covers[0])
    const address: string = client.fileUrl(covers[0], { download: true })
    // @ts-expect-error the content of a file is not served
    covers[0].content
    const { columns, rows } = await client.fileColumns('a')
    const types: string[] = columns.map((column) => column.type)
    const data = await user.fileRows('a', {
        filter: { n: { gte: 2 }, g: { bbox: [0, 0, 1, 1] } },
        sort: '-n',
        limit: 10
    })
    const value: unknown = data.items[0].n
    const tiles: string = user.fileTilesUrl('a', 'g', { fields: ['n'] })
    // @ts-expect-error a table without a geometry has no tiles
    client.tilesUrl('albums', 'title')
    return [names, widths, urls, player, address, types, rows, value, tiles]
}

export async function useUser() {
    const readable = await user.list('private', { limit: 1 })
    const owned = await user.get('private', 'a')
    const created: UserTables['notes'] = await user.create('notes', {
        title: 'a',
        rank: 2
    })
    const updated = await user.update('notes', created.id, created._version, {
        title: 'b'
    })
    await user.delete('notes', updated.id, updated._version)
    const batched = await user.batch([
        { op: 'create', table: 'notes', values: { title: 'c' } },
        {
            op: 'update',
            table: 'notes',
            id: 'a',
            _version: 1,
            values: { status: 'draft' }
        },
        { op: 'delete', table: 'notes', id: 'b', _version: 2 }
    ])
    const made: UserTables['notes'] = batched[0]
    const changed: UserTables['notes'] = batched[1]
    const gone: null = batched[2]
    const session: Session = await user.session()
    await user.call('mine')
    const seen: string[] = []
    const stopUser = user.follow(
        { tables: ['notes'], channels: ['team'] },
        {
            changed: (table) => seen.push(table),
            message: (channel, data) => seen.push(channel, String(data)),
            refused: (error) => seen.push(error.code)
        }
    )
    const stopVisitor = client.follow(
        { tables: ['notes'], channels: ['news'] },
        { changed: (table) => seen.push(table) }
    )
    const sent: FileRecord = await user.sendFile(new Blob(['a']), 'a.png', { private: true })
    const linked: FileRecord = await user.sendLink('https://youtu.be/dQw4w9WgXcQ', 'a')
    const retargeted: FileRecord = await user.updateFile('a', 1, { url: 'https://a.test/b.html' })
    await user.deleteFile('a', 1)
    return [
        readable.items,
        owned.item,
        made,
        changed,
        gone,
        session,
        seen,
        stopUser,
        stopVisitor,
        sent,
        linked,
        retargeted
    ]
}

export async function refuse() {
    // @ts-expect-error a table only read is not written
    await user.create('private', { x: 'a' })
    // @ts-expect-error a system field in a create
    await user.create('notes', { title: 'a', created_at: 'x' })
    // @ts-expect-error a required field missing
    await user.create('notes', { n: 1 })
    // @ts-expect-error id in changes
    await user.update('notes', 'a', 1, { id: 'b' })
    // @ts-expect-error a table not live
    user.follow({ tables: ['tags'] }, { changed() {} })
    // @ts-expect-error a channel not open to a visitor
    client.follow({ channels: ['team'] }, { changed() {} })
    // @ts-expect-error hidden to users
    await user.call('hidden')
    // @ts-expect-error a visitor sends no file
    client.sendFile(new Blob(['a']), 'a.png')
}
