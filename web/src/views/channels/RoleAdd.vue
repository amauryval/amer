<script setup lang="ts">
import { ref, watch } from 'vue'
import { Plus } from '@lucide/vue'
import type { RoleRight } from '@/api/schema'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { holdsRole, rightOf, rightOptions } from './roleRights'

const props = defineProps<{ taken: string[]; suggestions: string[] }>()
const emit = defineEmits<{ add: [name: string, right: RoleRight] }>()

const name = ref('')
const right = ref<RoleRight>('read')
const refused = ref('')
watch(name, () => (refused.value = ''))

const add = () => {
    const typed = name.value.trim()
    if (typed === '') refused.value = t('problem.required')
    else if (holdsRole(props.taken, typed)) refused.value = t('channels.roleTaken')
    else {
        emit('add', typed, right.value)
        name.value = ''
        right.value = 'read'
    }
}
</script>

<template>
    <div class="flex flex-col gap-2 sm:flex-row sm:items-start">
        <FormInput
            v-model="name"
            :label="t('channels.roleName')"
            :suggestions="suggestions"
            :errors="refused ? [refused] : []"
            @keydown.enter.prevent="add"
        />
        <FormSelect
            :model-value="right"
            :label="t('channels.newRoleRight')"
            :options="rightOptions()"
            @update:model-value="right = rightOf($event)"
        />
        <IconButton
            class="sm:mt-7"
            tone="create"
            :icon="Plus"
            :label="t('channels.addRole')"
            @click="add"
        />
    </div>
</template>
