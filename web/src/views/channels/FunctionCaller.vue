<script setup lang="ts">
import { computed, useId } from 'vue'
import { Globe, Shield, Tags, UserCheck } from '@lucide/vue'
import { t } from '@/i18n/text'
import type { Caller } from './functionAccess'

// A function the program lacks is only closed.
const props = defineProps<{ missing: boolean }>()
const caller = defineModel<Caller>({ required: true })

const id = useId()

const choices = computed(() =>
    (
        [
            { value: 'admin', label: 'callerAdmin', hint: 'callerAdminHint', icon: Shield },
            { value: 'roles', label: 'callerRoles', hint: 'callerRolesHint', icon: Tags },
            { value: 'users', label: 'callerUsers', hint: 'callerUsersHint', icon: UserCheck },
            { value: 'anyone', label: 'callerAnyone', hint: 'callerAnyoneHint', icon: Globe }
        ] as const
    ).map((choice) => ({
        value: choice.value,
        icon: choice.icon,
        label: t(`channels.${choice.label}`),
        hint: t(`channels.${choice.hint}`),
        disabled: props.missing && choice.value !== 'admin'
    }))
)
</script>

<template>
    <div class="flex w-full flex-col gap-2">
        <h3 class="text-base font-semibold">{{ t('channels.caller') }}</h3>
        <div class="grid gap-2 sm:grid-cols-2" role="group" :aria-label="t('channels.caller')">
            <button
                v-for="choice in choices"
                :key="choice.value"
                type="button"
                class="flex cursor-pointer items-start gap-3 rounded-field border bg-base-100 p-3 text-left disabled:cursor-default disabled:opacity-50"
                :class="
                    caller === choice.value ? 'border-mark ring-1 ring-mark' : 'border-(--rule)'
                "
                :aria-label="choice.label"
                :aria-describedby="`${id}-${choice.value}`"
                :aria-pressed="caller === choice.value"
                :disabled="choice.disabled"
                @click="caller = choice.value"
            >
                <component :is="choice.icon" class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
                <span class="min-w-0">
                    <span class="block font-medium">{{ choice.label }}</span>
                    <span :id="`${id}-${choice.value}`" class="block text-xs text-base-content/65">
                        {{ choice.hint }}
                    </span>
                </span>
            </button>
        </div>
    </div>
</template>
