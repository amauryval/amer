// A paragraph, steps in order, a list, or what must not be missed. In a text, **name** is a name of
// the screen and `name` what the machine reads.
export type Block = string | { steps: string[] } | { list: string[] } | { note: string }
export interface Section {
    id: string
    title: string
    blocks: Block[]
}
export interface Chapter {
    id: string
    title: string
    sections: Section[]
}
