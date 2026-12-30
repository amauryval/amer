import { fold } from '@/components/fold'
import { plainText } from './inline'
import type { Block, Chapter, Section } from './types'

export interface Hit {
    chapter: Chapter
    section: Section
}

const textsOf = (block: Block): string[] => {
    if (typeof block === 'string') return [block]
    if ('steps' in block) return block.steps
    if ('list' in block) return block.list
    return [block.note]
}

// The title of a chapter finds its first paragraph.
const textOf = (chapter: Chapter, section: Section): string =>
    [
        ...(section.id === 'overview' ? [chapter.title] : []),
        section.title,
        ...section.blocks.flatMap(textsOf).map(plainText)
    ].join('\n')

// The paragraphs holding what is asked, in the order of the chapters.
export const searchChapters = (chapters: readonly Chapter[], query: string): Hit[] => {
    const wanted = fold(query.trim())
    if (!wanted) return []
    return chapters.flatMap((chapter) =>
        chapter.sections
            .filter((section) => fold(textOf(chapter, section)).includes(wanted))
            .map((section) => ({ chapter, section }))
    )
}
