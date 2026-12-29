<script setup lang="ts">
import { OPERATIONS, type Operation } from '@/api/apis'
import { t } from '@/i18n/text'
import { METHODS } from './addresses'

// `name` is that of the table, said to a screen reader.
defineProps<{ name: string }>()
const allows = defineModel<Operation[]>({ required: true })

const set = (operation: Operation, event: Event) => {
    const on = event.target instanceof HTMLInputElement && event.target.checked
    allows.value = OPERATIONS.filter((one) => (one === operation ? on : allows.value.includes(one)))
}
</script>

<template>
    <fieldset class="flex flex-wrap gap-x-4">
        <legend class="sr-only">{{ t('apis.allowed', { name }) }}</legend>
        <label
            v-for="operation in OPERATIONS"
            :key="operation"
            class="flex min-h-11 cursor-pointer items-center gap-2 text-sm lg:min-h-9"
        >
            <!-- One at least stays. -->
            <input
                type="checkbox"
                class="checkbox checkbox-sm"
                :checked="allows.includes(operation)"
                :disabled="allows.length === 1 && allows.includes(operation)"
                :aria-label="t(`apis.operation.${operation}`)"
                @change="set(operation, $event)"
            />
            {{ t(`apis.operation.${operation}`) }}
            <span class="ident text-xs text-base-content/50" aria-hidden="true">{{
                METHODS[operation]
            }}</span>
        </label>
    </fieldset>
</template>
