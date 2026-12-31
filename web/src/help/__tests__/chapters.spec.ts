import { describe, expect, it } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import chapters from '@/help/fr'
import { partsOf, plainText, type Part } from '@/help/inline'
import { searchChapters } from '@/help/search'
import type { Block, Chapter } from '@/help/types'
import { fr } from '@/i18n/fr'
import { createAppRouter } from '@/router'

const sources = import.meta.glob('../../**/*.vue', {
    query: '?raw',
    import: 'default',
    eager: true
}) as Record<string, string>

const NOT_NAMES: Record<string, string> = {
    'Le public': 'a term of a definition list of the rules, not a label of the screen',
    'Un rôle': 'a term of a definition list of the rules, not a label of the screen',
    'L’administrateur': 'a term of a definition list of the rules, not a label of the screen'
}

const blockTexts = (block: Block): string[] => {
    if (typeof block === 'string') return [block]
    if ('steps' in block) return block.steps
    if ('list' in block) return block.list
    return [block.note]
}

const textsOf = (chapter: Chapter): string[] => [
    chapter.title,
    ...chapter.sections.flatMap((section) => [section.title, ...section.blocks.flatMap(blockTexts)])
]

const isEmpty = (block: Block) => {
    const texts = blockTexts(block)
    return texts.length === 0 || texts.some((text) => text.trim() === '')
}

const occurrences = (text: string, mark: string) => text.split(mark).length - 1

const isPaired = (text: string) =>
    occurrences(text, '**') % 2 === 0 && occurrences(text, '`') % 2 === 0

const namesOf = (text: string) =>
    partsOf(text)
        .filter((part) => part.kind === 'name')
        .map((part) => part.text)

const normal = (text: string) =>
    text
        .replace(/\s*:\s*$/, '')
        .replace(/\s+/g, ' ')
        .trim()

const catalogTexts = (node: unknown): string[] => {
    if (typeof node === 'string') return [node]
    if (typeof node !== 'object' || node === null) return []
    return Object.values(node).flatMap(catalogTexts)
}

const catalog = new Set(catalogTexts(fr).map(normal))

const topicExists = (topic: string) => {
    const [chapterId = '', sectionId = ''] = topic.split('/')
    return chapters.some(
        (chapter) =>
            chapter.id === chapterId && chapter.sections.some((section) => section.id === sectionId)
    )
}

const namesInChapters = () => chapters.flatMap(textsOf).flatMap(namesOf).map(normal)

const items: Chapter[] = [
    {
        id: 'a',
        title: 'Élément',
        sections: [
            { id: 'overview', title: 'Rôle', blocks: ['Un texte avec `code`.'] },
            { id: 'b', title: 'Étapes', blocks: [{ steps: ['Ouvrir la liste'] }] }
        ]
    }
]

const hitsOf = (query: string) =>
    searchChapters(items, query).map(({ chapter, section }) => `${chapter.id}/${section.id}`)

describe('the chapters', () => {
    it('documents Amer architecture and the technical role of schemas', () => {
        const chapter = chapters.find(({ id }) => id === 'architecture')

        expect(chapter?.title).toBe('Architecture d Amer')
        expect(chapter?.sections.map(({ id }) => id)).toEqual([
            'overview',
            'storage',
            'change',
            'api',
            'relations'
        ])
        expect(
            chapter?.sections
                .flatMap((section) => section.blocks)
                .flatMap(blockTexts)
                .join(' ')
        ).toContain('SQLite')
    })

    it('gives each page of the router a chapter that exists', () => {
        const router = createAppRouter(createMemoryHistory())
        const ids: (string | undefined)[] = chapters.map(({ id }) => id)

        expect(
            router.options.routes
                .filter((route) => !ids.includes(route.meta?.help))
                .map(({ path }) => path)
        ).toEqual([])
    })

    it('names, in the sources of the screens, only paragraphs that exist', () => {
        const topics = Object.values(sources).flatMap((source) =>
            [...source.matchAll(/topic="([^"]+)"/g)].map((match) => match[1] ?? '')
        )

        expect(topics.length).toBeGreaterThan(0)
        expect(topics.filter((topic) => !topicExists(topic))).toEqual([])
    })

    it('starts each chapter with its overview', () => {
        expect(
            chapters.filter((chapter) => chapter.sections[0]?.id !== 'overview').map(({ id }) => id)
        ).toEqual([])
    })

    it('gives each paragraph of a chapter an id of its own', () => {
        expect(
            chapters
                .filter((chapter) => {
                    const paragraphs = chapter.sections.map(({ id }) => id)
                    return new Set(paragraphs).size !== paragraphs.length
                })
                .map(({ id }) => id)
        ).toEqual([])
    })

    it('leaves no block, step, item or note empty', () => {
        const empty = chapters.flatMap((chapter) =>
            chapter.sections.flatMap((section) =>
                section.blocks.filter(isEmpty).map(() => `${chapter.id}/${section.id}`)
            )
        )

        expect(empty).toEqual([])
    })

    it('pairs the marks of every text', () => {
        expect(chapters.flatMap(textsOf).filter((text) => !isPaired(text))).toEqual([])
    })

    it('names the screen as the catalog does, but for the listed words', () => {
        const unknown = namesInChapters().filter(
            (name) => !catalog.has(name) && !Object.keys(NOT_NAMES).includes(name)
        )

        expect(unknown).toEqual([])
    })

    it('lists as exceptions only words that occur in the chapters and are not in the catalog', () => {
        const used = new Set(namesInChapters())

        expect(
            Object.keys(NOT_NAMES).filter((name) => !used.has(name) || catalog.has(name))
        ).toEqual([])
    })
})

describe('partsOf', () => {
    it.each<[string, Part[]]>([
        ['', []],
        ['Texte simple', [{ kind: 'plain', text: 'Texte simple' }]],
        [
            'Le **Nom** ici',
            [
                { kind: 'plain', text: 'Le ' },
                { kind: 'name', text: 'Nom' },
                { kind: 'plain', text: ' ici' }
            ]
        ],
        ['`code`', [{ kind: 'code', text: 'code' }]],
        [
            '**Un** `x`',
            [
                { kind: 'name', text: 'Un' },
                { kind: 'plain', text: ' ' },
                { kind: 'code', text: 'x' }
            ]
        ],
        ['un **non fermé', [{ kind: 'plain', text: 'un **non fermé' }]]
    ])('splits %j into its parts', (text, parts) => {
        expect(partsOf(text)).toEqual(parts)
    })
})

describe('plainText', () => {
    it.each<[string, string]>([
        ['', ''],
        ['Sans marque', 'Sans marque'],
        ['Aide : **Tables** avec `nom`.', 'Aide : Tables avec nom.']
    ])('gives %j without its marks', (text, plain) => {
        expect(plainText(text)).toBe(plain)
    })
})

describe('searchChapters', () => {
    it.each<[string, string[]]>([
        ['Rôle', ['a/overview']],
        ['ROLE', ['a/overview']],
        ['élément', ['a/overview']],
        ['ELEMENT', ['a/overview']],
        ['etapes', ['a/b']],
        ['ouvrir LA liste', ['a/b']],
        ['texte avec code', ['a/overview']],
        ['introuvable', []],
        ['', []],
        ['   ', []]
    ])('finds for %j the paragraphs %j', (query, expected) => {
        expect(hitsOf(query)).toEqual(expected)
    })
})
