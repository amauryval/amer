<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown, ChevronUp, TextCursorInput, Trash2 } from '@lucide/vue'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import type { FieldDraft, TableDraft } from './draft'
import KeyForm from './KeyForm.vue'
import { canBePlain, isSavedKey, targetName } from './keyDraft'
import { LEDGER_CELL } from './ledger'
import type { FieldProblems } from './placement'
import { useFieldTexts } from './useFieldTexts'

const props = defineProps<{ draft: TableDraft; problems: FieldProblems; tables: string[] }>()
const emit = defineEmits<{ remove: []; plain: []; hold: [holder: number | null] }>()
const field = defineModel<FieldDraft>({ required: true })

const texts = useFieldTexts(field, () => props.problems)

const to = computed(() => targetName(props.draft, field.value))
const isMany = computed(() => field.value.type === 'relations')
const plain = computed(() => canBePlain(props.draft, field.value))
const stuck = computed(() => !plain.value && isSavedKey(props.draft, field.value))

// A key just made, of a new field or of one of the table, is open.
const expanded = ref(!field.value.original || field.value.plainBefore !== null)
watch(
    () => props.problems,
    (problems) => {
        if (Object.keys(problems).length > 0) expanded.value = true
    },
    { immediate: true }
)
</script>

<template>
    <li class="scroll-mt-28" :data-key="field.key">
        <div class="flex items-start gap-2 py-1.5">
            <span class="w-4 shrink-0" :class="LEDGER_CELL">
                <FieldTypeIcon :type="field.type" />
            </span>
            <p class="min-w-0 flex-1 flex-wrap gap-x-2" :class="LEDGER_CELL">
                <span v-if="field.name" class="ident font-semibold break-all">{{
                    field.name
                }}</span>
                <span v-else class="text-base-content/65 italic">{{ t('links.unnamed') }}</span>
                <span class="ident break-all">{{
                    to ? t('links.to', { to }) : t('links.toChoose')
                }}</span>
                <span v-if="isMany" class="badge badge-sm whitespace-nowrap">{{
                    t('links.manyShort')
                }}</span>
                <span v-if="field.required && !isMany" class="badge badge-sm">{{
                    t('fieldProp.required')
                }}</span>
                <span v-if="field.unique && !isMany" class="badge badge-sm">{{
                    t('fieldProp.unique')
                }}</span>
            </p>
            <IconButton
                tone="plain"
                :icon="expanded ? ChevronUp : ChevronDown"
                :label="t('links.details')"
                :aria-expanded="expanded"
                @click="expanded = !expanded"
            />
            <IconButton
                tone="remove"
                :icon="Trash2"
                :label="t('links.remove')"
                @click="emit('remove')"
            />
        </div>
        <div v-if="expanded" class="mb-3 flex flex-col items-start gap-2">
            <KeyForm
                v-model="field"
                class="w-full"
                :draft="draft"
                :texts="texts"
                :tables="tables"
                @hold="emit('hold', $event)"
            />
            <IconButton
                v-if="plain"
                tone="plain"
                named
                :icon="TextCursorInput"
                :label="t('links.makePlain')"
                @click="emit('plain')"
            />
            <p v-else-if="stuck" class="text-xs text-base-content/65">
                {{ t('links.manyNotPlain') }}
            </p>
        </div>
    </li>
</template>
