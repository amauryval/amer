<script setup lang="ts">
import { computed, useId } from 'vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import { t } from '@/i18n/text'

const props = defineProps<{ daysErrors: string[]; hourErrors: string[] }>()

const days = defineModel<string>('days', { required: true })
const hour = defineModel<string>('hour', { required: true })

const hintId = useId()
const errorsId = useId()

const errors = computed(() => [
    ...props.daysErrors.map((problem) => t('settings.daysProblem', { problem })),
    ...props.hourErrors.map((problem) => t('settings.hourProblem', { problem }))
])
const describedBy = computed(() => (errors.value.length > 0 ? `${hintId} ${errorsId}` : hintId))
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="t('settings.cadence')" />
        <div class="flex flex-wrap items-center gap-x-2 gap-y-2 text-sm">
            <span class="flex items-center gap-2 whitespace-nowrap">
                {{ t('settings.everyBefore') }}
                <input
                    v-model="days"
                    class="input input-sm w-16 text-center tabular-nums"
                    :class="{ 'input-error': daysErrors.length > 0 }"
                    type="text"
                    inputmode="numeric"
                    autocomplete="off"
                    :aria-label="t('settings.archiveEvery')"
                    :aria-invalid="daysErrors.length > 0"
                    :aria-describedby="describedBy"
                />
                {{ t('settings.everyAfter') }}
            </span>
            <span class="flex items-center gap-2 whitespace-nowrap">
                {{ t('settings.atBefore') }}
                <input
                    v-model="hour"
                    class="input input-sm w-32 tabular-nums"
                    :class="{ 'input-error': hourErrors.length > 0 }"
                    type="time"
                    :aria-label="t('settings.archiveAt')"
                    :aria-invalid="hourErrors.length > 0"
                    :aria-describedby="describedBy"
                />
                <span class="text-base-content/65">{{ t('settings.serverTime') }}</span>
            </span>
        </div>
        <p :id="hintId" class="text-xs text-base-content/65">{{ t('settings.cadenceHint') }}</p>
        <FieldErrors :id="errorsId" :errors="errors" />
    </fieldset>
</template>
