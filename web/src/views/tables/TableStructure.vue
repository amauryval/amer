<script setup lang="ts">
import DetailSection from '@/components/DetailSection.vue'
import { Check, ListOrdered } from '@lucide/vue'
import { holdsFiles, type FieldDefinition, type TableDefinition } from '@/api/schema'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import { isChoiceList, kindName } from '@/components/fieldKinds'
import { toText } from '@/components/fieldValues'
import { acceptText, t } from '@/i18n/text'
import LedgerHead from './LedgerHead.vue'
import { LEDGER_CELL, LEDGER_LINE } from './ledger'
import PrimaryKey from './PrimaryKey.vue'
import { projectionText } from './projections'

defineProps<{ table: TableDefinition }>()

const typeName = (field: FieldDefinition) => kindName(field.type, isChoiceList(field))

const properties = (field: FieldDefinition): [string, string][] => {
    const all: [string, string][] = [
        [
            t('fieldProp.default'),
            field.default === '' ? t('fieldProp.emptyText') : toText(field.type, field.default)
        ],
        [t('fieldProp.pattern'), field.pattern ?? ''],
        [t('fieldProp.min'), toText('decimal', field.min)],
        [t('fieldProp.max'), toText('decimal', field.max)],
        [t('fieldProp.values'), (field.values ?? []).map((v) => toText(field.type, v)).join(', ')],
        [t('fieldProp.table'), field.table ?? ''],
        [t('fieldProp.onDelete'), field.on_delete ? t(`links.${field.on_delete}`) : ''],
        [t('fieldProp.accept'), holdsFiles(field.type) ? acceptText(field.accept) : ''],
        [t('fieldProp.shape'), field.shape ? t(`geometry.shape.${field.shape}`) : ''],
        [t('fieldProp.srid'), field.srid ? projectionText(field.srid) : '']
    ]
    return all.filter(([, value]) => value !== '')
}
</script>

<template>
    <DetailSection class="@container" :title="t('tables.fields')">
        <div>
            <LedgerHead
                :titles="[t('tables.columnName'), t('fieldProp.type'), t('fieldProp.required')]"
            />
            <ul class="divide-y divide-(--rule) border-b border-(--rule)">
                <PrimaryKey />
                <li v-for="field in table.fields" :key="field.name">
                    <div :class="LEDGER_LINE">
                        <span :class="LEDGER_CELL"
                            ><FieldTypeIcon
                                :type="field.type"
                                :choices="isChoiceList(field)"
                                :shape="field.shape"
                        /></span>
                        <span class="ident font-semibold break-all" :class="LEDGER_CELL">{{
                            field.name
                        }}</span>
                        <span class="col-start-3" :class="LEDGER_CELL">{{ typeName(field) }}</span>
                        <span
                            v-if="field.required"
                            class="col-start-3 @xl:col-start-4 @xl:justify-center"
                            :class="LEDGER_CELL"
                        >
                            <Check class="h-4 w-4 max-@xl:hidden" aria-hidden="true" />
                            <span class="text-xs @xl:sr-only">{{ t('fieldProp.required') }}</span>
                        </span>
                        <span
                            v-if="field.unique"
                            class="col-start-2 @xl:col-start-5"
                            :class="LEDGER_CELL"
                        >
                            <span class="badge badge-sm">{{ t('fieldProp.unique') }}</span>
                        </span>
                    </div>
                    <dl
                        v-if="properties(field).length > 0"
                        class="mb-2 ml-6 grid grid-cols-[auto_1fr] gap-x-3 text-xs break-all"
                    >
                        <template v-for="[label, value] in properties(field)" :key="label">
                            <dt class="text-base-content/65">{{ label }}</dt>
                            <dd>{{ value }}</dd>
                        </template>
                    </dl>
                </li>
            </ul>
        </div>
        <p v-if="table.fields.length === 0" class="text-sm text-base-content/65">
            {{ t('tables.noFields') }}
        </p>
    </DetailSection>
    <DetailSection :title="t('tables.indexes')">
        <p v-if="table.indexes.length === 0" class="text-sm text-base-content/65">
            {{ t('tables.noIndexes') }}
        </p>
        <ul v-else class="divide-y divide-(--rule) border-y border-(--rule)">
            <li
                v-for="(index, position) in table.indexes"
                :key="position"
                class="flex min-h-10 flex-wrap items-center gap-2"
            >
                <ListOrdered class="h-3.5 w-3.5 text-base-content/60" aria-hidden="true" />
                <span class="ident break-all">{{ index.fields.join(', ') }}</span>
                <span v-if="index.unique" class="badge badge-sm">{{
                    t('tables.uniqueIndex')
                }}</span>
            </li>
        </ul>
    </DetailSection>
</template>
