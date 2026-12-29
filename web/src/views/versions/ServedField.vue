<script setup lang="ts">
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import { t } from '@/i18n/text'
import type { ServedFieldDraft } from './versionDraft'

defineProps<{ errors: string[] }>()
const field = defineModel<ServedFieldDraft>({ required: true })
</script>

<template>
    <li class="flex min-h-11 flex-wrap items-center gap-x-3 gap-y-1 py-1">
        <FormSwitch
            class="min-w-11"
            :model-value="field.served"
            label=""
            :name="t('versions.serveField', { name: field.field })"
            @update:model-value="field = { ...field, served: $event }"
        />
        <FieldTypeIcon :type="field.type" />
        <template v-if="field.served">
            <FormInput
                class="ident min-w-0 flex-1 basis-40 p-0"
                :model-value="field.name"
                :label="t('versions.fieldName', { name: field.field })"
                hide-label
                :errors="errors"
                @update:model-value="field = { ...field, name: $event }"
            />
            <span v-if="field.name !== field.field" class="text-xs text-base-content/65">{{
                t('versions.realField', { name: field.field })
            }}</span>
        </template>
        <template v-else>
            <span class="ident min-w-0 truncate text-sm text-base-content/65">{{
                field.field
            }}</span>
            <span class="badge badge-sm badge-ghost">{{ t('versions.unservedField') }}</span>
        </template>
    </li>
</template>
