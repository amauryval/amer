<script setup lang="ts">
import BackButton from './BackButton.vue'
import SaveActions from './SaveActions.vue'

defineProps<{
    title: string
    editable: boolean
    removable: boolean
    dirty: boolean
    saving: boolean
    blocked?: boolean
    // What is not created yet is saved even unchanged.
    fresh?: boolean
    // The title is a name the machine reads.
    ident?: boolean
}>()
const emit = defineEmits<{ save: []; remove: []; undo: [] }>()
</script>

<template>
    <div
        class="pane-head flex flex-wrap items-center justify-between gap-2"
        :class="{ 'pr-[calc(var(--pane-x,0px)+3rem)]': $slots.close }"
    >
        <div class="flex min-w-0 flex-wrap items-center gap-2">
            <BackButton />
            <h2 class="min-w-0 truncate text-xl font-semibold tracking-tight" :class="{ ident }">
                {{ title }}
            </h2>
            <slot name="badges" />
        </div>
        <div v-if="editable" class="ml-auto flex max-w-full shrink-0 gap-2">
            <SaveActions
                :removable="removable"
                :dirty="dirty"
                :saving="saving"
                :blocked="blocked"
                :fresh="fresh"
                @save="emit('save')"
                @remove="emit('remove')"
                @undo="emit('undo')"
            />
        </div>
        <!-- In its corner, whatever the actions wrap to. -->
        <div v-if="$slots.close" class="absolute top-(--pane-y) right-(--pane-x)">
            <slot name="close" />
        </div>
    </div>
</template>
