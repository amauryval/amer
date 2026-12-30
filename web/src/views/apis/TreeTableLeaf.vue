<script setup lang="ts">
import { computed } from 'vue'
import SeaMark from '@/components/SeaMark.vue'
import { t } from '@/i18n/text'
import type { TreeTable } from './apiTree'
import TreeLink from './TreeLink.vue'
import TreeNode from './TreeNode.vue'
import TreeWarning from './TreeWarning.vue'

const props = defineProps<{ table: TreeTable }>()

const allowed = computed(() =>
    props.table.allows.map((one) => t(`apis.operation.${one}`)).join(' · ')
)
</script>

<template>
    <TreeNode :id="table.id" :name="table.name">
        <TreeLink ident :to="{ name: 'table', params: { table: table.table } }">
            {{ table.name }}
        </TreeLink>
        <span v-if="table.name !== table.table" class="text-xs break-all text-base-content/65">
            {{ t('apis.realTable', { name: table.table }) }}
        </span>
        <SeaMark :access="table.access" named />
        <span class="text-xs text-base-content/65">{{ allowed }}</span>
        <span v-if="table.apiOff" class="badge badge-sm badge-ghost">
            {{ t('apis.tree.apiOff') }}
        </span>
        <TreeWarning v-for="warning in table.warnings" :key="warning" :warning="warning" />
    </TreeNode>
</template>
