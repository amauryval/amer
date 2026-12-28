<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@lucide/vue'
import { isList } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { isLink, newField, newIndex, newLink, removeField, type TableDraft } from './draft'
import FieldRow from './FieldRow.vue'
import IndexRow from './IndexRow.vue'
import LinkRow from './LinkRow.vue'
import type { Placed } from './placement'
import PrimaryKey from './PrimaryKey.vue'

const props = defineProps<{ placed: Placed; tables: string[] }>()
const draft = defineModel<TableDraft>({ required: true })

// The table itself is a choice of its own.
const targets = computed(() => props.tables.filter((name) => name !== draft.value.was))

const plain = computed(() => draft.value.fields.filter((field) => !isLink(field)))
const links = computed(() => draft.value.fields.filter(isLink))

const columns = computed(() =>
    draft.value.fields
        .filter((field) => !isList(field.type))
        .map((field) => ({ value: field.key, label: field.name }))
)

const removeIndex = (key: number) => {
    draft.value.indexes = draft.value.indexes.filter((index) => index.key !== key)
}
</script>

<template>
    <section class="space-y-2">
        <div class="flex items-center justify-between gap-2">
            <h3 class="eyebrow">{{ t('tables.fields') }}</h3>
            <IconButton
                tone="create"
                :icon="Plus"
                :label="t('tables.addField')"
                @click="draft.fields.push(newField())"
            />
        </div>
        <PrimaryKey />
        <p v-if="plain.length === 0" class="text-sm">{{ t('tables.noFields') }}</p>
        <ul v-else class="space-y-2">
            <FieldRow
                v-for="field in plain"
                :key="field.key"
                :model-value="field"
                :problems="placed.fields.get(field.key) ?? {}"
                @remove="removeField(draft, field.key)"
            />
        </ul>
    </section>
    <section class="space-y-2">
        <div class="flex items-center justify-between gap-2">
            <h3 class="eyebrow">{{ t('links.title') }}</h3>
            <IconButton
                tone="create"
                :icon="Plus"
                :label="t('links.add')"
                @click="draft.fields.push(newLink())"
            />
        </div>
        <p v-if="links.length === 0" class="text-sm">{{ t('links.none') }}</p>
        <ul v-else class="space-y-2">
            <LinkRow
                v-for="link in links"
                :key="link.key"
                :model-value="link"
                :problems="placed.fields.get(link.key) ?? {}"
                :tables="targets"
                :table-name="draft.name"
                @remove="removeField(draft, link.key)"
            />
        </ul>
    </section>
    <section class="space-y-2">
        <div class="flex items-center justify-between gap-2">
            <h3 class="eyebrow">{{ t('tables.indexes') }}</h3>
            <IconButton
                tone="create"
                :icon="Plus"
                :label="t('tables.addIndex')"
                @click="draft.indexes.push(newIndex())"
            />
        </div>
        <p v-if="draft.indexes.length === 0" class="text-sm">{{ t('tables.noIndexes') }}</p>
        <ul v-else class="space-y-2">
            <IndexRow
                v-for="index in draft.indexes"
                :key="index.key"
                :model-value="index"
                :columns="columns"
                :problems="placed.indexes.get(index.key) ?? []"
                @remove="removeIndex(index.key)"
            />
        </ul>
    </section>
</template>
