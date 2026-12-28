<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { Save, Trash2, Undo2 } from '@lucide/vue'
import { t } from '@/i18n/text'
import IconButton from './IconButton.vue'

const props = defineProps<{
    title: string
    editable: boolean
    removable: boolean
    dirty: boolean
    saving: boolean
    blocked?: boolean
}>()
const emit = defineEmits<{ save: []; remove: []; undo: [] }>()

const saveOnShortcut = (event: KeyboardEvent) => {
    if (event.key.toLowerCase() !== 's' || !(event.ctrlKey || event.metaKey)) return
    if (!props.editable || document.querySelector('[role="dialog"]')) return
    event.preventDefault()
    if (!props.saving && !props.blocked) emit('save')
}

onMounted(() => window.addEventListener('keydown', saveOnShortcut))
onUnmounted(() => window.removeEventListener('keydown', saveOnShortcut))
</script>

<template>
    <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex min-w-0 flex-wrap items-center gap-2">
            <h2 class="max-w-full truncate text-lg font-semibold">{{ title }}</h2>
            <slot name="badges" />
        </div>
        <div v-if="editable" class="ml-auto flex shrink-0 gap-2">
            <IconButton
                tone="save"
                :icon="Save"
                :label="t('action.save')"
                :disabled="saving || blocked"
                aria-keyshortcuts="Control+S Meta+S"
                @click="emit('save')"
            />
            <IconButton
                tone="move"
                v-if="dirty"
                :icon="Undo2"
                :label="t('action.undo')"
                :disabled="saving"
                @click="emit('undo')"
            />
            <IconButton
                tone="remove"
                v-if="removable"
                :icon="Trash2"
                :label="t('action.remove')"
                :disabled="saving"
                @click="emit('remove')"
            />
        </div>
    </div>
</template>
