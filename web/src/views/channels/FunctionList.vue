<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import ListRow from '@/components/ListRow.vue'
import { t } from '@/i18n/text'

const props = defineProps<{ functions: Schema['functions']; query: string; selected: string }>()
defineEmits<{ select: [name: string] }>()

const rows = computed(() => {
    const wanted = props.query.trim().toLowerCase()
    return Object.entries(props.functions)
        .filter(([name]) => name.toLowerCase().includes(wanted))
        .sort(([a], [b]) => a.localeCompare(b))
})
</script>

<template>
    <section v-if="rows.length > 0" class="flex shrink-0 flex-col gap-2">
        <h3 class="eyebrow">{{ t('channels.functions') }}</h3>
        <ListRow
            v-for="[name, found] in rows"
            :key="name"
            :label="name"
            :selected="name === selected"
            @select="$emit('select', name)"
        >
            <template #badges>
                <span
                    class="badge badge-sm"
                    :class="found.public ? 'badge-success' : 'badge-ghost'"
                    >{{ t(found.public ? 'channels.public' : 'channels.closed') }}</span
                >
            </template>
            <span v-if="found.missing" class="badge badge-sm badge-warning">{{
                t('channels.missing')
            }}</span>
        </ListRow>
    </section>
</template>
