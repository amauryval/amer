<script setup lang="ts">
import { computed } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import type { Api } from '@/api/apis'
import AlertMessage from '@/components/AlertMessage.vue'
import BaseModal from '@/components/BaseModal.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import type { Failure } from '@/components/composables/useDraft'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import ApiNameField from './ApiNameField.vue'
import { apiUses } from './apiTexts'
import type { PlacedProblems } from './contentProblems'

const props = defineProps<{
    isOpen: boolean
    api: Api
    problems: PlacedProblems
    failure: Failure | null
    busy: boolean
}>()
const emit = defineEmits<{ close: []; rename: []; readAgain: [] }>()
const name = defineModel<string>({ required: true })

// Its own name changes nothing.
const unchanged = computed(() => name.value === '' || name.value === props.api.name)
const rename = () => {
    if (!unchanged.value) emit('rename')
}
</script>

<template>
    <BaseModal
        :is-open="isOpen"
        :title="t('apis.renameTitle', { name: api.name })"
        @close="emit('close')"
    >
        <form class="flex flex-col gap-4 text-sm" @submit.prevent="rename">
            <ChangeAlert
                :failure="failure"
                :problems="problems[''] ?? []"
                @read-again="emit('readAgain')"
            />
            <ApiNameField v-model="name" :problems="problems" />
            <AlertMessage
                type="warning"
                :message="t('apis.renameWarning', { uses: apiUses(api) })"
            />
        </form>
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="emit('close')"
            />
            <IconButton
                tone="main"
                named
                :icon="Check"
                :label="t('apis.rename')"
                :disabled="busy || unchanged"
                @click="rename"
            />
        </template>
    </BaseModal>
</template>
