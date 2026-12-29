<script setup lang="ts">
import { computed, ref } from 'vue'
import { X } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import type { RoleRight, Schema } from '@/api/schema'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { problemTexts, t } from '@/i18n/text'
import RoleAdd from './RoleAdd.vue'
import { rightOf, rightOptions, roleSuggestions } from './roleRights'

const props = defineProps<{
    schema: Schema
    problems: Map<string, Problem[]>
    served: boolean
}>()
const roles = defineModel<Record<string, RoleRight>>({ required: true })

const names = computed(() => Object.keys(roles.value))

const suggestions = computed(() => {
    const named = Object.values(props.schema.tables).flatMap((table) => Object.keys(table.roles))
    return roleSuggestions(named, names.value)
})

const fresh = useFreshProblems(
    () => Object.fromEntries(props.problems),
    (name) => roles.value[name]
)
const texts = (name: string) => fresh(name).flatMap(problemTexts)

const give = (name: string, right: RoleRight) => (roles.value = { ...roles.value, [name]: right })

const newRight = ref<RoleRight>('read')
const add = (name: string) => {
    give(name, newRight.value)
    newRight.value = 'read'
}

const remove = (name: string) =>
    (roles.value = Object.fromEntries(
        Object.entries(roles.value).filter(([other]) => other !== name)
    ))
</script>

<template>
    <fieldset class="min-w-0 space-y-2">
        <legend class="sr-only">{{ t('channels.roles') }}</legend>
        <p class="text-sm text-base-content/65">{{ t('channels.rolesHint') }}</p>
        <p v-if="!served" class="text-sm" role="status">{{ t('channels.noEffect') }}</p>
        <div v-for="(right, name) in roles" :key="name" class="flex items-start gap-2 break-all">
            <FormSelect
                class="min-w-0 grow"
                :model-value="right"
                :label="t('channels.roleRight', { name })"
                :options="rightOptions()"
                :errors="texts(String(name))"
                @update:model-value="give(String(name), rightOf($event))"
            />
            <IconButton
                class="mt-7"
                tone="remove"
                :icon="X"
                :label="t('channels.removeRole', { name })"
                @click="remove(String(name))"
            />
        </div>
        <RoleAdd :taken="names" :suggestions="suggestions" @add="add">
            <FormSelect
                :model-value="newRight"
                :label="t('channels.newRoleRight')"
                :options="rightOptions()"
                @update:model-value="newRight = rightOf($event)"
            />
        </RoleAdd>
    </fieldset>
</template>
