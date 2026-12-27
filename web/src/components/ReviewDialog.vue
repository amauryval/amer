<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import { t } from '@/i18n/text'
import BaseModal from './BaseModal.vue'
import FormInput from './form/FormInput.vue'
import IconButton from './IconButton.vue'

const props = defineProps<{
    isOpen: boolean
    drop: boolean
    sql: string
    lost: Record<string, number>
    hidden: string[]
    name: string
    busy: boolean
}>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()

const typed = ref('')
watch(
    () => props.isOpen,
    () => (typed.value = '')
)

const losses = computed(() => Object.entries(props.lost).filter(([, count]) => count > 0))
const blocked = computed(
    () => props.busy || (losses.value.length > 0 && typed.value !== props.name)
)
</script>

<template>
    <BaseModal
        :is-open="isOpen"
        :title="t(drop ? 'review.dropTitle' : 'review.saveTitle')"
        @close="emit('cancel')"
    >
        <div class="flex flex-col gap-4 text-sm">
            <section v-if="losses.length > 0">
                <h3 class="eyebrow text-error">{{ t('review.lost') }}</h3>
                <ul class="list-inside list-disc">
                    <li v-for="[key, count] in losses" :key="key">
                        {{
                            t(
                                drop ? 'review.droppedLine' : 'review.lostLine',
                                { name: key, count },
                                count
                            )
                        }}
                    </li>
                </ul>
            </section>
            <section v-if="hidden.length > 0">
                <h3 class="eyebrow">{{ t('review.hidden') }}</h3>
                <ul class="list-inside list-disc">
                    <li v-for="field in hidden" :key="field">{{ field }}</li>
                </ul>
            </section>
            <section>
                <h3 class="eyebrow">{{ t('review.sql') }}</h3>
                <pre
                    class="max-h-64 overflow-auto rounded-lg bg-base-200 p-3 text-xs"
                    tabindex="0"
                    >{{ sql }}</pre
                >
            </section>
            <FormInput
                v-if="losses.length > 0"
                v-model="typed"
                :label="t('review.typeName', { name })"
            />
        </div>
        <template #footer>
            <IconButton
                :icon="Undo2"
                :label="t('action.cancel')"
                variant="ghost"
                @click="emit('cancel')"
            />
            <IconButton
                :icon="Check"
                :label="t('action.confirm')"
                :disabled="blocked"
                @click="emit('confirm')"
            />
        </template>
    </BaseModal>
</template>
