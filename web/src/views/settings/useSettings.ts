import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { readFailure, type Failure } from '@/api/http'
import type { Problem } from '@/api/problems'
import {
    getSettings,
    getSettingsInfo,
    previewRetention,
    retentionSettings,
    updateSettings,
    type RetentionPreview,
    type Settings,
    type SettingsInfo
} from '@/api/settings'
import { useAttempt } from '@/components/composables/useAttempt'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import { forgetMaxFileBytes } from '@/views/records/fileLimit'
import { changesOf, draftOf, fingerprintOf, type SettingsDraft } from './settingsDraft'

// The settings of the instance, read once, and what is typed over them.
export function useSettings() {
    const saved = shallowRef<Settings | null>(null)
    const draft = shallowRef<SettingsDraft | null>(null)
    const info = shallowRef<SettingsInfo | null>(null)
    const preview = shallowRef<{ fingerprint: string; copies: RetentionPreview } | null>(null)
    const visiblePreview = computed(() => {
        if (!draft.value || preview.value?.fingerprint !== fingerprintOf(draft.value)) return null
        return preview.value.copies
    })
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
        preview.value = null
        saved.value = settings
        draft.value = draftOf(settings)
    }

    const controller = new AbortController()

    const read = async () => {
        errorCode.value = null
        try {
            open(await getSettings(controller.signal))
            readAt.value = new Date()
            void getSettingsInfo(controller.signal)
                .then((value) => {
                    info.value = value
                })
                .catch(() => {
                    info.value = null
                })
        } catch (error) {
            errorCode.value = readFailure(error)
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

    const save = (confirmed = false) =>
        attempt(async () => {
            const current = saved.value
            if (!current || !draft.value) return
            const { values, problems: unsendable } = changesOf(current, draft.value)
            if (unsendable.length > 0) return void refuse(unsendable)
            if (Object.keys(values).length === 0) {
                open(current)
                return pushToast(t('schema.unchanged'))
            }
            const reducing = retentionSettings.some(
                (key) => (values[key] ?? current[key]) < current[key]
            )
            if (reducing && !(confirmed && visiblePreview.value)) {
                const fingerprint = fingerprintOf(draft.value)
                preview.value = { fingerprint, copies: await previewRetention(values) }
                return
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

    return {
        draft,
        info,
        preview: visiblePreview,
        cancelPreview: () => {
            preview.value = null
        },
        readAt,
        errorCode,
        failure,
        problems,
        dirty,
        busy,
        read,
        save,
        undo
    }
}
