<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue'
import { X } from '@lucide/vue'
import { t } from '@/i18n/text'
import { useDialogFocus } from './composables/useDialogFocus'
import IconButton from './IconButton.vue'

const props = defineProps<{ isOpen: boolean; title: string }>()
const emit = defineEmits<{ close: [] }>()

const panel = useTemplateRef<HTMLElement>('panel')

useDialogFocus(panel, () => props.isOpen)

const closeOnEscape = (event: KeyboardEvent) => {
    if (props.isOpen && event.key === 'Escape') emit('close')
}

onMounted(() => document.addEventListener('keydown', closeOnEscape))
onBeforeUnmount(() => document.removeEventListener('keydown', closeOnEscape))
</script>

<template>
    <Teleport to="body">
        <div
            v-if="isOpen"
            class="fixed inset-0 z-70 flex items-end justify-center bg-black/40 sm:items-center sm:p-4"
            @click.self="emit('close')"
        >
            <div
                ref="panel"
                role="dialog"
                aria-modal="true"
                :aria-label="title"
                class="flex max-h-[100dvh] w-full max-w-2xl flex-col rounded-t-2xl border border-base-300 bg-base-100 shadow-2xl sm:max-h-[90dvh] sm:rounded-2xl"
            >
                <div
                    class="flex shrink-0 items-center justify-between gap-3 border-b border-base-300 px-4 py-3"
                >
                    <h2 class="text-lg font-bold">{{ title }}</h2>
                    <IconButton
                        :icon="X"
                        :label="t('action.close')"
                        variant="ghost"
                        @click="emit('close')"
                    />
                </div>
                <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain p-4">
                    <slot />
                </div>
                <div class="flex shrink-0 justify-end gap-2 border-t border-base-300 px-4 py-3">
                    <slot name="footer" />
                </div>
            </div>
        </div>
    </Teleport>
</template>
