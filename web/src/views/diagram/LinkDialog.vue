<script setup lang="ts">
import { computed } from 'vue'
import { Check, Undo2 } from '@lucide/vue'
import BaseModal from '@/components/BaseModal.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import IconButton from '@/components/IconButton.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { t } from '@/i18n/text'
import LinkFields from './LinkFields.vue'
import type { useNewLink } from './useNewLink'

const props = defineProps<{ link: ReturnType<typeof useNewLink>; tables: string[] }>()

// The refs of the composable, read at the top level for the template.
const { source, draft, field, problems, elsewhere, failure, cancel, readAgain } = props.link
const { review, busy, save, confirm, cancel: cancelReview } = props.link.change

const title = computed(() => t('diagram.newKey', { table: source.value ?? '' }))
</script>

<template>
    <BaseModal :is-open="field !== null" :title="title" @close="cancel">
        <div class="flex flex-col gap-3">
            <ChangeAlert :failure="failure" :problems="elsewhere" @read-again="readAgain" />
            <fieldset v-if="draft && field" class="contents" :disabled="busy">
                <LinkFields
                    :model-value="field"
                    :draft="draft"
                    :problems="problems"
                    :tables="tables.filter((name) => name !== source)"
                    @hold="link.hold"
                />
            </fieldset>
        </div>
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="cancel"
            />
            <IconButton
                tone="main"
                named
                :icon="Check"
                :label="t('action.save')"
                :disabled="busy"
                @click="save"
            />
        </template>
    </BaseModal>
    <ReviewDialog
        :is-open="review !== null"
        :drop="review?.drop ?? false"
        :lost="review?.lost ?? {}"
        :hidden="review?.hidden ?? []"
        :revoked="review?.revoked ?? []"
        :name="review?.name ?? ''"
        :moved="review?.moved"
        :busy="busy"
        @confirm="confirm"
        @cancel="cancelReview"
    />
</template>
