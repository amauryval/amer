import { readonly, ref } from 'vue'
import { readStored, writeStored } from './storage'

// Keep in sync with the themes of style.css.
const THEMES = { light: 'paper', dark: 'ink' } as const
const THEME_KEY = 'amer.theme'
const DARK_SCHEME = '(prefers-color-scheme: dark)'

export type ThemeChoice = 'light' | 'dark' | 'system'

const readChoice = (): ThemeChoice => {
    const stored = readStored(THEME_KEY)
    return stored === 'light' || stored === 'dark' ? stored : 'system'
}

const choice = ref<ThemeChoice>('system')

const resolve = () => {
    if (choice.value !== 'system') return THEMES[choice.value]
    return window.matchMedia?.(DARK_SCHEME).matches ? THEMES.dark : THEMES.light
}

const apply = () => {
    const html = document.documentElement
    html.classList.add('theme-switching')
    html.setAttribute('data-theme', resolve())
    void html.offsetHeight
    html.classList.remove('theme-switching')
}

export const startTheme = () => {
    choice.value = readChoice()
    apply()
    window.matchMedia?.(DARK_SCHEME).addEventListener('change', apply)
}

export function useTheme() {
    const setTheme = (next: ThemeChoice) => {
        choice.value = next
        writeStored(THEME_KEY, next)
        apply()
    }

    return { choice: readonly(choice), setTheme }
}
