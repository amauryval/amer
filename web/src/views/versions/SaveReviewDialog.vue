<script setup lang="ts">
import { Check, Undo2 } from '@lucide/vue'
import BaseModal from '@/components/BaseModal.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import type { Review } from './useVersionChange'

defineProps<{ review: Review | null; busy: boolean }>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()
</script>

<template>
    <BaseModal
        :is-open="review !== null"
        :title="t('versions.reviewTitle', { name: review?.name ?? '' })"
        @close="emit('cancel')"
    >
        <div v-if="review" class="flex flex-col gap-4 text-sm">
            <p v-if="review.off">{{ review.off }}</p>
            <section v-if="review.lost.length > 0">
                <h3 class="eyebrow text-error">{{ t('versions.lostIntro') }}</h3>
                <ul class="list-inside list-disc">
                    <li v-for="line in review.lost" :key="line" class="wrap-anywhere">
                        {{ line }}
                    </li>
                </ul>
            </section>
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
                tone="danger"
                named
                :icon="Check"
                :label="t('action.confirm')"
                :disabled="busy"
                @click="emit('confirm')"
            />
        </template>
    </BaseModal>
</template>
