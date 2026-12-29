<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { ChevronDown, ChevronRight, X } from '@lucide/vue'
import AlertMessage from '@/components/AlertMessage.vue'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import AllowedOperations from './AllowedOperations.vue'
import ServedField from './ServedField.vue'
import type { ServedFieldDraft, ServedTableDraft } from './contentDraft'

// `errorsOf` takes the real name of a field, or nothing for the table.
const props = defineProps<{
    errorsOf: (field?: string) => string[]
    added: boolean
}>()
const emit = defineEmits<{ remove: [] }>()
const table = defineModel<ServedTableDraft>({ required: true })

const opened = ref(props.added)
const bodyId = useId()

const unserved = computed(() => table.value.fields.filter((one) => !one.served))
const missing = computed(() => unserved.value.filter((one) => one.needed).map((one) => one.field))
const refused = computed(
    () =>
        props.errorsOf().length > 0 ||
        table.value.fields.some((one) => props.errorsOf(one.field).length > 0)
)
watch(refused, (now) => now && (opened.value = true))

const change = (next: ServedFieldDraft) => {
    const fields = table.value.fields.map((one) => (one.field === next.field ? next : one))
    table.value = { ...table.value, fields }
}
</script>

<template>
    <section class="rounded-field border border-(--rule)">
        <div class="flex items-center gap-1 pr-1">
            <button
                type="button"
                class="flex min-h-11 min-w-0 flex-1 cursor-pointer flex-wrap items-center gap-x-3 gap-y-1 px-2 py-1 text-left"
                :aria-expanded="opened"
                :aria-controls="bodyId"
                @click="opened = !opened"
            >
                <component
                    :is="opened ? ChevronDown : ChevronRight"
                    class="h-4 w-4 shrink-0"
                    aria-hidden="true"
                />
                <span class="ident min-w-0 truncate text-sm font-semibold">{{ table.name }}</span>
                <span v-if="table.name !== table.table" class="text-xs text-base-content/65">{{
                    t('apis.realTable', { name: table.table })
                }}</span>
                <span v-if="unserved.length > 0" class="badge badge-sm badge-ghost">{{
                    countText('apis.unservedCount', unserved.length)
                }}</span>
            </button>
            <IconButton
                tone="plain"
                :icon="X"
                :label="t('apis.removeTable', { name: table.name })"
                @click="emit('remove')"
            />
        </div>
        <AllowedOperations
            class="px-2"
            :name="table.name"
            :model-value="table.allows"
            @update:model-value="table = { ...table, allows: $event }"
        />
        <p v-if="table.closed" class="px-2 pb-2 text-xs text-base-content/65">
            {{ t('apis.closedTable') }}
        </p>
        <AlertMessage
            v-if="missing.length > 0 && table.allows.includes('create')"
            class="mx-2 mb-2"
            type="warning"
            :message="t('apis.cannotCreate', { names: missing.join(', ') })"
        />
        <div v-if="opened" :id="bodyId" class="flex flex-col gap-2 border-t border-(--rule) p-2">
            <FormInput
                class="ident max-w-sm"
                :model-value="table.name"
                :label="t('apis.tableName', { name: table.table })"
                :errors="errorsOf()"
                @update:model-value="table = { ...table, name: $event }"
            />
            <ul class="divide-y divide-(--rule)">
                <ServedField
                    v-for="field in table.fields"
                    :key="field.field"
                    :model-value="field"
                    :errors="errorsOf(field.field)"
                    @update:model-value="change"
                />
            </ul>
        </div>
    </section>
</template>
