<script setup lang="ts">
import { Monitor, Moon, Sun } from '@lucide/vue'
import { computed } from 'vue'
import ChoiceGroup from '@/components/ChoiceGroup.vue'
import { t } from '@/i18n/text'
import { useTheme } from './useTheme'

const { choice, setTheme } = useTheme()

const choices = computed(
    () =>
        [
            { value: 'light', label: t('theme.light'), icon: Sun },
            { value: 'dark', label: t('theme.dark'), icon: Moon },
            { value: 'system', label: t('theme.system'), icon: Monitor }
        ] as const
)
</script>

<template>
    <ChoiceGroup
        class="shrink-0"
        :label="t('theme.title')"
        :choices="choices"
        :model-value="choice"
        @update:model-value="setTheme"
    />
</template>
