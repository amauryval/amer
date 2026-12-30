<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown, ChevronUp, Trash2 } from '@lucide/vue'
import { FIELD_TYPES, holdsFiles, type FieldType } from '@/api/schema'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { kindName } from '@/components/fieldKinds'
import { t } from '@/i18n/text'
import { choicesOf, isChoiceDraft, type FieldDraft } from './draft'
import FieldDetails from './FieldDetails.vue'
import { LEDGER_CELL, LEDGER_LINE } from './ledger'
import type { FieldProblems } from './placement'
import { reachableTypes, takes } from './properties'
import { useFieldTexts } from './useFieldTexts'

// `saved` is the type in place, absent for a field not created yet.
const props = defineProps<{ problems: FieldProblems; saved?: FieldType; added?: boolean }>()
const emit = defineEmits<{ remove: []; key: [] }>()
const field = defineModel<FieldDraft>({ required: true })

const CHOICES = 'choices'
const KEY = 'relation'

const types = computed(() => {
    const plain = reachableTypes(props.saved).flatMap((type) => {
        const option = { value: type as string, label: kindName(type) }
        return type === 'text'
            ? [option, { value: CHOICES, label: kindName(type, true) }]
            : [option]
    })
    const { saved } = props
    if (saved !== undefined && (holdsFiles(saved) || saved === 'geometry')) return plain
    // A saved field of another type is told why a geometry is not for it.
    const refused =
        saved !== undefined && saved !== 'json'
            ? [{ value: 'geometry', label: t('tables.geometryFromJson'), disabled: true }]
            : []
    return [...plain, ...refused, { value: KEY, label: t('links.kind') }]
})

const retyped = computed(() => props.saved !== undefined && field.value.type !== props.saved)

const texts = useFieldTexts(field, () => props.problems)

const expanded = ref(false)

const isChoices = computed(() => isChoiceDraft(field.value))

// A whole number keeps its values allowed when its type comes back.
const kept = (type: FieldType) => {
    const { original } = field.value
    return type === 'integer' && original?.type === type ? choicesOf(type, original.values) : null
}

// The records already there need a value of a new required field: a file has no default to give.
const required = computed(() => field.value.required && takes(field.value.type, 'required'))
// A file and a geometry have none either, so a new one is not required at first.
const later = computed(() => {
    if (!props.added) return null
    if (holdsFiles(field.value.type)) return 'tables.fileNotRequired'
    return field.value.type === 'geometry' ? 'tables.geometryNotRequired' : null
})
const needsDefault = computed(
    () =>
        props.added &&
        required.value &&
        takes(field.value.type, 'default') &&
        field.value.defaultText === '' &&
        !(field.value.type === 'text' && field.value.defaultEmpty)
)
watch(needsDefault, (needed) => {
    if (needed) expanded.value = true
})

const setKind = (kind: string) => {
    if (kind === KEY) return emit('key')
    if (kind === CHOICES) {
        const read = field.value.original?.values
        field.value.choices ??= choicesOf('text', read) ?? ['']
        field.value.type = 'text'
        field.value.defaultEmpty = false
        expanded.value = true
        return
    }
    const type = FIELD_TYPES.find((one) => one === kind)
    if (!type) return
    field.value.type = type
    field.value.choices = kept(type)
    // Its shape and its projection are asked for.
    if (type === 'geometry') expanded.value = true
}
watch(
    () => props.problems,
    (problems) => {
        const inDetails = Object.keys(problems).some(
            (place) => place !== 'row' && place !== 'required'
        )
        if (inDetails) expanded.value = true
    },
    { immediate: true }
)
</script>

<template>
    <li :data-key="field.key">
        <div v-if="field.type === ''" :class="LEDGER_LINE">
            <span :class="LEDGER_CELL"><FieldTypeIcon :type="field.type" /></span>
            <span class="ident font-semibold" :class="LEDGER_CELL">{{ field.name }}</span>
            <span :class="LEDGER_CELL">
                <span class="badge badge-sm">{{ t('fieldType.other') }}</span>
            </span>
            <FieldErrors class="col-start-2 col-end-[-1]" :errors="texts('row')" />
        </div>
        <template v-else>
            <div :class="LEDGER_LINE">
                <span class="col-start-1 row-start-1" :class="LEDGER_CELL">
                    <FieldTypeIcon
                        :type="field.type"
                        :choices="isChoices"
                        :shape="field.type === 'geometry' ? field.shape : undefined"
                    />
                </span>
                <FormInput
                    v-model="field.name"
                    class="ident col-start-2 row-start-1 py-0"
                    hide-label
                    :label="t('fieldProp.name')"
                    :errors="texts('row')"
                />
                <FormSelect
                    :model-value="isChoices ? CHOICES : field.type"
                    class="col-start-2 row-start-2 py-0 @xl:col-start-3 @xl:row-start-1 [&_select]:truncate"
                    hide-label
                    :label="t('fieldProp.type')"
                    :options="types"
                    @update:model-value="setKind"
                />
                <div
                    class="col-start-3 row-start-2 @xl:col-start-4 @xl:row-start-1 @xl:justify-center"
                    :class="LEDGER_CELL"
                >
                    <FormCheckbox
                        v-if="takes(field.type, 'required')"
                        v-model="field.required"
                        :disabled="later !== null && !field.required"
                        label-class="@xl:sr-only"
                        :label="t('fieldProp.required')"
                        :errors="texts('required')"
                    />
                </div>
                <div class="col-start-3 row-start-1 flex justify-end gap-1 @xl:col-start-5">
                    <IconButton
                        tone="plain"
                        :icon="expanded ? ChevronUp : ChevronDown"
                        :label="t('tables.details')"
                        :aria-expanded="expanded"
                        @click="expanded = !expanded"
                    />
                    <IconButton
                        tone="remove"
                        :icon="Trash2"
                        :label="t('tables.removeField')"
                        @click="emit('remove')"
                    />
                </div>
            </div>
            <p v-if="needsDefault" class="mb-2 ml-6 text-xs text-error" role="status">
                {{ t('tables.needsDefault') }}
            </p>
            <p v-if="later" class="mb-2 ml-6 text-xs text-base-content/65">
                {{ t(later) }}
            </p>
            <p v-if="saved === 'geometry'" class="mb-2 ml-6 text-xs text-base-content/65">
                {{ t('tables.geometryConversions') }}
            </p>
            <p v-if="retyped" class="mb-2 ml-6 text-xs text-base-content/65" role="status">
                {{
                    saved === KEY && field.type === 'text'
                        ? t('tables.typeFromKey')
                        : t('tables.typeChange')
                }}
            </p>
            <div v-if="expanded" class="mb-2 ml-2 border-l border-(--rule) pl-4">
                <FieldDetails :model-value="field" :texts="texts" />
            </div>
        </template>
    </li>
</template>
