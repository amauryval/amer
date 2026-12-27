<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import type { Schema } from '@/api/schema'
import { CARD_WIDTH, HEADER_HEIGHT, layoutDiagram } from './layout'
import TableCard from './TableCard.vue'
import { useLinkDrag } from './useLinkDrag'

const props = defineProps<{ schema: Schema }>()
const emit = defineEmits<{ link: [source: string, target: string] }>()

const diagram = computed(() => layoutDiagram(props.schema))

const area = useTemplateRef<HTMLElement>('area')

const { source, pointer, over, start } = useLinkDrag(
    () => area.value,
    (from, to) => emit('link', from, to)
)

const pulled = computed(() => {
    const card = diagram.value.cards.find(({ name }) => name === source.value)
    const end = pointer.value
    if (!card || !end) return ''
    return `M ${card.x + CARD_WIDTH} ${card.y + HEADER_HEIGHT / 2} L ${end.x} ${end.y}`
})
</script>

<template>
    <div class="overflow-auto rounded-lg border border-base-content/10">
        <div
            ref="area"
            class="relative select-none"
            :style="{ width: `${diagram.width}px`, height: `${diagram.height}px` }"
        >
            <svg
                class="absolute inset-0"
                :width="diagram.width"
                :height="diagram.height"
                aria-hidden="true"
            >
                <g v-for="line in diagram.lines" :key="line.key">
                    <path
                        class="fill-none stroke-base-content/45"
                        stroke-width="1.5"
                        :d="line.path"
                    />
                    <text
                        v-for="(end, position) in [line.source, line.target]"
                        :key="position"
                        class="fill-base-content text-xs"
                        text-anchor="middle"
                        :x="end.x"
                        :y="end.y"
                    >
                        {{ end.text }}
                    </text>
                </g>
                <path
                    v-if="pulled"
                    class="fill-none stroke-primary"
                    stroke-width="2"
                    stroke-dasharray="4 4"
                    :d="pulled"
                />
            </svg>
            <TableCard
                v-for="card in diagram.cards"
                :key="card.name"
                :card="card"
                :targeted="card.name === over"
                @pull="start($event, card.name)"
                @press="emit('link', card.name, '')"
            />
        </div>
    </div>
</template>
