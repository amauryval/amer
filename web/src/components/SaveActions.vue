<script setup lang="ts">
import { Save, Trash2, Undo2 } from '@lucide/vue'
import { t } from '@/i18n/text'
import { useSaveAction } from './composables/useSaveAction'
import IconButton from './IconButton.vue'

const props = defineProps<{
    removable: boolean
    dirty: boolean
    saving: boolean
    blocked?: boolean
    // What is not created yet is saved even unchanged.
    fresh?: boolean
}>()
const emit = defineEmits<{ save: []; remove: []; undo: [] }>()

const { savable } = useSaveAction(
    () => props,
    () => emit('save')
)
</script>

<template>
    <IconButton
        tone="main"
        named
        :class="{ 'max-sm:hidden': !dirty && !fresh }"
        :icon="Save"
        :label="t('action.save')"
        :disabled="!savable"
        aria-keyshortcuts="Control+S Meta+S"
        @click="emit('save')"
    />
    <IconButton
        tone="plain"
        v-if="dirty"
        :icon="Undo2"
        :label="t('action.undo')"
        :disabled="saving"
        @click="emit('undo')"
    />
    <IconButton
        tone="remove"
        v-if="removable"
        :class="{ 'max-sm:hidden': dirty }"
        :icon="Trash2"
        :label="t('action.remove')"
        :disabled="saving"
        @click="emit('remove')"
    />
</template>
