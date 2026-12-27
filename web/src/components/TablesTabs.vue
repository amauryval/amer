<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '@/i18n/text'

const route = useRoute()

const tabs = computed(() => {
    const onDiagram = route.name === 'diagram'
    return [
        { name: 'tables', label: t('tables.list'), active: !onDiagram },
        { name: 'diagram', label: t('tables.diagram'), active: onDiagram }
    ]
})
</script>

<template>
    <nav class="tabs tabs-border" :aria-label="t('tables.views')">
        <RouterLink
            v-for="tab in tabs"
            :key="tab.name"
            :to="{ name: tab.name }"
            class="tab"
            :class="{ 'tab-active': tab.active }"
            :aria-current="tab.active ? 'page' : undefined"
        >
            {{ tab.label }}
        </RouterLink>
    </nav>
</template>
