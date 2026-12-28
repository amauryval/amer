<script setup lang="ts" generic="Item extends { id: string; label: string }">
import { ArrowDown, ArrowUp, X } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

const props = defineProps<{ items: Item[]; many: boolean; unlinkLabel: string }>()
const emit = defineEmits<{ change: [ids: string[]] }>()
defineSlots<{ default?: (slot: { item: Item }) => unknown }>()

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
    <component :is="many ? 'ol' : 'ul'" v-if="items.length > 0" class="flex flex-col gap-1">
        <li
            v-for="(item, position) in items"
            :key="item.id"
            class="flex flex-wrap items-center gap-1"
        >
            <div class="min-w-0 grow basis-48">
                <slot :item="item">
                    <span class="block truncate text-sm">{{ item.label }}</span>
                </slot>
            </div>
            <div class="ml-auto flex shrink-0 gap-1">
                <template v-if="many">
                    <IconButton
                        tone="move"
                        :icon="ArrowUp"
                        :label="t('records.moveUp', { name: item.label })"
                        :disabled="position === 0"
                        @click="move(position, -1)"
                    />
                    <IconButton
                        tone="move"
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
    <p v-else class="text-sm text-base-content/65">{{ t('value.none') }}</p>
</template>
