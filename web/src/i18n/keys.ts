import type { fr } from './fr'

type Leaves<T, P extends string = ''> = {
    [K in keyof T & string]: T[K] extends string ? `${P}${K}` : Leaves<T[K], `${P}${K}.`>
}[keyof T & string]

// The full key of every message: 'storage.title'.
export type MessageKey = Leaves<typeof fr>
