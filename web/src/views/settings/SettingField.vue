<script setup lang="ts">
import { computed, useId } from 'vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'

const props = defineProps<{
    label: string
    unit: string
    hint: string
    errors: string[]
    inputmode?: 'numeric'
}>()

const value = defineModel<string>({ required: true })

const hintId = useId()
const errorsId = useId()

const describedBy = computed(() => (props.errors.length > 0 ? `${hintId} ${errorsId}` : hintId))
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <div class="flex items-center gap-2">
            <input
                v-model="value"
                class="input input-sm w-36 tabular-nums"
                :class="{ 'input-error': errors.length > 0 }"
                type="text"
                :inputmode="inputmode"
                autocomplete="off"
                :aria-label="label"
                :aria-invalid="errors.length > 0"
                :aria-describedby="describedBy"
            />
            <span class="text-sm text-base-content/65" aria-hidden="true">{{ unit }}</span>
        </div>
        <p :id="hintId" class="text-xs text-base-content/65">{{ hint }}</p>
        <FieldErrors :id="errorsId" :errors="errors" />
    </fieldset>
</template>
