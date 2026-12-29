<script setup lang="ts">
import { ref, watch } from 'vue'
import { Plus } from '@lucide/vue'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { holdsRole } from './roleRights'

const props = defineProps<{ taken: string[]; suggestions: string[] }>()
const emit = defineEmits<{ add: [name: string] }>()

const name = ref('')
const refused = ref('')
watch(name, () => (refused.value = ''))

const add = () => {
    const typed = name.value.trim()
    if (typed === '') refused.value = t('problem.required')
    else if (holdsRole(props.taken, typed)) refused.value = t('channels.roleTaken')
    else {
        emit('add', typed)
        name.value = ''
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
        <slot />
        <IconButton
            class="self-start sm:mt-7 sm:self-auto"
            tone="plain"
            named
            :icon="Plus"
            :label="t('channels.addRole')"
            @click="add"
        />
    </div>
</template>
