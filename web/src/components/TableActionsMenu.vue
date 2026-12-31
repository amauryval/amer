<script setup lang="ts">
import { computed, nextTick, useId, useTemplateRef } from 'vue'
import { Copy, Download, EllipsisVertical, Pencil, Trash2 } from '@lucide/vue'
import { t } from '@/i18n/text'
import ButtonFace from './ButtonFace.vue'
import { buttonClasses } from './buttonTone'
import { useTableActions, type TableAction } from './composables/useTableActions'
import { actionHue } from './iconHues'
import { useDismiss } from './shell/useDismiss'

const props = defineProps<{
    table: string
    // The component owning the table, '' for none: such a table is only exported and copied.
    component: string
    disabled?: boolean
}>()

const { ask } = useTableActions()

// Named after its table: a list holds as many as it has lines.
const label = computed(() => t('tables.actions', { name: props.table }))

const items = computed(() => {
    const all = [
        { action: 'rename', icon: Pencil, label: t('tables.rename') },
        { action: 'duplicate', icon: Copy, label: t('tables.duplicate') },
        { action: 'export', icon: Download, label: t('dataExport.action') },
        { action: 'remove', icon: Trash2, label: t('action.remove') }
    ] as const
    return all.filter(
        ({ action }) => !props.component || action === 'export' || action === 'duplicate'
    )
})

const id = useId()
const root = useTemplateRef<HTMLElement>('root')
const trigger = useTemplateRef<HTMLButtonElement>('trigger')
const menu = useTemplateRef<HTMLElement>('menu')
const { isOpen, toggleFromClick, closeAlone, closeOnFocusOut } = useDismiss(root, trigger)

const entries = () => [...(menu.value?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])]

// A position past either end comes back by the other.
const focusEntry = (position: number) => {
    const all = entries()
    all.at(position % all.length)?.focus()
}

const open = async (position: number) => {
    isOpen.value = true
    await nextTick()
    focusEntry(position)
}

const toggle = () => {
    toggleFromClick()
    if (isOpen.value) void open(0)
}

const move = (step: number) =>
    focusEntry(entries().findIndex((entry) => entry === document.activeElement) + step)

const choose = (action: TableAction) => {
    // The dialog opened gives the focus back to the button.
    trigger.value?.focus()
    isOpen.value = false
    ask(action, props.table)
}
</script>

<template>
    <div
        ref="root"
        class="relative shrink-0 outline-none"
        tabindex="-1"
        @focusout="closeOnFocusOut"
        @keydown.escape="closeAlone"
    >
        <button
            ref="trigger"
            type="button"
            :class="buttonClasses('plain')"
            :title="label"
            :aria-label="label"
            aria-haspopup="menu"
            :aria-expanded="isOpen"
            :aria-controls="isOpen ? id : undefined"
            :disabled="disabled"
            @click="toggle"
            @keydown.down.prevent="open(0)"
            @keydown.up.prevent="open(-1)"
        >
            <ButtonFace :icon="EllipsisVertical" :label="label" tone="plain" />
        </button>
        <div
            v-if="isOpen"
            :id="id"
            ref="menu"
            role="menu"
            :aria-label="label"
            class="panel pop-in absolute top-full right-0 z-50 mt-1 flex w-48 flex-col overflow-hidden rounded-box py-1 shadow-xl"
            @keydown.down.prevent="move(1)"
            @keydown.up.prevent="move(-1)"
            @keydown.home.prevent="focusEntry(0)"
            @keydown.end.prevent="focusEntry(-1)"
        >
            <button
                v-for="item in items"
                :key="item.action"
                type="button"
                role="menuitem"
                tabindex="-1"
                class="flex min-h-11 w-full cursor-pointer items-center gap-3 px-3 text-left text-sm lg:pointer-fine:min-h-9"
                :class="
                    item.action === 'remove'
                        ? 'text-error hover:bg-error/10 focus-visible:bg-error/10'
                        : 'hover:bg-base-content/8 focus-visible:bg-base-content/8'
                "
                @click="choose(item.action)"
            >
                <component
                    :is="item.icon"
                    class="h-4.5 w-4.5 shrink-0"
                    :class="item.action !== 'remove' && actionHue(item.icon)"
                    aria-hidden="true"
                />
                {{ item.label }}
            </button>
        </div>
    </div>
</template>
