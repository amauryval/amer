<script setup lang="ts">
import { computed, ref, useId, useTemplateRef, watch } from 'vue'
import { useConfirm } from '@/components/composables/useConfirm'
import { t } from '@/i18n/text'
import DiagramToolbar from './DiagramToolbar.vue'
import { CARD_WIDTH, HEADER_HEIGHT } from './layout'
import TableCard from './TableCard.vue'
import { useCardInView } from './useCardInView'
import { useCardMove } from './useCardMove'
import type { DiagramPlaces } from './useDiagramPlaces'
import { useDiagramZoom } from './useDiagramZoom'
import { useLinkDrag } from './useLinkDrag'
import { usePan } from './usePan'

const props = defineProps<{
    places: DiagramPlaces
    focused: string
    // The table whose panel is open, '' for none or a new one.
    edited: string
    // Whether a panel is open: its save is then the main action.
    panelled: boolean
    // A card to bring into view, anew at each object.
    revealed: { name: string } | null
}>()
const emit = defineEmits<{
    link: [source: string, target: string]
    edit: [name: string]
    create: []
}>()

// The refs of the composable, read at the top level for the template.
const { diagram, kept, readable } = props.places

const frame = useTemplateRef<HTMLElement>('frame')
const area = useTemplateRef<HTMLElement>('area')
const hint = useId()

const cardOf = (name: string) => diagram.value.cards.find((card) => card.name === name)

const { zoom, zoomIn, zoomOut, actualSize, fit } = useDiagramZoom(
    () => frame.value,
    () => diagram.value
)

const { reveal } = useCardInView(
    { frame: () => frame.value, zoom: () => zoom.value, card: cardOf },
    () => props.focused
)
watch(
    () => props.revealed,
    (asked) => {
        if (asked) reveal(asked.name)
    },
    { flush: 'post' }
)

const { source, pointer, over, start } = useLinkDrag(
    () => area.value,
    () => zoom.value,
    (from, to) => emit('link', from, to)
)

const {
    moving,
    start: grab,
    nudge
} = useCardMove({
    area: () => area.value,
    zoom: () => zoom.value,
    card: cardOf,
    places: props.places
})

// The card moved last stays over those it was put on.
const lifted = ref('')
watch(moving, (name) => {
    if (name !== null) lifted.value = name
})

const { pan } = usePan(() => frame.value)

const { confirmDialog } = useConfirm()
const arrange = async () => {
    if (await confirmDialog(t('diagram.arrangeQuestion'))) props.places.arrange()
}

const pulled = computed(() => {
    const card = source.value === null ? undefined : cardOf(source.value)
    const end = pointer.value
    if (!card || !end) return ''
    return `M ${card.x + CARD_WIDTH} ${card.y + HEADER_HEIGHT / 2} L ${end.x} ${end.y}`
})
</script>

<template>
    <div class="flex min-h-0 flex-col gap-2">
        <DiagramToolbar
            :zoom="zoom"
            :arrangeable="kept && readable"
            :main="!panelled"
            @create="emit('create')"
            @zoom-in="zoomIn"
            @zoom-out="zoomOut"
            @actual-size="actualSize"
            @fit="fit"
            @arrange="arrange"
        />
        <div
            ref="frame"
            class="app-canvas relative min-h-0 flex-1 overflow-auto rounded-box border border-(--rule) pointer-fine:cursor-grab"
            @pointerdown="pan"
        >
            <p :id="hint" class="sr-only">{{ t('diagram.moveHint') }}</p>
            <div
                class="relative overflow-hidden"
                :style="{
                    width: `${diagram.width * zoom}px`,
                    height: `${diagram.height * zoom}px`
                }"
            >
                <div
                    ref="area"
                    class="absolute top-0 left-0 origin-top-left select-none"
                    :style="{
                        width: `${diagram.width}px`,
                        height: `${diagram.height}px`,
                        transform: `scale(${zoom})`
                    }"
                >
                    <svg
                        class="absolute inset-0"
                        :width="diagram.width"
                        :height="diagram.height"
                        aria-hidden="true"
                    >
                        <g v-for="line in diagram.lines" :key="line.key">
                            <path
                                class="fill-none stroke-(--edge)"
                                stroke-width="1.5"
                                :d="line.path"
                            />
                            <text
                                v-for="(end, position) in [line.source, line.target]"
                                :key="position"
                                class="ident fill-base-content stroke-base-200 stroke-4 text-xs [paint-order:stroke]"
                                text-anchor="middle"
                                :x="end.x"
                                :y="end.y"
                            >
                                {{ end.text }}
                            </text>
                        </g>
                        <path
                            v-if="pulled"
                            class="fill-none stroke-mark"
                            stroke-width="2"
                            stroke-dasharray="4 4"
                            :d="pulled"
                        />
                    </svg>
                    <TableCard
                        v-for="card in diagram.cards"
                        :key="card.name"
                        :card="card"
                        :class="{ 'z-10': card.name === lifted }"
                        :targeted="[over, focused, edited].includes(card.name)"
                        :hint="readable ? hint : undefined"
                        @pull="start($event, card.name)"
                        @press="emit('link', card.name, '')"
                        @edit="emit('edit', card.name)"
                        @grab="grab($event, card.name)"
                        @nudge="nudge($event, card.name)"
                    />
                </div>
            </div>
        </div>
    </div>
</template>
