// The colour of an action says what it does, the same on every screen.
export type ButtonTone = 'create' | 'save' | 'remove' | 'danger' | 'open' | 'move'

export const TONE_CLASSES: Record<ButtonTone, string> = {
    create: 'btn-success',
    save: 'btn-primary',
    remove: 'btn-soft btn-error',
    danger: 'btn-error',
    open: 'btn-soft btn-info',
    move: 'btn-soft btn-accent'
}
