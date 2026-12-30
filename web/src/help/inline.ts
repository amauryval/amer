// The two marks of a text: **a name of the screen** and `what the machine reads`.
export interface Part {
    kind: 'plain' | 'name' | 'code'
    text: string
}

const MARKS = /(\*\*[^*]+\*\*|`[^`]+`)/

const partOf = (piece: string): Part => {
    if (piece.length > 4 && piece.startsWith('**') && piece.endsWith('**')) {
        return { kind: 'name', text: piece.slice(2, -2) }
    }
    if (piece.length > 2 && piece.startsWith('`') && piece.endsWith('`')) {
        return { kind: 'code', text: piece.slice(1, -1) }
    }
    return { kind: 'plain', text: piece }
}

export const partsOf = (text: string): Part[] => text.split(MARKS).filter(Boolean).map(partOf)

export const plainText = (text: string): string =>
    partsOf(text)
        .map((part) => part.text)
        .join('')
