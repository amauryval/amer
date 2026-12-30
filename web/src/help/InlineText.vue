<script setup lang="ts">
import { computed } from 'vue'
import { partsOf } from './inline'

const props = defineProps<{ text: string }>()

const parts = computed(() => partsOf(props.text))
</script>

<template>
    <template v-for="(part, position) in parts" :key="position">
        <strong v-if="part.kind === 'name'" class="font-semibold">{{ part.text }}</strong>
        <code v-else-if="part.kind === 'code'" class="ident wrap-anywhere">{{ part.text }}</code>
        <template v-else>{{ part.text }}</template>
    </template>
</template>
