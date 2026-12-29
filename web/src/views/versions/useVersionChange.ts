// Saving or deleting the version opened, confirmed when a reader loses something.
import { shallowRef, watch } from 'vue'
import { removeVersion, replaceVersion, type ApiVersion, type VersionContent } from '@/api/versions'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import type { VersionDraftState } from './useVersionDraft'
import { contentOf, lossesOf } from './versionDraft'
import { placeProblems } from './versionProblems'
import { lastUseText } from './versionTexts'

interface Context {
    state: VersionDraftState
    // The version opened, as it is in place.
    saved: () => ApiVersion | undefined
    read: () => Promise<void>
    reopen: () => void
    // Back to the list, once the version opened is deleted.
    leave: () => Promise<unknown>
}

export interface Review {
    name: string
    content: VersionContent
    lost: string[]
    // Said when the version is switched off.
    off: string
}

export function useVersionChange({ state, saved, read, reopen, leave }: Context) {
    const review = shallowRef<Review | null>(null)
    const { confirmDialog } = useConfirm()
    const { pushToast } = useToast()
    let sent: VersionContent['tables'] = []

    watch(state.opening, () => (review.value = null))

    const { busy, attempt } = useAttempt({
        opening: state.opening,
        clear: () => {
            state.failure.value = null
            state.placed.value = {}
        },
        fail: (error) => {
            review.value = null
            tellFailure(error, {
                state,
                refuse: (problems) => (state.placed.value = placeProblems(problems, sent))
            })
        }
    })

    const make = (name: string, content: VersionContent) =>
        attempt(async (stillOpen) => {
            sent = content.tables
            await replaceVersion(name, state.version.value, content)
            review.value = null
            pushToast(t('versions.saved'))
            await read()
            if (stillOpen() || !state.dirty.value) reopen()
        })

    const save = async () => {
        const draft = state.draft.value
        const before = saved()
        if (!draft || !before) return
        const content = contentOf(draft)
        const lost = lossesOf(before, content)
        const off =
            before.on && !content.on ? t('versions.switchOff', { use: lastUseText(before) }) : ''
        if (lost.length > 0 || off) review.value = { name: before.name, content, lost, off }
        else await make(before.name, content)
    }

    const confirm = async () => {
        if (review.value) await make(review.value.name, review.value.content)
    }

    const cancel = () => (review.value = null)

    const remove = async () => {
        const before = saved()
        if (!before) return
        const { name } = before
        const question = t('versions.removeQuestion', { name, use: lastUseText(before) })
        if (!(await confirmDialog(question))) return
        await attempt(async () => {
            await removeVersion(name, state.version.value)
            pushToast(t('versions.removed'))
            state.open('')
            await leave()
            await read()
        })
    }

    return { review, busy, save, confirm, cancel, remove }
}

export type VersionChange = ReturnType<typeof useVersionChange>
