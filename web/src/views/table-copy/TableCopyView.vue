<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import TableCopyPage from './TableCopyPage.vue'

const route = useRoute()
const id = computed(() => (typeof route.params.id === 'string' ? route.params.id : ''))
</script>

<template>
    <!-- Another file is another page. -->
    <TableCopyPage :id="id" :key="id" />
</template>
