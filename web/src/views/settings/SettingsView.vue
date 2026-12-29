<script setup lang="ts">
import { computed } from 'vue'
import type { Problem } from '@/api/problems'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import DetailHeader from '@/components/DetailHeader.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import PolledPage from '@/components/PolledPage.vue'
import { problemTexts, t } from '@/i18n/text'
import { DEFAULT_RATE_LIMIT } from './settingsDraft'
import { useSettings } from './useSettings'

const { draft, readAt, errorCode, failure, problems, dirty, busy, read, save, undo } = useSettings()

useUnsavedGuard(dirty)

const NAMES = ['max_file_mb', 'archive_at', 'rate_limit']

const placed = computed(() => {
    const byName: Partial<Record<string, Problem[]>> = {}
    for (const name of NAMES) byName[name] = problems.value.filter(({ path }) => path === name)
    return byName
})
const others = computed(() => problems.value.filter(({ path }) => !NAMES.includes(path)))

const fresh = useFreshProblems(
    () => placed.value,
    (name) => {
        const typed = draft.value
        if (name === 'max_file_mb') return typed?.max_file_mb
        if (name === 'archive_at') return typed?.archive_at
        return [typed?.limited, typed?.rate_limit]
    }
)
const errorsOf = (name: string) => fresh(name).flatMap(problemTexts)

const type = (field: 'max_file_mb' | 'archive_at' | 'rate_limit', value: string) => {
    if (draft.value) draft.value = { ...draft.value, [field]: value }
}

const limit = (limited: boolean) => {
    if (!draft.value) return
    const rate_limit = limited ? String(DEFAULT_RATE_LIMIT) : draft.value.rate_limit
    draft.value = { ...draft.value, limited, rate_limit }
}
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="read">
        <div v-if="draft" class="flex flex-col gap-4">
            <DetailHeader
                :title="t('settings.form')"
                editable
                :removable="false"
                :dirty="dirty"
                :saving="busy"
                :blocked="!dirty"
                @save="save"
                @undo="undo"
            />
            <div class="flex flex-col gap-1 text-sm text-base-content/65">
                <p>{{ t('settings.applies') }}</p>
                <p>{{ t('settings.elsewhere') }}</p>
            </div>
            <ChangeAlert :failure="failure" :problems="others" />
            <fieldset
                class="glass-panel flex min-w-0 flex-col gap-4 rounded-lg border p-4"
                :disabled="busy"
            >
                <div class="max-w-md">
                    <FormInput
                        :model-value="draft.max_file_mb"
                        :label="t('settings.maxFile')"
                        :hint="t('settings.maxFileHint')"
                        inputmode="numeric"
                        :errors="errorsOf('max_file_mb')"
                        @update:model-value="type('max_file_mb', $event)"
                    />
                </div>
                <div class="max-w-md">
                    <FormInput
                        :model-value="draft.archive_at"
                        :label="t('settings.archiveAt')"
                        :hint="t('settings.archiveAtHint')"
                        type="time"
                        :errors="errorsOf('archive_at')"
                        @update:model-value="type('archive_at', $event)"
                    />
                </div>
                <div class="flex max-w-md flex-col gap-1">
                    <FormSwitch
                        :model-value="draft.limited"
                        :label="t('settings.limited')"
                        @update:model-value="limit"
                    />
                    <p class="text-xs text-base-content/65">{{ t('settings.limitedHint') }}</p>
                    <FormInput
                        v-if="draft.limited"
                        :model-value="draft.rate_limit"
                        :label="t('settings.rateLimit')"
                        :hint="t('settings.rateLimitHint')"
                        inputmode="numeric"
                        :errors="errorsOf('rate_limit')"
                        @update:model-value="type('rate_limit', $event)"
                    />
                </div>
            </fieldset>
        </div>
    </PolledPage>
</template>
