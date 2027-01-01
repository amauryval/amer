<script setup lang="ts">
import { computed, nextTick, useTemplateRef } from 'vue'
import { numericSettings, retentionSettings, type NumericSetting } from '@/api/settings'
import { formatSize } from '@/i18n/formats'
import type { Problem } from '@/api/problems'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import DetailHeader from '@/components/DetailHeader.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import PolledPage from '@/components/PolledPage.vue'
import { problemTexts, t } from '@/i18n/text'
import ArchiveCadence from './ArchiveCadence.vue'
import MapBackground from './MapBackground.vue'
import NumericSettings from './NumericSettings.vue'
import RetentionPreview from './RetentionPreview.vue'
import SettingField from './SettingField.vue'
import SettingSection from './SettingSection.vue'
import { DEFAULT_RATE_LIMIT, type Background } from './settingsDraft'
import { useSettings } from './useSettings'

const {
    draft,
    info,
    preview,
    cancelPreview,
    readAt,
    errorCode,
    failure,
    problems,
    dirty,
    busy,
    read,
    save,
    undo
} = useSettings()

useUnsavedGuard(dirty)

const quotas = ['tile_rate', 'export_rate', 'export_concurrent', 'socket_concurrent'] as const

const NAMES = [
    ...numericSettings,
    'map_view',
    'max_file_mb',
    'archive_every',
    'archive_at',
    'rate_limit',
    'map_style'
]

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
        if (numericSettings.includes(name as NumericSetting)) return typed?.[name as NumericSetting]
        if (name === 'map_view') return typed?.map_view
        if (name === 'max_file_mb') return typed?.max_file_mb
        if (name === 'archive_every') return typed?.archive_every
        if (name === 'archive_at') return typed?.archive_at
        if (name === 'map_style') return [typed?.background, typed?.address]
        return [typed?.limited, typed?.rate_limit]
    }
)
const errorsOf = (name: string) => fresh(name).flatMap(problemTexts)

type Typed =
    | NumericSetting
    | 'map_view'
    | 'max_file_mb'
    | 'archive_every'
    | 'archive_at'
    | 'rate_limit'
    | 'address'

const type = (field: Typed, value: string) => {
    if (draft.value) draft.value = { ...draft.value, [field]: value }
}

const choose = (background: Background) => {
    if (draft.value) draft.value = { ...draft.value, background }
}

const fields = useTemplateRef<HTMLFieldSetElement>('fields')

const saveAndFocus = async (confirmed = false) => {
    await save(confirmed)
    await nextTick()
    const invalid = fields.value?.querySelector<HTMLElement>('[aria-invalid="true"]')
    invalid?.scrollIntoView?.({ block: 'center' })
    invalid?.focus({ preventScroll: true })
}

const limit = (limited: boolean) => {
    if (!draft.value) return
    const rate_limit =
        limited && !draft.value.rate_limit ? String(DEFAULT_RATE_LIMIT) : draft.value.rate_limit
    draft.value = { ...draft.value, limited, rate_limit }
}
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="read">
        <div v-if="draft" class="mx-auto flex w-full max-w-3xl flex-col gap-4">
            <DetailHeader
                class="pt-3!"
                :title="t('settings.form')"
                editable
                :removable="false"
                :dirty="dirty"
                :saving="busy"
                @save="saveAndFocus()"
                @undo="undo"
            />
            <p class="text-sm">{{ t('settings.applies') }}</p>
            <ChangeAlert :failure="failure" :problems="others" />
            <RetentionPreview
                v-if="preview"
                :copies="preview"
                :busy="busy"
                @confirm="saveAndFocus(true)"
                @cancel="cancelPreview"
            />
            <fieldset
                ref="fields"
                class="panel min-w-0 divide-y divide-(--rule) rounded-box"
                :disabled="busy"
            >
                <SettingSection :title="t('settings.files')">
                    <SettingField
                        :model-value="draft.max_file_mb"
                        :label="t('settings.maxFile')"
                        :unit="t('settings.megabytes')"
                        :hint="t('settings.maxFileHint')"
                        inputmode="numeric"
                        :errors="errorsOf('max_file_mb')"
                        @update:model-value="type('max_file_mb', $event)"
                    />
                    <NumericSettings
                        :names="['unheld_days']"
                        :values="draft"
                        :errors-of="errorsOf"
                        @change="type"
                    />
                    <p v-if="info && info.disk_reserve" class="text-sm">
                        {{ t('settings.diskReserve', { size: formatSize(info.disk_reserve) }) }}
                    </p>
                    <p v-if="info && info.disk_free !== null" class="text-sm">
                        {{ t('settings.diskFree', { size: formatSize(info.disk_free) }) }}
                    </p>
                </SettingSection>
                <SettingSection :title="t('settings.archives')">
                    <ArchiveCadence
                        :days="draft.archive_every"
                        :hour="draft.archive_at"
                        :days-errors="errorsOf('archive_every')"
                        :hour-errors="errorsOf('archive_at')"
                        @update:days="type('archive_every', $event)"
                        @update:hour="type('archive_at', $event)"
                    />
                    <p v-if="info" class="text-sm">
                        {{ t('settings.zone', { zone: info.time_zone }) }}
                    </p>
                    <NumericSettings
                        :names="retentionSettings"
                        :values="draft"
                        :errors-of="errorsOf"
                        @change="type"
                    />
                </SettingSection>
                <SettingSection :title="t('settings.maps')">
                    <MapBackground
                        :background="draft.background"
                        :address="draft.address"
                        :errors="errorsOf('map_style')"
                        @update:background="choose"
                        @update:address="type('address', $event)"
                    />
                    <p class="text-sm">{{ t('settings.mapViewHint') }}</p>
                    <button
                        v-if="draft.map_view"
                        type="button"
                        class="btn btn-sm"
                        @click="type('map_view', '')"
                    >
                        {{ t('settings.resetMapView') }}
                    </button>
                </SettingSection>
                <SettingSection :title="t('settings.requests')">
                    <div class="flex flex-col">
                        <FormSwitch
                            class="min-h-11 justify-start"
                            :model-value="draft.limited"
                            :label="t('settings.limited')"
                            @update:model-value="limit"
                        />
                        <p class="text-xs text-base-content/65">{{ t('settings.limitedHint') }}</p>
                    </div>
                    <SettingField
                        v-if="draft.limited"
                        :model-value="draft.rate_limit"
                        :label="t('settings.rateLimit')"
                        :unit="t('settings.perMinute')"
                        :hint="t('settings.rateLimitHint')"
                        inputmode="numeric"
                        :errors="errorsOf('rate_limit')"
                        @update:model-value="type('rate_limit', $event)"
                    />
                    <details :open="quotas.some((name) => errorsOf(name).length > 0) || undefined">
                        <summary class="cursor-pointer py-2">
                            {{ t('settings.addressLimits') }}
                        </summary>
                        <NumericSettings
                            :names="quotas"
                            :values="draft"
                            :errors-of="errorsOf"
                            @change="type"
                        />
                    </details>
                </SettingSection>
                <SettingSection :title="t('settings.jobs')">
                    <NumericSettings
                        :names="['job_history']"
                        :values="draft"
                        :errors-of="errorsOf"
                        @change="type"
                    />
                </SettingSection>
            </fieldset>
            <p class="text-xs text-base-content/65">{{ t('settings.elsewhere') }}</p>
        </div>
    </PolledPage>
</template>
