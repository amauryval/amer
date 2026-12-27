<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronDown, ChevronUp, Trash2 } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import type { FieldDraft } from './draft'
import LinkSettings from './LinkSettings.vue'
import LinkTarget from './LinkTarget.vue'
import type { FieldProblems } from './placement'
import { useFieldTexts } from './useFieldTexts'

const props = defineProps<{ problems: FieldProblems; tables: string[]; tableName: string }>()
const emit = defineEmits<{ remove: [] }>()
const field = defineModel<FieldDraft>({ required: true })

const texts = useFieldTexts(field, () => props.problems)

const isMany = computed(() => field.value.type === 'relations')

const expanded = ref(false)
watch(
    () => props.problems,
    (problems) => {
        if (['on_delete', 'required', 'unique'].some((place) => place in problems)) {
            expanded.value = true
        }
    },
    { immediate: true }
)
</script>

<template>
    <li class="rounded-md border border-base-content/10 p-3">
        <div class="flex flex-wrap items-start gap-2">
            <LinkTarget v-model="field" :texts="texts" :tables="tables" :table-name="tableName" />
            <div class="ml-auto flex items-center gap-1 sm:pt-7">
                <span v-if="isMany" class="badge badge-sm">{{ t('links.manyShort') }}</span>
                <IconButton
                    :icon="expanded ? ChevronUp : ChevronDown"
                    :label="t('links.details')"
                    variant="ghost"
                    :aria-expanded="expanded"
                    @click="expanded = !expanded"
                />
                <IconButton
                    :icon="Trash2"
                    :label="t('links.remove')"
                    variant="ghost"
                    @click="emit('remove')"
                />
            </div>
        </div>
        <div v-if="expanded" class="mt-2 grid gap-x-3 sm:grid-cols-2">
            <LinkSettings v-model="field" :texts="texts" />
        </div>
    </li>
</template>
