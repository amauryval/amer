<script setup lang="ts" generic="Item extends { id: string; label: string }">
import { ArrowDown, ArrowUp, X } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

const props = defineProps<{
    items: Item[]
    many: boolean
    unlinkLabel: string
    // The entry lays its parts and its own actions in the row, beside those of the list.
    spread?: boolean
}>()
const emit = defineEmits<{ change: [ids: string[]] }>()
defineSlots<{
    default?: (slot: { item: Item }) => unknown
    actions?: (slot: { item: Item }) => unknown
}>()

const ids = () => props.items.map((item) => item.id)

const remove = (id: string) =>
    emit(
        'change',
        ids().filter((other) => other !== id)
    )

const move = (position: number, step: number) => {
    const moved = ids()
    const [id] = moved.splice(position, 1)
    if (id === undefined) return
    moved.splice(position + step, 0, id)
    emit('change', moved)
}
</script>

<template>
    <component :is="many ? 'ol' : 'ul'" v-if="items.length > 0" class="divide-y divide-(--rule)">
        <li
            v-for="(item, position) in items"
            :key="item.id"
            class="flex min-h-9 flex-wrap items-center gap-x-2 gap-y-1 py-1 pr-1 pl-3"
        >
            <div :class="spread ? 'contents' : 'min-w-0 grow basis-48'">
                <slot :item="item">
                    <span class="block truncate text-sm">{{ item.label }}</span>
                </slot>
            </div>
            <div class="flex shrink-0 gap-1" :class="{ 'ml-auto': !spread }">
                <slot name="actions" :item="item" />
                <template v-if="many">
                    <IconButton
                        tone="plain"
                        :icon="ArrowUp"
                        :label="t('records.moveUp', { name: item.label })"
                        :disabled="position === 0"
                        @click="move(position, -1)"
                    />
                    <IconButton
                        tone="plain"
                        :icon="ArrowDown"
                        :label="t('records.moveDown', { name: item.label })"
                        :disabled="position === items.length - 1"
                        @click="move(position, 1)"
                    />
                </template>
                <IconButton
                    tone="remove"
                    :icon="X"
                    :label="many ? t('records.removeItem', { name: item.label }) : unlinkLabel"
                    @click="remove(item.id)"
                />
            </div>
        </li>
    </component>
</template>
