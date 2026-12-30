<script setup lang="ts">
import type { FieldDefinition } from '@/api/schema'
import { t } from '@/i18n/text'

// Which of several geometry fields the map shows.
defineProps<{ fields: FieldDefinition[]; field: string }>()
const emit = defineEmits<{ choose: [field: string] }>()

const choose = (event: Event) => {
    if (event.target instanceof HTMLSelectElement) emit('choose', event.target.value)
}

const optionText = ({ name, shape }: FieldDefinition) =>
    shape ? t('map.fieldOption', { name, shape: t(`geometry.shape.${shape}`) }) : name
</script>

<template>
    <select
        v-if="fields.length > 1"
        class="select w-32 ident select-sm sm:w-44"
        :aria-label="t('map.field')"
        :value="field"
        @change="choose"
    >
        <option v-for="one in fields" :key="one.name" :value="one.name">
            {{ optionText(one) }}
        </option>
    </select>
</template>
