<script setup lang="ts">
import { computed } from 'vue'
import { apiAddress } from '@/api/apis'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import FormInput from '@/components/form/FormInput.vue'
import { problemTexts, t } from '@/i18n/text'
import { API_NAME, type PlacedProblems } from './contentProblems'

// The name of an API as it is typed, and the address it gives.
const REFUSALS = {
    pattern: 'apis.nameRefused.pattern',
    reserved: 'apis.nameRefused.reserved',
    taken: 'apis.nameRefused.taken',
    duplicate: 'apis.nameRefused.duplicate'
} as const

const props = defineProps<{ problems: PlacedProblems }>()
const name = defineModel<string>({ required: true })

const fresh = useFreshProblems(
    () => props.problems,
    () => name.value
)
const known = (code: string): code is keyof typeof REFUSALS => code in REFUSALS
const errors = computed(() =>
    fresh(API_NAME).flatMap((problem) =>
        known(problem.code) ? [t(REFUSALS[problem.code])] : problemTexts(problem)
    )
)
</script>

<template>
    <div class="flex max-w-sm flex-col gap-1">
        <FormInput v-model="name" class="ident" :label="t('apis.name')" :errors="errors" />
        <p v-if="name" class="text-xs break-all text-base-content/65">
            {{ t('apis.willAnswer', { address: apiAddress(name) }) }}
        </p>
    </div>
</template>
