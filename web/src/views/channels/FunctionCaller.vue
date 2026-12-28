<script setup lang="ts">
import { computed } from 'vue'
import { Globe, Shield, Tags, UserCheck } from '@lucide/vue'
import ChoiceGroup from '@/components/ChoiceGroup.vue'
import { t } from '@/i18n/text'
import type { Caller } from './functionAccess'

// A function the program lacks is only closed.
const props = defineProps<{ missing: boolean }>()
const caller = defineModel<Caller>({ required: true })

const choices = computed(() =>
    (
        [
            { value: 'admin', label: t('channels.callerAdmin'), icon: Shield },
            { value: 'roles', label: t('channels.callerRoles'), icon: Tags },
            { value: 'users', label: t('channels.callerUsers'), icon: UserCheck },
            { value: 'anyone', label: t('channels.callerAnyone'), icon: Globe }
        ] as const
    ).map((choice) => ({ ...choice, disabled: props.missing && choice.value !== 'admin' }))
)

const chosen = computed(() => choices.value.find(({ value }) => value === caller.value)?.label)
</script>

<template>
    <div class="flex flex-col items-start gap-2">
        <h3 class="eyebrow">{{ t('channels.caller') }}</h3>
        <ChoiceGroup
            :label="t('channels.caller')"
            :choices="choices"
            :model-value="caller"
            @update:model-value="caller = $event"
        />
        <p class="text-sm" role="status">{{ chosen }}</p>
    </div>
</template>
