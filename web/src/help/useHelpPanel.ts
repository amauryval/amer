// The state of the panel, shared by the header, the small buttons and the panel.
import { nextTick, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import type { RouteLocationNormalizedLoaded } from 'vue-router'
import type { ChapterId } from './topic'

// What is shown: a new object at each request, so that the same paragraph is reached again.
export interface HelpPlace {
    chapter: string
    section: string | null
}

export const HELP_BUTTON_ID = 'help-button'
export const HELP_PANEL_ID = 'help-panel'

const isOpen = ref(false)
const place = shallowRef<HelpPlace>({ chapter: 'start', section: null })
// Counts the openings asked, not the pages followed.
const asked = ref(0)
let opener: HTMLElement | null = null

const open = (chapter: string, section: string | null, from: EventTarget | null) => {
    opener = from instanceof HTMLElement ? from : null
    place.value = { chapter, section }
    isOpen.value = true
    asked.value += 1
}

const show = (chapter: string) => {
    place.value = { chapter, section: null }
}

// Closed for a page that takes over: the focus stays where it is.
const dismiss = () => {
    isOpen.value = false
}

const close = async () => {
    if (!isOpen.value) return
    dismiss()
    await nextTick()
    if (opener?.isConnected) opener.focus()
    else document.getElementById(HELP_BUTTON_ID)?.focus()
}

export const useHelpPanel = () => ({ isOpen, place, asked, open, show, close, dismiss })

// What a part of a page claims while it is shown, over the chapter of its route.
const claims = shallowRef<readonly { chapter: ChapterId }[]>([])

export const useHelpChapter = (chapter: ChapterId) => {
    const claim = { chapter }
    onMounted(() => (claims.value = [...claims.value, claim]))
    onBeforeUnmount(() => (claims.value = claims.value.filter((one) => one !== claim)))
}

export const pageChapter = (route: RouteLocationNormalizedLoaded): ChapterId =>
    claims.value.at(-1)?.chapter ?? route.meta.help ?? 'start'
