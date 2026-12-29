<script setup lang="ts">
import { computed } from 'vue'
import { t } from '@/i18n/text'
import { isLink, type FieldDraft, type TableDraft } from './draft'
import { targetName } from './keyDraft'

const props = defineProps<{ draft: TableDraft; field: FieldDraft }>()

// What making a key of a field in place takes away, which its drawing does not show.
const sentence = computed(() => {
    const { original } = props.field
    const to = targetName(props.draft, props.field)
    if (!props.draft.was || !original || isLink({ ...props.field, type: original.type })) return ''
    return to ? t('links.lost', { name: original.name, to }) : ''
})
</script>

<template>
    <p v-if="sentence" class="text-xs text-base-content/65" role="status">{{ sentence }}</p>
</template>
