// The look of an action says what it does: `main` creates, saves or confirms, `danger` confirms a
// loss, `remove` asks for one, `plain` is every other action.
export type ButtonTone = 'main' | 'danger' | 'remove' | 'plain'

const TONE_CLASSES: Record<ButtonTone, string> = {
    main: 'btn-primary shadow-none not-disabled:hover:brightness-95 active:translate-none',
    danger: 'btn-error',
    remove: 'btn-ghost not-disabled:hover:bg-error/10 not-disabled:[&>svg]:text-error',
    // The hue of the icon gives way to the button's colour when unavailable or pressed.
    plain: 'btn-ghost not-disabled:text-base-content/75 not-disabled:hover:bg-base-content/8 disabled:[&>svg]:text-inherit aria-pressed:[&>svg]:text-inherit'
}

// A named button shows its label, and never gets wider than what holds it.
export const buttonClasses = (tone: ButtonTone, named = false): string[] => [
    'btn btn-sm',
    named ? 'max-w-full' : 'btn-square',
    TONE_CLASSES[tone]
]
