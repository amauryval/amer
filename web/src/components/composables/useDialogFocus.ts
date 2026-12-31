import { nextTick, onBeforeUnmount, watch, type Ref } from 'vue'

const FOCUSABLE =
    'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

const focusablesOf = (container: HTMLElement) =>
    [...container.querySelectorAll<HTMLElement>(FOCUSABLE)].filter(
        (element) => !element.closest('[inert]')
    )

const FIELD = 'input, select, textarea'

// What the dialog marks as first, the first field of the body, else the first button of the footer that loses nothing; never the
// button closing the dialog.
const firstFocusOf = (root: HTMLElement) => {
    const focusables = focusablesOf(root).filter(
        (element) => !element.matches('[data-dialog-close]')
    )
    return (
        focusables.find((element) => element.matches('[data-dialog-first]')) ??
        focusables.find(
            (element) => element.matches(FIELD) && element.closest('[data-dialog-body]')
        ) ??
        focusables.find(
            (element) => element.closest('[data-dialog-footer]') && !element.matches('.btn-error')
        ) ??
        focusables[0] ??
        root
    )
}

const openDialogs: symbol[] = []

// useDialogFocus holds a dialog's focus and the page under it while it is open: the focus moves into
// it, Tab and Shift+Tab cycle among its controls, the page does not scroll; once
// closed, the page scrolls again and the focus returns where it was. Of dialogs open over one
// another, the last opened alone holds Tab.
export function useDialogFocus(container: Ref<HTMLElement | null>, isOpen: () => boolean) {
    const self = Symbol('dialog')
    let returnTo: HTMLElement | null = null
    let bodyOverflow = ''

    const keepFocus = (event: KeyboardEvent) => {
        const root = container.value
        if (event.key !== 'Tab' || !root || openDialogs.at(-1) !== self) return
        const focusables = focusablesOf(root)
        const first = focusables[0]
        const last = focusables[focusables.length - 1]
        if (!first || !last) return
        const active = document.activeElement
        if (!root.contains(active)) {
            event.preventDefault()
            first.focus()
        } else if (event.shiftKey && active === first) {
            event.preventDefault()
            last.focus()
        } else if (!event.shiftKey && active === last) {
            event.preventDefault()
            first.focus()
        }
    }

    const open = async () => {
        returnTo = document.activeElement instanceof HTMLElement ? document.activeElement : null
        bodyOverflow = document.body.style.overflow
        document.body.style.overflow = 'hidden'
        openDialogs.push(self)
        document.addEventListener('keydown', keepFocus)
        await nextTick()
        if (container.value) firstFocusOf(container.value).focus()
    }

    const release = () => {
        document.removeEventListener('keydown', keepFocus)
        openDialogs.splice(openDialogs.indexOf(self), 1)
        document.body.style.overflow = bodyOverflow
    }

    const close = () => {
        release()
        if (returnTo?.isConnected) returnTo.focus()
        returnTo = null
    }

    watch(
        isOpen,
        (opened, wasOpen) => {
            if (opened) void open()
            else if (wasOpen) close()
        },
        { immediate: true }
    )

    // Closed in the same flush as unmounted, the watcher above never ran.
    onBeforeUnmount(() => {
        if (openDialogs.at(-1) === self) close()
        else if (openDialogs.includes(self)) release()
    })

    return { isTop: () => openDialogs.at(-1) === self }
}
