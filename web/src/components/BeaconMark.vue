<script setup lang="ts">
defineProps<{ lit?: boolean }>()
</script>

<template>
    <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" class="overflow-visible">
        <g v-if="lit" class="fill-beacon">
            <path class="beam-left" d="M8.6 4.2 1.5 1.6V6.8Z" />
            <path class="beam-right" d="M15.4 4.2 22.5 1.6V6.8Z" />
        </g>
        <path d="M10.2 8h3.6l.93 3H9.27Z" />
        <path d="M8.83 12.4h6.34L18 21.5h-3.6L12 14.6 9.6 21.5H6Z" />
        <circle
            class="fill-beacon"
            cx="12"
            cy="4.2"
            r="2.3"
            stroke="currentColor"
            stroke-width="0.7"
        />
    </svg>
</template>
