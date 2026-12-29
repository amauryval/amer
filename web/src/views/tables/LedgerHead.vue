<script setup lang="ts">
import { LEDGER_HEAD } from './ledger'

// The inputs carry their own labels: these headings are for the eye alone.
defineProps<{ titles: string[] }>()
</script>

<template>
    <div :class="LEDGER_HEAD" aria-hidden="true">
        <span />
        <span v-for="title in titles" :key="title" class="eyebrow">{{ title }}</span>
    </div>
</template>
