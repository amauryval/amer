<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { FileX, Minimize2, Save } from '@lucide/vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import AlertMessage from '@/components/AlertMessage.vue'
import { useSaveAction } from '@/components/composables/useSaveAction'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import type { MapForm } from './context'

// What an enlarged map needs of its form: its save, and what it answered.
const props = defineProps<{ name: string; form: MapForm }>()
const emit = defineEmits<{ reduce: [] }>()

const head = useTemplateRef<HTMLElement>('head')
const dirty = computed(() => props.form.dirty())
const others = computed(() => props.form.others())
const waiting = computed(() => props.form.waiting())
const refused = computed(() => props.form.refused())
const told = computed(
    () =>
        waiting.value.length > 0 ||
        !!refused.value.warning ||
        !!refused.value.error ||
        !!refused.value.failure ||
        refused.value.problems.length > 0
)

const { savable } = useSaveAction(
    () => ({
        dirty: dirty.value,
        saving: props.form.saving(),
        blocked: waiting.value.length > 0,
        fresh: props.form.fresh()
    }),
    () => props.form.save(),
    () => head.value?.closest('[role="dialog"]') ?? null
)
</script>

<template>
    <div ref="head" class="flex flex-wrap items-center gap-2">
        <h2 class="ident min-w-0 truncate text-base font-semibold">{{ name }}</h2>
        <span v-if="dirty" class="badge badge-sm badge-warning">{{ t('schema.dirty') }}</span>
        <span v-if="others > 0" class="text-sm text-base-content/85" role="status">
            {{ countText('map.edit.others', others) }}
        </span>
        <div class="ml-auto flex shrink-0 items-center gap-1">
            <!-- Not the arrow of the drawing's own undo: the two do not drop the same thing. -->
            <IconButton
                v-if="dirty"
                tone="plain"
                named
                class="max-sm:btn-square max-sm:[&>span]:hidden"
                :icon="FileX"
                :label="t('action.undo')"
                :disabled="form.saving()"
                @click="form.undo()"
            />
            <IconButton
                tone="main"
                named
                :icon="Save"
                :label="t('action.save')"
                :disabled="!savable"
                aria-keyshortcuts="Control+S Meta+S"
                @click="form.save()"
            />
            <IconButton
                data-dialog-first
                tone="plain"
                :icon="Minimize2"
                :label="t('map.edit.reduce')"
                @click="emit('reduce')"
            />
        </div>
    </div>
    <!-- Bounded: the map keeps the height. -->
    <div v-if="told" class="flex max-h-32 shrink-0 flex-col gap-1 overflow-y-auto">
        <p v-for="reason in waiting" :key="reason" class="text-sm" role="status">{{ reason }}</p>
        <AlertMessage v-if="refused.warning" type="warning" :message="refused.warning" />
        <AlertMessage v-if="refused.error" type="error" :message="refused.error" />
        <ChangeAlert :failure="refused.failure" :problems="refused.problems" />
    </div>
</template>
