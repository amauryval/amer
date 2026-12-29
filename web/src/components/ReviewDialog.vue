<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import { tableAddress } from '@/api/records'
import { t } from '@/i18n/text'
import type { Revocation } from './hiddenFields'
import BaseModal from './BaseModal.vue'
import FormInput from './form/FormInput.vue'
import IconButton from './IconButton.vue'

const props = withDefaults(
    defineProps<{
        isOpen: boolean
        drop: boolean
        lost: Record<string, number>
        hidden: string[]
        revoked?: Revocation[]
        withdrawn?: string[]
        name: string
        moved?: { from: string; to: string }
        busy: boolean
    }>(),
    { revoked: () => [], withdrawn: () => [], moved: undefined }
)
const emit = defineEmits<{ confirm: []; cancel: [] }>()

const typed = ref('')
watch(
    () => props.isOpen,
    () => (typed.value = '')
)

const addresses = computed(() => {
    if (!props.moved) return ''
    const { from, to } = props.moved
    return t('review.movedAddress', { from: tableAddress(from), to: tableAddress(to) })
})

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
            <p v-else-if="drop">{{ t('review.dropEmpty', { name }) }}</p>
            <section v-if="addresses">
                <h3 class="eyebrow text-error">{{ t('review.moved') }}</h3>
                <p class="break-all">{{ addresses }}</p>
                <p>{{ t('review.movedWarning') }}</p>
            </section>
            <section v-if="hidden.length > 0">
                <h3 class="eyebrow">{{ t('review.hidden') }}</h3>
                <ul class="list-inside list-disc">
                    <li v-for="field in hidden" :key="field">{{ field }}</li>
                </ul>
            </section>
            <section v-if="revoked.length > 0">
                <h3 class="eyebrow">{{ t('review.revoked') }}</h3>
                <ul class="list-inside list-disc">
                    <li v-for="{ role, removed } in revoked" :key="role" class="break-words">
                        {{
                            t(removed ? 'review.roleRemoved' : 'review.roleReadOnly', {
                                name: role
                            })
                        }}
                    </li>
                </ul>
            </section>
            <section v-if="withdrawn.length > 0">
                <h3 class="eyebrow">{{ t('review.withdrawn') }}</h3>
                <ul class="list-inside list-disc">
                    <li v-for="line in withdrawn" :key="line" class="break-words">{{ line }}</li>
                </ul>
            </section>
            <FormInput
                v-if="losses.length > 0"
                v-model="typed"
                :label="t('review.typeName', { name })"
            />
        </div>
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="emit('cancel')"
            />
            <IconButton
                :tone="drop || moved || losses.length > 0 ? 'danger' : 'main'"
                named
                :icon="Check"
                :label="t('action.confirm')"
                :disabled="blocked"
                @click="emit('confirm')"
            />
        </template>
    </BaseModal>
</template>
