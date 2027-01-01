<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue'
import { Maximize2, X } from '@lucide/vue'
import type { FieldDefinition } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import HelpLink from '@/components/HelpLink.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { useHelpChapter } from '@/help/useHelpPanel'
import { countText, t } from '@/i18n/text'
import BaseMap from '../BaseMap.vue'
import { useBackground } from '../useBackground'
import type { Drawing } from './context'
import EditToolbar from './EditToolbar.vue'
import EnlargedHead from './EnlargedHead.vue'
import { useEditMap } from './useEditMap'
import { useFullScreen } from './useFullScreen'

const props = defineProps<{ field: FieldDefinition; drawing: Drawing }>()
const emit = defineEmits<{ close: [] }>()
const value = defineModel<string>({ required: true })

const { editor, status, mapReady, styleReady, fit } = useEditMap({
    drawing: props.drawing,
    field: props.field,
    text: () => value.value,
    write: (text) => (value.value = text)
})
const { read, view, tool, refused, topologyOn, shared } = editor

const { background, defaultPlace } = useBackground()
const silent = ref(false)
const unsupported = ref(false)
const root = useTemplateRef<HTMLElement>('root')
const form = props.drawing.form
const { full } = form
const { toggle } = useFullScreen(root, full)

// A geometry shown is framed by the map itself.
const place = form.place.value ?? (read.value.kind === 'geometry' ? null : props.drawing.place())

watch(
    () => view.value.points.length > 0,
    (sketching) => (form.sketching.value = sketching),
    { immediate: true }
)
onBeforeUnmount(() => (form.sketching.value = false))
// The buttons are disabled while saving: the focus stays in the dialog, for one over it to
// give it back.
watch(
    () => form.saving(),
    (saving) => {
        if (saving && full.value) root.value?.focus()
    }
)

const invalid = computed(() => read.value.kind === 'invalid')
const hint = computed(() => {
    if (tool.value) return t('map.edit.drawHint')
    return t(view.value.geometry ? 'map.edit.editHint' : 'map.edit.emptyHint')
})
const aroundNotice = computed(() => {
    if (status.value === 'many') return t('map.edit.many')
    if (status.value === 'failed') return t('map.edit.aroundFailed')
    if (!topologyOn.value) return ''
    if (status.value === 'reading') return t('map.edit.reading')
    return view.value.geometry ? countText('map.edit.shared', shared.value.length) : ''
})
const notices = computed(() =>
    [
        refused.value ? t('map.edit.holeOutside') : '',
        aroundNotice.value,
        silent.value ? t('map.silent') : ''
    ].filter((notice) => notice !== '')
)

useHelpChapter('maps')
</script>

<template>
    <!-- Moved, never made again: the map, the drawing and its steps stay as they are. -->
    <Teleport to="body" :disabled="!full">
        <div v-if="full" class="fixed inset-0 z-60 bg-black/45" @click="toggle" />
        <div
            ref="root"
            class="flex min-w-0 flex-col gap-2 outline-none"
            :class="{ 'panel fixed inset-0 z-60 p-3 sm:inset-4 sm:rounded-box': full }"
            :role="full ? 'dialog' : undefined"
            :aria-modal="full || undefined"
            :aria-label="full ? field.name : undefined"
            tabindex="-1"
        >
            <EnlargedHead v-if="full" :name="field.name" :form="form" @reduce="toggle" />
            <!-- While the form saves, the map moved out of it is locked as the form is. -->
            <fieldset class="contents" :disabled="form.saving()">
                <!-- Always there, whatever the map can show. -->
                <div class="flex items-start gap-1">
                    <EditToolbar
                        v-if="!unsupported && !invalid"
                        class="min-w-0 flex-1"
                        :editor="editor"
                        :shape="field.shape ?? 'point'"
                        @fit="fit"
                    />
                    <IconButton
                        v-if="!unsupported && !full"
                        tone="plain"
                        class="ml-auto shrink-0"
                        :icon="Maximize2"
                        :label="t('map.edit.enlarge')"
                        @click="toggle"
                    />
                    <!-- The panel would be behind the map enlarged. -->
                    <HelpLink v-if="!full" topic="maps/topology" :label="t('map.edit.topology')" />
                    <IconButton
                        v-if="!full"
                        tone="plain"
                        class="shrink-0"
                        :class="{ 'ml-auto': unsupported }"
                        :icon="X"
                        :label="t('map.edit.close')"
                        @click="emit('close')"
                    />
                </div>
                <AlertMessage v-if="unsupported" type="warning" :message="t('map.unsupported')" />
                <template v-else>
                    <AlertMessage v-if="invalid" type="warning" :message="t('map.edit.invalid')" />
                    <div
                        class="panel relative flex flex-col overflow-hidden rounded-box"
                        :class="full ? 'min-h-0 flex-1' : 'h-96 max-h-[70vh]'"
                    >
                        <BaseMap
                            :default-place="defaultPlace"
                            v-if="background"
                            :background="background"
                            :place="place"
                            @map-ready="mapReady"
                            @style-ready="styleReady"
                            @silent="silent = $event"
                            @unsupported="unsupported = true"
                        />
                        <LoadingSpinner v-else :message="t('common.loading')" />
                        <!-- Over the map: beside it they would resize it, which reads the records
                             around again and changes them, without end. -->
                        <div
                            class="pointer-events-none absolute top-2 right-12 left-2 z-10 flex flex-col gap-1"
                            role="status"
                        >
                            <p
                                v-for="notice in notices"
                                :key="notice"
                                class="self-start rounded-field bg-base-100/90 px-2 py-1 text-xs"
                            >
                                {{ notice }}
                            </p>
                        </div>
                    </div>
                    <p v-if="!invalid" class="text-xs text-base-content/65" role="status">
                        {{ hint }}
                    </p>
                </template>
            </fieldset>
        </div>
    </Teleport>
</template>
