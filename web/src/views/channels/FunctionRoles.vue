<script setup lang="ts">
import { computed } from 'vue'
import { X } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import type { Schema } from '@/api/schema'
import FieldErrors from '@/components/form/FieldErrors.vue'
import IconButton from '@/components/IconButton.vue'
import { problemTexts, t } from '@/i18n/text'
import RoleAdd from './RoleAdd.vue'
import { roleSuggestions } from './roleRights'

const props = defineProps<{ schema: Schema; name: string; problems: Map<string, Problem[]> }>()
const roles = defineModel<string[]>({ required: true })

const suggestions = computed(() => {
    const tables = Object.values(props.schema.tables).flatMap((table) => Object.keys(table.roles))
    const functions = Object.entries(props.schema.functions)
        .filter(([other]) => other !== props.name)
        .flatMap(([, found]) => found.roles)
    return roleSuggestions([...tables, ...functions], roles.value)
})

const texts = (role: string) => (props.problems.get(role) ?? []).flatMap(problemTexts)

const add = (role: string) => (roles.value = [...roles.value, role])
const remove = (role: string) => (roles.value = roles.value.filter((other) => other !== role))
</script>

<template>
    <fieldset class="min-w-0 space-y-2">
        <legend class="eyebrow">{{ t('channels.roles') }}</legend>
        <p class="text-sm text-base-content/65">{{ t('channels.functionRolesHint') }}</p>
        <ul class="divide-y divide-(--rule)">
            <li v-for="role in roles" :key="role">
                <div class="flex items-center gap-2">
                    <span class="ident min-w-0 grow break-all text-sm">{{ role }}</span>
                    <IconButton
                        tone="remove"
                        :icon="X"
                        :label="t('channels.removeRole', { name: role })"
                        @click="remove(role)"
                    />
                </div>
                <FieldErrors :errors="texts(role)" />
            </li>
        </ul>
        <RoleAdd :taken="roles" :suggestions="suggestions" @add="add" />
    </fieldset>
</template>
