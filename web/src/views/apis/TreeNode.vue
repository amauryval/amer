<script setup lang="ts">
import { ChevronDown, ChevronRight } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

// One entry of the tree and, under lines that join them to it, its children. `name` names the button
// that folds them.
defineProps<{ id: string; name: string; foldable?: boolean; open?: boolean }>()
defineEmits<{ toggle: [] }>()
defineSlots<{ default?: () => unknown; children?: () => unknown }>()
</script>

<template>
    <li class="min-w-0">
        <div class="flex min-h-11 items-start gap-1 rounded-field" :data-node="id" tabindex="-1">
            <span v-if="foldable" class="flex h-11 shrink-0 items-center">
                <IconButton
                    tone="plain"
                    :icon="open ? ChevronDown : ChevronRight"
                    :label="t(open ? 'apis.tree.fold' : 'apis.tree.unfold', { name })"
                    :aria-expanded="open"
                    @click="$emit('toggle')"
                />
            </span>
            <div
                class="flex min-h-11 min-w-0 flex-1 flex-wrap content-center items-center gap-x-3 gap-y-1"
            >
                <slot />
            </div>
        </div>
        <ul v-if="$slots.children && (!foldable || open)" class="branches">
            <slot name="children" />
        </ul>
    </li>
</template>

<style scoped>
/* The lines from a parent to its children: a trunk, and an elbow to the first line of each. */
.branches {
    margin-left: 0.5rem;
}

@media (width >= 40rem) {
    .branches {
        margin-left: 1rem;
    }
}

.branches > :deep(li) {
    position: relative;
    padding-left: 0.75rem;
}

.branches > :deep(li)::before {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: 0;
    border-left: 1px solid var(--edge);
}

.branches > :deep(li:last-child)::before {
    bottom: auto;
    height: 1.375rem;
}

.branches > :deep(li)::after {
    content: '';
    position: absolute;
    top: 1.375rem;
    left: 0;
    width: 0.625rem;
    border-top: 1px solid var(--edge);
}
</style>
