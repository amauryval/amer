<script setup lang="ts">
import { computed, ref } from 'vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import { t } from '@/i18n/text'
import AcceptSettings from './AcceptSettings.vue'
import ChoiceEditor from './ChoiceEditor.vue'
import DefaultValue from './DefaultValue.vue'
import { isChoiceDraft, type FieldDraft } from './draft'
import FieldBounds from './FieldBounds.vue'
import GeometrySettings from './GeometrySettings.vue'
import type { Place } from './placement'
import { takes } from './properties'

const props = defineProps<{ texts: (place: Place) => string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const allowed = computed(() =>
    takes(field.value.type, 'values')
        ? (field.value.choices ?? []).filter((line) => line !== '')
        : []
)

const isChoices = computed(() => isChoiceDraft(field.value))
const listed = computed(() => isChoices.value || field.value.type === 'integer')

// The constraints of a text are folded on a list of choices, open when it has some.
const bounded = ref(!!(field.value.pattern || field.value.minText || field.value.maxText))
const refused = computed(() =>
    (['pattern', 'min', 'max'] as const).some((place) => props.texts(place).length > 0)
)
</script>

<template>
    <div class="mt-2 grid gap-x-3 @md:grid-cols-2">
        <ChoiceEditor
            v-if="listed"
            v-model="field.choices"
            class="@md:col-span-2"
            :label="t(isChoices ? 'choices.title' : 'fieldProp.values')"
            :inputmode="isChoices ? 'text' : 'numeric'"
            :needed="isChoices"
            :errors="texts('values')"
        />
        <FormCheckbox
            v-if="takes(field.type, 'unique')"
            v-model="field.unique"
            class="@md:col-span-2"
            :label="t('fieldProp.unique')"
            :errors="texts('unique')"
        />
        <AcceptSettings
            v-if="takes(field.type, 'accept')"
            v-model="field.accept"
            class="@md:col-span-2"
            :errors="texts('accept')"
        />
        <GeometrySettings
            v-if="takes(field.type, 'shape')"
            v-model="field"
            class="@md:col-span-2"
            :texts="texts"
        />
        <DefaultValue
            v-if="takes(field.type, 'default')"
            v-model="field"
            :allowed="allowed"
            :errors="texts('default')"
        />
        <details v-if="isChoices" class="@md:col-span-2" :open="bounded || refused">
            <summary class="cursor-pointer py-2 text-sm font-medium pointer-coarse:py-3">
                {{ t('fieldProp.textBounds') }}
            </summary>
            <div class="grid gap-x-3 @md:grid-cols-2">
                <FieldBounds v-model="field" :texts="texts" />
            </div>
        </details>
        <FieldBounds v-else v-model="field" :texts="texts" />
    </div>
</template>
