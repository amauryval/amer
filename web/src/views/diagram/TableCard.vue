<script setup lang="ts">
import { computed } from 'vue'
import { KeyRound, Link2, Spline } from '@lucide/vue'
import type { FieldDefinition } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import { targetOf } from '@/components/references'
import { t } from '@/i18n/text'
import { CARD_WIDTH, HEADER_HEIGHT, ROW_HEIGHT, type Card } from './layout'

const props = defineProps<{ card: Card; targeted: boolean }>()
const emit = defineEmits<{ pull: [event: PointerEvent]; press: [] }>()

const COLUMN = 'id'

const countOf = (field: FieldDefinition) => {
    if (field.unique) return t('links.unique')
    return t(field.type === 'relations' ? 'links.manyShort' : 'links.one')
}

const rows = computed(() =>
    props.card.table.fields.map((field) => {
        const to = targetOf(field)
        return {
            name: field.name,
            type: t(`fieldType.${field.type || 'other'}`),
            reference: to
                ? t('links.reference', { from: props.card.name, field: field.name, to })
                : '',
            count: to ? countOf(field) : ''
        }
    })
)
</script>

<template>
    <section
        class="absolute rounded-md bg-base-100 shadow-sm"
        :class="targeted ? 'ring-2 ring-primary' : 'ring-1 ring-base-content/20'"
        :data-table="card.name"
        :style="{
            left: `${card.x}px`,
            top: `${card.y}px`,
            width: `${CARD_WIDTH}px`,
            height: `${card.height}px`
        }"
    >
        <header
            class="flex items-center gap-2 rounded-t-md border-b border-base-content/15 bg-base-200 pr-1 pl-3"
            :style="{ height: `${HEADER_HEIGHT}px` }"
        >
            <h3 class="min-w-0 flex-1 truncate text-sm font-semibold">
                <RouterLink
                    class="link-hover link"
                    :title="card.name"
                    :to="{ name: 'table', params: { table: card.name } }"
                >
                    {{ card.name }}
                </RouterLink>
            </h3>
            <IconButton
                v-if="!card.table.component"
                :icon="Spline"
                :label="t('diagram.handle', { name: card.name })"
                variant="ghost"
                class="shrink-0 cursor-crosshair touch-none"
                @pointerdown="emit('pull', $event)"
                @click="emit('press')"
            />
        </header>
        <ul>
            <li
                class="flex items-center gap-2 px-3 text-xs"
                :title="t('tables.primaryKey')"
                :style="{ height: `${ROW_HEIGHT}px` }"
            >
                <KeyRound class="h-3.5 w-3.5 shrink-0 text-base-content/65" aria-hidden="true" />
                <span class="font-semibold">{{ COLUMN }}</span>
            </li>
            <li
                v-for="row in rows"
                :key="row.name"
                class="flex items-center gap-2 px-3 text-xs"
                :title="row.reference || row.name"
                :style="{ height: `${ROW_HEIGHT}px` }"
            >
                <Link2
                    v-if="row.reference"
                    class="h-3.5 w-3.5 shrink-0 text-base-content/65"
                    aria-hidden="true"
                />
                <span v-else class="w-3.5 shrink-0" />
                <span class="min-w-0 flex-1 truncate" :aria-hidden="row.reference !== ''">{{
                    row.name
                }}</span>
                <span v-if="row.reference" class="sr-only">{{ row.reference }}</span>
                <span v-if="row.reference" class="sr-only">{{ row.count }}</span>
                <span v-else class="max-w-24 shrink-0 truncate text-base-content/65">{{
                    row.type
                }}</span>
            </li>
        </ul>
    </section>
</template>
