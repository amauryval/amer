<script setup lang="ts">
import type { NumericSetting } from '@/api/settings'
import { t } from '@/i18n/text'
import SettingField from './SettingField.vue'

defineProps<{
    names: readonly NumericSetting[]
    values: Record<NumericSetting, string>
    errorsOf: (name: NumericSetting) => string[]
}>()
defineEmits<{ change: [name: NumericSetting, value: string] }>()
</script>

<template>
    <SettingField
        v-for="name in names"
        :key="name"
        :model-value="values[name]"
        :label="t(`settings.fields.${name}.label`)"
        :hint="t(`settings.fields.${name}.hint`)"
        :errors="errorsOf(name)"
        unit=""
        inputmode="numeric"
        @update:model-value="$emit('change', name, $event)"
    />
</template>
