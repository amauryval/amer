// The colours of the theme as MapLibre reads them: it knows no oklch, so a canvas converts them.
const TOKENS = {
    stroke: ['--color-secondary', 'rgb(37, 99, 235)'],
    casing: ['--color-base-100', 'rgb(255, 255, 255)'],
    plain: ['--color-base-200', 'rgb(241, 243, 245)'],
    selected: ['--color-primary', 'rgb(250, 204, 21)'],
    selectedCasing: ['--color-neutral', 'rgb(30, 41, 59)']
} as const

export type MapColors = Record<keyof typeof TOKENS, string>

export const mapColors = (): MapColors => {
    const style = getComputedStyle(document.documentElement)
    const context = document.createElement('canvas').getContext('2d', { willReadFrequently: true })
    const read = (name: keyof typeof TOKENS): string => {
        const [token, fallback] = TOKENS[name]
        const value = style.getPropertyValue(token).trim()
        if (!context || !value) return fallback
        context.fillStyle = value
        context.fillRect(0, 0, 1, 1)
        const [red, green, blue] = context.getImageData(0, 0, 1, 1).data
        return `rgb(${red}, ${green}, ${blue})`
    }
    return {
        stroke: read('stroke'),
        casing: read('casing'),
        plain: read('plain'),
        selected: read('selected'),
        selectedCasing: read('selectedCasing')
    }
}

export const onThemeChange = (apply: () => void): (() => void) => {
    const observer = new MutationObserver(apply)
    observer.observe(document.documentElement, { attributeFilter: ['data-theme'] })
    return () => observer.disconnect()
}
