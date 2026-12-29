<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import type { FieldDraft, TableDraft } from './draft'
import KeyHolder from './KeyHolder.vue'
import LinkMeaning from './LinkMeaning.vue'
import LinkSettings from './LinkSettings.vue'
import LinkTarget from './LinkTarget.vue'
import type { Place } from './placement'
import SavedDefault from './SavedDefault.vue'

// A key drawn as what it is: the field that holds it, then the id it points at.
defineProps<{ draft: TableDraft; texts: (place: Place) => string[]; tables: string[] }>()
const emit = defineEmits<{ hold: [holder: number | null] }>()
const field = defineModel<FieldDraft>({ required: true })
</script>

<template>
    <div class="@container flex flex-col gap-3">
        <div class="grid gap-1 @md:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] @md:gap-2">
            <KeyHolder v-model="field" :draft="draft" :texts="texts" @hold="emit('hold', $event)" />
            <ArrowRight
                class="h-5 w-5 self-center justify-self-center text-base-content/60 @max-md:rotate-90"
                aria-hidden="true"
            />
            <LinkTarget v-model="field" :draft="draft" :texts="texts" :tables="tables" />
        </div>
        <LinkMeaning :draft="draft" :field="field" />
        <LinkSettings v-model="field" :draft="draft" :texts="texts" />
        <SavedDefault v-model="field" />
    </div>
</template>
