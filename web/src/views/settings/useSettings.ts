import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { ApiError } from '@/api/http'
import type { Problem } from '@/api/problems'
import { getSettings, updateSettings, type Settings } from '@/api/settings'
import { useAttempt } from '@/components/composables/useAttempt'
import type { Failure } from '@/components/composables/useDraft'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import { forgetMaxFileBytes } from '@/views/records/fileLimit'
import { changesOf, draftOf, fingerprintOf, type SettingsDraft } from './settingsDraft'

// The settings of the instance, read once, and what is typed over them.
export function useSettings() {
    const saved = shallowRef<Settings | null>(null)
    const draft = shallowRef<SettingsDraft | null>(null)
    const readAt = shallowRef<Date | null>(null)
    const errorCode = ref<string | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const problems = shallowRef<Problem[]>([])
    const opening = ref(0)
    const { pushToast } = useToast()

    const dirty = computed(
        () =>
            !!saved.value &&
            !!draft.value &&
            fingerprintOf(draft.value) !== fingerprintOf(draftOf(saved.value))
    )

    const open = (settings: Settings) => {
        saved.value = settings
        draft.value = draftOf(settings)
    }

    const controller = new AbortController()

    const read = async () => {
        errorCode.value = null
        try {
            open(await getSettings(controller.signal))
            readAt.value = new Date()
        } catch (error) {
            errorCode.value = error instanceof ApiError ? error.code : 'unreachable'
        }
    }

    const refuse = (refused: Problem[]) => (problems.value = refused)

    const { busy, attempt } = useAttempt({
        opening,
        clear: () => {
            failure.value = null
            refuse([])
        },
        fail: (error) => tellFailure(error, { state: { opening, failure, dirty }, refuse })
    })

    const save = () =>
        attempt(async () => {
            if (!saved.value || !draft.value) return
            const { values, problems: unsendable } = changesOf(saved.value, draft.value)
            if (unsendable.length > 0) return void refuse(unsendable)
            if (Object.keys(values).length === 0) {
                open(saved.value)
                return pushToast(t('schema.unchanged'))
            }
            open(await updateSettings(values))
            forgetMaxFileBytes()
            pushToast(t('settings.saved'))
        })

    const undo = () => {
        if (saved.value) open(saved.value)
        failure.value = null
        refuse([])
    }

    onMounted(read)
    onBeforeUnmount(() => controller.abort())

    return { draft, readAt, errorCode, failure, problems, dirty, busy, read, save, undo }
}
