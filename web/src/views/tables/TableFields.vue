<script setup lang="ts">
import DetailSection from '@/components/DetailSection.vue'
import HelpLink from '@/components/HelpLink.vue'
import { computed } from 'vue'
import { Plus } from '@lucide/vue'
import { isList } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import {
    isLink,
    newField,
    newIndex,
    newLink,
    removeField,
    type FieldDraft,
    type TableDraft
} from './draft'
import FieldRow from './FieldRow.vue'
import IndexRow from './IndexRow.vue'
import { asKey, asPlain, holdKey, isAdded } from './keyDraft'
import LedgerHead from './LedgerHead.vue'
import LinkRow from './LinkRow.vue'
import type { Placed } from './placement'
import PrimaryKey from './PrimaryKey.vue'
import { useFocusAdded } from './useFocusAdded'

const props = defineProps<{ placed: Placed; tables: string[] }>()
const draft = defineModel<TableDraft>({ required: true })

// The table itself is a choice of its own.
const targets = computed(() => props.tables.filter((name) => name !== draft.value.was))

const plain = computed(() => draft.value.fields.filter((field) => !isLink(field)))
const links = computed(() => draft.value.fields.filter(isLink))

const columns = computed(() =>
    draft.value.fields
        .filter((field) => !isList(field.type) && field.type !== 'geometry')
        .map((field) => ({ value: field.key, label: field.name }))
)

const removeIndex = (key: number) => {
    draft.value.indexes = draft.value.indexes.filter((index) => index.key !== key)
}

const focusField = useFocusAdded('fieldList')
const focusLink = useFocusAdded('linkList', true)
const focusIndex = useFocusAdded('indexList')

const addField = () => focusField(() => draft.value.fields.push(newField()))
const addLink = () => focusLink(() => draft.value.fields.push(newLink()))
const addIndex = () => focusIndex(() => draft.value.indexes.push(newIndex()))

// A field that changes of section takes the keyboard with it.
const makeKey = (field: FieldDraft) => focusLink(() => asKey(field), field.key)
const makePlain = (field: FieldDraft) => focusField(() => asPlain(field), field.key)

const hold = (link: FieldDraft, holder: number | null) => {
    const key = holdKey(draft.value, link, holder)
    void focusLink(() => {}, key)
}
</script>

<template>
    <DetailSection class="@container items-start" :title="t('tables.fields')">
        <div class="w-full">
            <LedgerHead
                :titles="[t('tables.columnName'), t('fieldProp.type'), t('fieldProp.required')]"
            />
            <ul class="divide-y divide-(--rule) border-b border-(--rule)">
                <PrimaryKey />
            </ul>
            <ul
                v-if="plain.length > 0"
                ref="fieldList"
                class="divide-y divide-(--rule) border-b border-(--rule)"
            >
                <FieldRow
                    v-for="field in plain"
                    :key="field.key"
                    :model-value="field"
                    :saved="draft.was ? field.original?.type : undefined"
                    :added="isAdded(draft, field)"
                    :problems="placed.fields.get(field.key) ?? {}"
                    @remove="removeField(draft, field.key)"
                    @key="makeKey(field)"
                />
            </ul>
        </div>
        <p v-if="plain.length === 0" class="text-sm text-base-content/65">
            {{ t('tables.noFields') }}
        </p>
        <IconButton
            tone="plain"
            named
            :icon="Plus"
            :label="t('tables.addField')"
            @click="addField"
        />
    </DetailSection>
    <DetailSection class="@container items-start" :title="t('links.title')">
        <template #help>
            <HelpLink topic="tables/relations" :label="t('links.title')" />
        </template>
        <p v-if="links.length === 0" class="text-sm text-base-content/65">{{ t('links.none') }}</p>
        <ul v-else ref="linkList" class="w-full divide-y divide-(--rule) border-y border-(--rule)">
            <LinkRow
                v-for="link in links"
                :key="link.key"
                :model-value="link"
                :draft="draft"
                :problems="placed.fields.get(link.key) ?? {}"
                :tables="targets"
                @remove="removeField(draft, link.key)"
                @plain="makePlain(link)"
                @hold="hold(link, $event)"
            />
        </ul>
        <IconButton tone="plain" named :icon="Plus" :label="t('links.add')" @click="addLink" />
    </DetailSection>
    <DetailSection class="items-start" :title="t('tables.indexes')">
        <p v-if="draft.indexes.length === 0" class="text-sm text-base-content/65">
            {{ t('tables.noIndexes') }}
        </p>
        <ul v-else ref="indexList" class="w-full divide-y divide-(--rule) border-y border-(--rule)">
            <IndexRow
                v-for="index in draft.indexes"
                :key="index.key"
                :model-value="index"
                :columns="columns"
                :problems="placed.indexes.get(index.key) ?? []"
                @remove="removeIndex(index.key)"
            />
        </ul>
        <IconButton
            tone="plain"
            named
            :icon="Plus"
            :label="t('tables.addIndex')"
            @click="addIndex"
        />
    </DetailSection>
</template>
