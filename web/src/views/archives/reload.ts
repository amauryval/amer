// Long enough to read what is said before the page goes.
const RELOAD_DELAY_MS = 2000

// Loads the page again, so that nothing of the former data stays in memory.
export const reloadSoon = () => setTimeout(() => window.location.reload(), RELOAD_DELAY_MS)
