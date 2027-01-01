<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router'
import { ChevronLeft, RotateCw } from '@lucide/vue'
import type { Failure } from '@/api/http'
import type { CopyReason, CopyReport } from '@/api/tableCopy'
import AlertMessage from '@/components/AlertMessage.vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { formatNumber } from '@/i18n/formats'
import { countText, problemTexts, t } from '@/i18n/text'
import { dataFailureText } from '@/views/files/dataFailure'
import { layerFailureText } from './layerFailure'

// What the copy would do: the rows copied and refused, and why.
defineProps<{
    report: CopyReport | null
    failure: Failure | null
    checking: boolean
    back: RouteLocationRaw
    backLabel: string
    layered?: boolean
    columnTargets?: Map<string, string>
}>()
const emit = defineEmits<{ retry: []; column: [id: string] }>()
const goToReason = (target: string | undefined) => {
    if (target) emit('column', target)
}
const leaveOut = defineModel<boolean>({ required: true })

const reasonText = ({ path, code, params = {} }: CopyReason) => {
    const message = problemTexts({ path: `fields.${path}`, code, params }).join(' ')
    return t('tableCopy.reason', { name: path, message })
}
</script>

<template>
    <section class="panel flex flex-col gap-2 rounded-box p-3 sm:p-4" :aria-busy="checking">
        <h3 class="text-base font-semibold">{{ t('tableCopy.reportTitle') }}</h3>
        <LoadingSpinner v-if="checking" :message="t('tableCopy.checking')" />
        <template v-else-if="failure">
            <p v-if="failure.code === 'invalid'" class="text-sm" role="status">
                {{ t('tableCopy.invalid') }}
            </p>
            <AlertMessage
                v-else
                type="error"
                :message="
                    (layered ? layerFailureText : dataFailureText)(failure.code, failure.params)
                "
            >
                <IconButton
                    tone="plain"
                    named
                    :icon="RotateCw"
                    :label="t('common.retry')"
                    @click="$emit('retry')"
                />
            </AlertMessage>
        </template>
        <div v-if="report" class="flex flex-col gap-2" :class="{ 'opacity-50': checking }">
            <div class="text-sm" role="status">
                <p>{{ countText('tableCopy.copied', report.rows - report.refused) }}</p>
                <p>{{ countText('tableCopy.refused', report.refused) }}</p>
            </div>
            <ul v-if="report.reasons.length > 0" class="divide-y divide-(--rule)">
                <li
                    v-for="reason in report.reasons"
                    :key="`${reason.path} ${reason.code}`"
                    class="flex flex-col gap-1 py-2 text-sm"
                >
                    <p class="wrap-anywhere">{{ reasonText(reason) }}</p>
                    <button
                        v-if="columnTargets?.has(reason.path)"
                        type="button"
                        class="btn btn-ghost btn-sm self-start"
                        @click="goToReason(columnTargets.get(reason.path))"
                    >
                        {{ t('tableCopy.correctColumn', { name: reason.path }) }}
                    </button>
                    <p class="text-base-content/65">
                        {{ countText('tableCopy.reasonRows', reason.rows) }}
                    </p>
                    <ul class="flex flex-col gap-0.5 text-xs">
                        <li
                            v-for="example in reason.examples"
                            :key="example.row"
                            class="flex min-w-0 gap-2"
                        >
                            <span class="shrink-0 text-base-content/65">{{
                                t('tableCopy.example', { row: formatNumber(example.row) })
                            }}</span>
                            <span v-if="example.value === null" class="text-base-content/65">{{
                                t('tableCopy.emptyValue')
                            }}</span>
                            <span v-else class="ident min-w-0 break-all">{{ example.value }}</span>
                        </li>
                    </ul>
                </li>
            </ul>
            <div v-if="report.refused > 0" class="flex flex-wrap items-center gap-3">
                <FormCheckbox
                    v-model="leaveOut"
                    :label="t('tableCopy.leaveOut')"
                    :disabled="checking"
                />
                <IconLink tone="plain" named :icon="ChevronLeft" :label="backLabel" :to="back" />
            </div>
        </div>
    </section>
</template>
