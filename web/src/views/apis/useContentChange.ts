// Saving or deleting what is opened, confirmed when a reader loses something.
import { shallowRef, watch } from 'vue'
import {
    createApi,
    MAIN_API,
    removeApi,
    removeVersion,
    replaceAllowed,
    replaceApi,
    replaceVersion,
    type Api,
    type VersionContent
} from '@/api/apis'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import { apiUses, lastUseText } from './apiTexts'
import { changedAllows, contentOf, lossesOf, savedOf } from './contentDraft'
import { placeProblems } from './contentProblems'
import type { ContentDraftState } from './useContentDraft'

interface Context {
    state: ContentDraftState
    api: () => Api | undefined
    read: () => Promise<void>
    reopen: () => void
    // To an API, once created or one of its versions deleted; to the list without one.
    go: (api?: string) => Promise<unknown>
}

export interface Review {
    api: string
    version: string
    content: VersionContent
    lost: string[]
    // Said when the version is switched off.
    off: string
}

export function useContentChange({ state, api, read, reopen, go }: Context) {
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

    const send = (name: string, version: string, content: VersionContent) => {
        const from = state.version.value
        if (version) return replaceVersion(name, version, from, content)
        if (name !== MAIN_API) return replaceApi(name, from, content.tables)
        return replaceAllowed(from, changedAllows(api()?.tables ?? [], content.tables))
    }

    const make = (name: string, version: string, content: VersionContent) =>
        attempt(async (stillOpen) => {
            sent = content.tables
            await send(name, version, content)
            review.value = null
            pushToast(t(version ? 'apis.saved' : 'apis.apiSaved'))
            await read()
            if (stillOpen() || !state.dirty.value) reopen()
        })

    const create = (name: string, { tables }: VersionContent) =>
        attempt(async () => {
            sent = tables
            await createApi(state.version.value, name, tables)
            pushToast(t('apis.created', { name }))
            await read()
            // What was typed is saved: it is not asked about.
            state.close()
            await go(name)
        })

    const save = async () => {
        const draft = state.draft.value
        if (!draft) return
        const content = contentOf(draft)
        if (draft.isNew) return create(draft.api, content)
        const found = api()
        const before = found && savedOf(found, draft.version)
        if (!before) return
        const lost = lossesOf(before, content)
        const off =
            before.on && !content.on ? t('apis.switchOff', { use: lastUseText(before) }) : ''
        const { api: name, version } = draft
        if (lost.length > 0 || off) review.value = { api: name, version, content, lost, off }
        else await make(name, version, content)
    }

    const confirm = async () => {
        const asked = review.value
        if (asked) await make(asked.api, asked.version, asked.content)
    }

    const cancel = () => (review.value = null)

    const question = (found: Api, version: string) => {
        if (!version) return t('apis.removeApiQuestion', { name: found.name, uses: apiUses(found) })
        const before = savedOf(found, version)
        const use = before ? lastUseText(before) : ''
        return t('apis.removeQuestion', { name: version, use })
    }

    const remove = async () => {
        const found = api()
        const draft = state.draft.value
        if (!found || !draft) return
        const { version } = draft
        if (!(await confirmDialog(question(found, version)))) return
        await attempt(async () => {
            if (version) await removeVersion(found.name, version, state.version.value)
            else await removeApi(found.name, state.version.value)
            pushToast(t(version ? 'apis.removed' : 'apis.apiRemoved'))
            state.close()
            await go(version ? found.name : undefined)
            await read()
        })
    }

    return { review, busy, save, confirm, cancel, remove }
}

export type ContentChange = ReturnType<typeof useContentChange>
