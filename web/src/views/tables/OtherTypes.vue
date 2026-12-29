<script setup lang="ts">
import { computed, ref } from 'vue'
import { Plus, X } from '@lucide/vue'
import { uncoveredTypes } from '@/components/fileKinds'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

// The types no kind names, one by line, as accept writes them (internal/schema/accept.go).
const MEDIA_TYPE = /^[a-z0-9][a-z0-9.+-]*\/(\*|[a-z0-9][a-z0-9.+-]*)$/

const accept = defineModel<string[] | null>({ required: true })

const others = computed(() => uncoveredTypes(accept.value ?? []))

const adding = ref(false)
const typed = ref('')
const refused = ref('')

const add = () => {
    const type = typed.value
    if (!MEDIA_TYPE.test(type)) refused.value = t('accept.badType')
    else if (accept.value?.includes(type)) refused.value = t('accept.twice')
    else {
        accept.value = [...(accept.value ?? []), type]
        typed.value = ''
        refused.value = ''
        adding.value = false
    }
}

const onInput = (value: string) => {
    typed.value = value
    refused.value = ''
}

const remove = (type: string) => (accept.value = (accept.value ?? []).filter((one) => one !== type))
</script>

<template>
    <div class="flex min-w-0 flex-col items-start gap-1">
        <ul v-if="others.length > 0" class="w-full divide-y divide-(--rule)">
            <li v-for="type in others" :key="type" class="flex items-center gap-2">
                <span class="ident min-w-0 flex-1 break-all">{{ type }}</span>
                <IconButton
                    tone="remove"
                    :icon="X"
                    :label="t('accept.removeType', { type })"
                    @click="remove(type)"
                />
            </li>
        </ul>
        <form v-if="adding" class="flex w-full flex-wrap items-start gap-x-2" @submit.prevent="add">
            <FormInput
                class="max-w-sm basis-56 [&_input]:ident"
                :model-value="typed"
                :label="t('accept.type')"
                :hint="t('accept.typeHint')"
                :errors="refused ? [refused] : []"
                @update:model-value="onInput"
            />
            <IconButton
                tone="plain"
                named
                class="sm:mt-7"
                :icon="Plus"
                :label="t('accept.addType')"
                @click="add"
            />
        </form>
        <IconButton
            v-else
            tone="plain"
            named
            :icon="Plus"
            :label="t('accept.otherType')"
            @click="adding = true"
        />
    </div>
</template>
