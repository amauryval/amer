<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue'
import { Columns3, RotateCcw } from '@lucide/vue'
import ButtonFace from '@/components/ButtonFace.vue'
import { buttonClasses } from '@/components/buttonTone'
import IconButton from '@/components/IconButton.vue'
import { useDismiss } from '@/components/shell/useDismiss'
import { t } from '@/i18n/text'
import type { PickedColumn } from './types'

const props = defineProps<{ columns: PickedColumn[]; shown: string[] }>()
const emit = defineEmits<{ toggle: [id: string]; reset: [] }>()

const root = useTemplateRef<HTMLElement>('root')
const trigger = useTemplateRef<HTMLElement>('trigger')
const { isOpen, toggle, closeOnFocusOut } = useDismiss(root, trigger)

const query = ref('')
const fold = (text: string) =>
    text
        .normalize('NFD')
        .replace(/\p{Diacritic}/gu, '')
        .toLowerCase()
const found = computed(() => {
    const wanted = fold(query.value.trim())
    return props.columns.filter(({ label }) => fold(label).includes(wanted))
})
</script>

<template>
    <div ref="root" class="relative" @focusout="closeOnFocusOut">
        <button
            ref="trigger"
            type="button"
            :class="buttonClasses('plain')"
            :title="t('dataTable.columns')"
            :aria-label="t('dataTable.columns')"
            :aria-expanded="isOpen"
            @click="toggle"
        >
            <ButtonFace :icon="Columns3" :label="t('dataTable.columns')" />
        </button>
        <!-- Focusable, so that a click on a name keeps the focus in the panel. -->
        <div
            v-if="isOpen"
            class="panel pop-in absolute top-full right-0 z-40 mt-1 flex w-72 flex-col gap-2 rounded-box p-3 shadow-xl"
            role="group"
            tabindex="-1"
            :aria-label="t('dataTable.columns')"
        >
            <div class="flex items-center gap-1">
                <input
                    v-model="query"
                    type="search"
                    class="input input-sm w-full min-w-0"
                    :placeholder="t('dataTable.searchColumns')"
                    :aria-label="t('dataTable.searchColumns')"
                />
                <IconButton
                    tone="plain"
                    :icon="RotateCcw"
                    :label="t('dataTable.reset')"
                    @click="emit('reset')"
                />
            </div>
            <p class="text-xs text-base-content/65" role="status">
                {{ t('dataTable.shown', { shown: shown.length, total: columns.length }) }}
            </p>
            <div class="flex max-h-[min(18rem,40dvh)] flex-col overflow-y-auto">
                <p v-if="found.length === 0" class="text-sm text-base-content/65">
                    {{ t('dataTable.noColumn') }}
                </p>
                <label
                    v-for="column in found"
                    :key="column.id"
                    class="flex min-h-8 shrink-0 cursor-pointer items-center gap-2 text-sm pointer-coarse:min-h-11"
                >
                    <input
                        type="checkbox"
                        class="checkbox checkbox-sm"
                        :checked="shown.includes(column.id)"
                        @change="emit('toggle', column.id)"
                    />
                    <span class="truncate" :title="column.label">{{ column.label }}</span>
                </label>
            </div>
        </div>
    </div>
</template>
