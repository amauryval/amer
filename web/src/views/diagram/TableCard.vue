<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { KeyRound, Pencil, Spline } from '@lucide/vue'
import type { FieldDefinition } from '@/api/schema'
import { accessOfTable } from '@/components/access'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import { isChoiceList, kindName } from '@/components/fieldKinds'
import IconButton from '@/components/IconButton.vue'
import SeaMark from '@/components/SeaMark.vue'
import { targetOf } from '@/components/references'
import { t } from '@/i18n/text'
import { FIELD_HUES } from '@/components/iconHues'
import { CARD_WIDTH, HEADER_HEIGHT, ROW_HEIGHT, type Card } from './layout'

// `hint` names what tells how to move the card, absent when it does not move.
const props = defineProps<{ card: Card; targeted: boolean; hint?: string }>()
const emit = defineEmits<{
    pull: [event: PointerEvent]
    press: []
    edit: []
    grab: [event: PointerEvent]
    nudge: [event: KeyboardEvent]
}>()

const COLUMN = 'id'

const router = useRouter()

// The address keeps the card left, for the browser's Back.
const open = async (event: MouseEvent) => {
    if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey)
        return
    event.preventDefault()
    const table = props.card.name
    await router.replace({ name: 'diagram', query: { table } })
    await router.push({ name: 'table', params: { table } })
}

const countOf = (field: FieldDefinition) => {
    if (field.unique) return t('links.unique')
    return t(field.type === 'relations' ? 'links.manyShort' : 'links.one')
}

const rows = computed(() =>
    props.card.table.fields.map((field) => {
        const to = targetOf(field)
        return {
            name: field.name,
            kind: field.type,
            choices: isChoiceList(field),
            shape: field.shape,
            type: kindName(field.type, isChoiceList(field)),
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
        class="absolute cursor-auto rounded-field bg-base-100 ring-1 hover:ring-mark focus-within:ring-mark"
        :class="targeted ? 'ring-2 ring-mark' : 'ring-(--edge)'"
        :data-table="card.name"
        :style="{
            left: `${card.x}px`,
            top: `${card.y}px`,
            width: `${CARD_WIDTH}px`,
            height: `${card.height}px`
        }"
    >
        <header
            class="flex items-center gap-1.5 border-b border-(--edge) pr-1 pl-3"
            :class="{ 'cursor-grab touch-none': hint }"
            :style="{ height: `${HEADER_HEIGHT}px` }"
            @pointerdown="emit('grab', $event)"
        >
            <SeaMark :access="accessOfTable(card.table)" />
            <h3 class="min-w-0 flex-1 truncate text-sm font-semibold">
                <RouterLink
                    v-slot="{ href }"
                    custom
                    :to="{ name: 'table', params: { table: card.name } }"
                >
                    <a
                        class="ident link-hover link block truncate leading-11"
                        :href="href"
                        :title="card.name"
                        draggable="false"
                        :aria-describedby="hint"
                        :aria-keyshortcuts="
                            hint ? 'ArrowUp ArrowDown ArrowLeft ArrowRight' : undefined
                        "
                        @click="open"
                        @keydown="emit('nudge', $event)"
                    >
                        {{ card.name }}
                    </a>
                </RouterLink>
            </h3>
            <IconButton
                tone="plain"
                v-if="!card.table.component"
                :icon="Pencil"
                :label="t('diagram.edit', { name: card.name })"
                class="shrink-0"
                @click="emit('edit')"
            />
            <IconButton
                tone="plain"
                v-if="!card.table.component"
                :icon="Spline"
                :label="t('diagram.handle', { name: card.name })"
                class="shrink-0 cursor-crosshair touch-none"
                @pointerdown="emit('pull', $event)"
                @click="emit('press')"
            />
        </header>
        <ul class="divide-y divide-(--rule)">
            <li
                class="flex items-center gap-2 px-3 text-xs"
                :title="t('tables.primaryKey')"
                :style="{ height: `${ROW_HEIGHT}px` }"
            >
                <KeyRound
                    class="h-3.5 w-3.5 shrink-0"
                    :class="FIELD_HUES.relation"
                    aria-hidden="true"
                />
                <span class="ident font-semibold">{{ COLUMN }}</span>
            </li>
            <li
                v-for="row in rows"
                :key="row.name"
                class="flex items-center gap-2 px-3 text-xs hover:bg-base-content/5"
                :title="row.reference || row.name"
                :style="{ height: `${ROW_HEIGHT}px` }"
            >
                <FieldTypeIcon :type="row.kind" :choices="row.choices" :shape="row.shape" />
                <span class="ident min-w-0 flex-1 truncate" :aria-hidden="row.reference !== ''">{{
                    row.name
                }}</span>
                <span v-if="row.reference" class="sr-only">{{ row.reference }}</span>
                <span v-if="row.reference" class="shrink-0 text-base-content/65">{{
                    row.count
                }}</span>
                <span v-else class="max-w-28 shrink-0 truncate text-base-content/65">{{
                    row.type
                }}</span>
            </li>
        </ul>
    </section>
</template>
