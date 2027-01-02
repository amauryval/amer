// The prefix the instance answers under, '' without one: what precedes `/admin/` in the address of the
// admin, built once for all of them.
const readPrefix = (path: string) => path.slice(0, Math.max(path.indexOf('/admin/'), 0))

export const PREFIX = readPrefix(window.location.pathname)

// An address of Amer as a browser, or whoever it is shown to, reaches it.
export const addressOf = (path: string) => `${PREFIX}${path}`

export const appHomePath = () =>
    document.querySelector<HTMLMetaElement>('meta[name="amer-app-home"]')?.content
