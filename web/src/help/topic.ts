// The addresses of the documentation, checked against the chapters without loading them.
import type chapters from './fr'
import type { Chapter } from './types'

type Chapters = (typeof chapters)[number]
type TopicOf<C> = C extends Chapter ? `${C['id']}/${C['sections'][number]['id']}` : never

export type ChapterId = Chapters['id']
// A paragraph of a chapter: 'maps/topology'.
export type HelpTopic = TopicOf<Chapters>
