<script lang="ts">
export type Direction = 'ascending' | 'descending' | undefined
</script>

<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDown, ArrowUp, ArrowUpDown } from '@lucide/vue'

const props = defineProps<{
    title: string
    sortable: boolean
    direction: Direction
}>()
defineEmits<{ sort: [] }>()

const icon = computed(() => {
    if (!props.direction) return ArrowUpDown
    return props.direction === 'ascending' ? ArrowUp : ArrowDown
})
</script>

<template>
    <th scope="col" :aria-sort="direction">
        <button
            v-if="sortable"
            type="button"
            class="inline-flex cursor-pointer items-center gap-1 py-2 whitespace-nowrap hover:text-primary"
            @click="$emit('sort')"
        >
            {{ title }}
            <component
                :is="icon"
                class="h-3 w-3 shrink-0"
                :class="{ 'opacity-40': !direction }"
                aria-hidden="true"
            />
        </button>
        <template v-else>{{ title }}</template>
    </th>
</template>
