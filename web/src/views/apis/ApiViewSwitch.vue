<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { List, ListTree } from '@lucide/vue'
import ChoiceGroup from '@/components/ChoiceGroup.vue'
import { t } from '@/i18n/text'
import { viewOf, withView, type View } from './viewAddress'

const route = useRoute()
const router = useRouter()

const view = computed(() => viewOf(route.query))

const choices = [
    { value: 'list', label: t('apis.tree.list'), icon: List },
    { value: 'tree', label: t('apis.tree.tree'), icon: ListTree }
] as const

const show = (chosen: View) => router.push({ query: withView(route.query, chosen) })
</script>

<template>
    <ChoiceGroup
        class="shrink-0"
        :label="t('apis.tree.view')"
        :choices="choices"
        :model-value="view"
        @update:model-value="show"
    />
</template>
