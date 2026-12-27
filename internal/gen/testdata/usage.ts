import { AmerError, createClient } from './client.gen'

const client = createClient({ base: 'http://x' })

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
    const title: string = one.item.title
    await client.list('tags', { sort: '-id' })
    await client.call('contact', { body: { a: 1 } })
    // @ts-expect-error unknown table
    await client.list('nope')
    // @ts-expect-error unserved to visitors
    await client.list('private')
    // @ts-expect-error hidden field
    await client.list('notes', { filter: { secret: 'a' } })
    // @ts-expect-error hidden field in sort
    await client.list('notes', { sort: 'secret' })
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
