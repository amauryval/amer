// What the form gives the maps of its geometry fields.
import type { InjectionKey, Ref } from 'vue'
import type { Failure } from '@/api/http'
import type { Problem } from '@/api/problems'
import type { Place } from '../../mapAddress'
import type { Held } from '../../useHeldChanges'

// What a save refused.
export interface Refused {
    warning: string
    error: string
    failure: Failure | null
    problems: Problem[]
}

// The form as worked on from a map enlarged over it.
export interface MapForm {
    full: Ref<boolean>
    // Where the map stands, for the one a save or an undo makes again.
    place: Ref<Place | null>
    // Whether a drawing has points not ended.
    sketching: Ref<boolean>
    dirty: () => boolean
    // Not created yet.
    fresh: () => boolean
    saving: () => boolean
    // Why the form cannot be saved yet.
    waiting: () => string[]
    // How many other records are saved with it.
    others: () => number
    refused: () => Refused
    save: () => void
    undo: () => void
}

export interface Drawing {
    table: () => string
    // '' for a record not created yet.
    recordId: () => string
    // The place the map of the records showed.
    place: () => Place | null
    // The field whose map is open, '' for none.
    open: Ref<string>
    held: (field: string) => Held[]
    keep: (field: string, held: Held[]) => void
    form: MapForm
}

export const DRAWING: InjectionKey<Drawing> = Symbol('drawing')
