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
    if (!props.isOpen || event.key !== 'Escape') return
    event.preventDefault()
    emit('close')
}

onMounted(() => document.addEventListener('keydown', closeOnEscape))
onBeforeUnmount(() => document.removeEventListener('keydown', closeOnEscape))
</script>

<template>
    <Teleport to="body">
        <div
            v-if="isOpen"
            class="fixed inset-0 z-70 flex items-end justify-center bg-black/45 sm:items-center sm:p-4"
            @click.self="emit('close')"
        >
            <div
                ref="panel"
                role="dialog"
                aria-modal="true"
                :aria-label="title"
                tabindex="-1"
                class="panel pop-in flex max-h-[92%] w-full max-w-2xl flex-col rounded-t-(--radius-box) shadow-2xl sm:max-h-full sm:rounded-(--radius-box)"
            >
                <div
                    class="flex shrink-0 items-center justify-between gap-3 border-b border-(--rule) px-4 py-2.5"
                >
                    <h2 class="min-w-0 text-base font-semibold wrap-break-word">{{ title }}</h2>
                    <IconButton
                        tone="plain"
                        data-dialog-close
                        class="shrink-0"
                        :icon="X"
                        :label="t('action.close')"
                        @click="emit('close')"
                    />
                </div>
                <div
                    data-dialog-body
                    class="relative min-h-0 flex-1 overflow-y-auto overscroll-contain p-4"
                >
                    <slot />
                </div>
                <div
                    v-if="$slots.footer"
                    data-dialog-footer
                    class="flex shrink-0 flex-wrap justify-end gap-2 border-t border-(--rule) px-4 py-3"
                >
                    <slot name="footer" />
                </div>
            </div>
        </div>
    </Teleport>
</template>
