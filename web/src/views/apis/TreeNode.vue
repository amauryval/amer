<script setup lang="ts">
import { ChevronDown, ChevronRight } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

// One entry and its optional children. `name` names the button
// that folds them.
defineProps<{ id: string; name: string; foldable?: boolean; open?: boolean; card?: boolean }>()
defineEmits<{ toggle: [] }>()
defineSlots<{ default?: () => unknown; children?: () => unknown }>()
</script>

<template>
    <li
        class="min-w-0"
        :class="
            card ? 'rounded-box border border-(--rule) bg-base-100' : 'border-t border-(--rule)'
        "
    >
        <div
            class="flex min-h-11 items-start gap-1 rounded-field px-2 focus-visible:outline-2 focus-visible:-outline-offset-2"
            :data-node="id"
            tabindex="-1"
        >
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
        <ul
            v-if="$slots.children && (!foldable || open)"
            :class="card ? 'px-2 pb-2' : 'ml-3 border-l border-(--rule) sm:ml-6'"
        >
            <slot name="children" />
        </ul>
    </li>
</template>
