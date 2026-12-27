<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown, ChevronUp, Trash2 } from '@lucide/vue'
import { FIELD_TYPES } from '@/api/schema'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { problemTexts, t } from '@/i18n/text'
import type { FieldDraft } from './draft'
import FieldDetails from './FieldDetails.vue'
import type { FieldProblems, Place } from './placement'
import { takes } from './properties'

const props = defineProps<{ problems: FieldProblems; tables: string[] }>()
const emit = defineEmits<{ remove: [] }>()
const field = defineModel<FieldDraft>({ required: true })

const types = computed(() =>
    FIELD_TYPES.map((type) => ({ value: type, label: t(`fieldType.${type}`) }))
)

const texts = (place: Place) => (props.problems[place] ?? []).flatMap(problemTexts)

const expanded = ref(false)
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
    <li class="rounded-md border border-base-content/10 p-3">
        <div v-if="field.type === ''" class="text-sm">
            <span class="font-semibold">{{ field.name }}</span>
            <span class="badge badge-sm ml-2">{{ t('fieldType.other') }}</span>
            <FieldErrors :errors="texts('row')" />
        </div>
        <template v-else>
            <div class="flex flex-wrap items-start gap-2">
                <FormInput
                    v-model="field.name"
                    class="flex-1 basis-40"
                    :label="t('fieldProp.name')"
                    :errors="texts('row')"
                />
                <FormSelect
                    v-model="field.type"
                    class="flex-1 basis-40"
                    :label="t('fieldProp.type')"
                    :options="types"
                />
                <div class="flex w-full items-center justify-between gap-2 sm:w-auto sm:pt-7">
                    <FormCheckbox
                        v-if="takes(field.type, 'required')"
                        v-model="field.required"
                        :label="t('fieldProp.required')"
                        :errors="texts('required')"
                    />
                    <div class="ml-auto flex gap-1">
                        <IconButton
                            :icon="expanded ? ChevronUp : ChevronDown"
                            :label="t('tables.details')"
                            variant="ghost"
                            :aria-expanded="expanded"
                            @click="expanded = !expanded"
                        />
                        <IconButton
                            :icon="Trash2"
                            :label="t('tables.removeField')"
                            variant="ghost"
                            @click="emit('remove')"
                        />
                    </div>
                </div>
            </div>
            <FieldDetails
                v-if="expanded"
                :model-value="field"
                :problems="problems"
                :tables="tables"
            />
        </template>
    </li>
</template>
