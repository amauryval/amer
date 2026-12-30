<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { List, Map as MapIcon } from '@lucide/vue'
import type { TableDefinition } from '@/api/schema'
import ChoiceGroup from '@/components/ChoiceGroup.vue'
import { t } from '@/i18n/text'
import { geometryFields, viewOf, withView, type View } from './mapAddress'

const props = defineProps<{ table: TableDefinition | undefined }>()

const route = useRoute()
const router = useRouter()

const view = computed(() => viewOf(route.query, props.table))

const choices = [
    { value: 'list', label: t('map.list'), icon: List },
    { value: 'map', label: t('map.map'), icon: MapIcon }
] as const

const show = (chosen: View) => router.push({ query: withView(route.query, chosen) })
</script>

<template>
    <ChoiceGroup
        v-if="geometryFields(table).length > 0"
        :label="t('map.view')"
        :choices="choices"
        :model-value="view"
        @update:model-value="show"
    />
</template>
