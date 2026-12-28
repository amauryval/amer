<script setup lang="ts">
import { holdsFiles, type FieldDefinition, type TableDefinition } from '@/api/schema'
import { toText } from '@/components/fieldValues'
import { acceptText, t } from '@/i18n/text'
import PrimaryKey from './PrimaryKey.vue'

defineProps<{ table: TableDefinition }>()

const typeName = ({ type }: FieldDefinition) => t(`fieldType.${type || 'other'}`)

const properties = (field: FieldDefinition): [string, string][] => {
    const all: [string, string][] = [
        [t('fieldProp.default'), toText(field.type, field.default)],
        [t('fieldProp.pattern'), field.pattern ?? ''],
        [t('fieldProp.min'), toText('decimal', field.min)],
        [t('fieldProp.max'), toText('decimal', field.max)],
        [t('fieldProp.values'), (field.values ?? []).map((v) => toText(field.type, v)).join(', ')],
        [t('fieldProp.table'), field.table ?? ''],
        [t('fieldProp.onDelete'), field.on_delete ? t(`links.${field.on_delete}`) : ''],
        [t('fieldProp.accept'), holdsFiles(field.type) ? acceptText(field.accept) : '']
    ]
    return all.filter(([, value]) => value !== '')
}
</script>

<template>
    <section class="space-y-2">
        <h3 class="eyebrow">{{ t('tables.fields') }}</h3>
        <PrimaryKey />
        <p v-if="table.fields.length === 0" class="text-sm">{{ t('tables.noFields') }}</p>
        <ul v-else class="space-y-2">
            <li
                v-for="field in table.fields"
                :key="field.name"
                class="rounded-md border border-base-content/10 p-3 text-sm"
            >
                <div class="flex flex-wrap items-center gap-2">
                    <span class="font-semibold">{{ field.name }}</span>
                    <span>{{ typeName(field) }}</span>
                    <span v-if="field.required" class="badge badge-sm">{{
                        t('fieldProp.required')
                    }}</span>
                    <span v-if="field.unique" class="badge badge-sm">{{
                        t('fieldProp.unique')
                    }}</span>
                </div>
                <dl class="grid grid-cols-[auto_1fr] gap-x-3 break-all">
                    <template v-for="[label, value] in properties(field)" :key="label">
                        <dt class="text-base-content/65">{{ label }}</dt>
                        <dd>{{ value }}</dd>
                    </template>
                </dl>
            </li>
        </ul>
    </section>
    <section class="space-y-2">
        <h3 class="eyebrow">{{ t('tables.indexes') }}</h3>
        <p v-if="table.indexes.length === 0" class="text-sm">{{ t('tables.noIndexes') }}</p>
        <ul v-else class="space-y-1 text-sm">
            <li v-for="(index, position) in table.indexes" :key="position">
                {{ index.fields.join(', ') }}
                <span v-if="index.unique" class="badge badge-sm ml-2">{{
                    t('tables.uniqueIndex')
                }}</span>
            </li>
        </ul>
    </section>
</template>
