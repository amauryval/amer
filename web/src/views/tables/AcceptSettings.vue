<script setup lang="ts">
import { computed } from 'vue'
import { FILE_KINDS, holdsKind, uncoveredTypes, type FileKind } from '@/components/fileKinds'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'

defineProps<{ errors: string[] }>()
const accept = defineModel<string[] | null>({ required: true })

const choices = [
    { value: 'files', label: t('accept.files') },
    { value: 'all', label: t('accept.all') },
    { value: 'some', label: t('accept.some') }
]

const choice = computed(() => {
    if (accept.value === null) return 'files'
    return accept.value.join() === '*' ? 'all' : 'some'
})

const choose = (chosen: string) => {
    if (chosen === 'files') accept.value = null
    else accept.value = chosen === 'all' ? ['*'] : []
}

const groups = [
    { title: t('accept.filesGroup'), kinds: FILE_KINDS.filter((kind) => !kind.link) },
    { title: t('accept.linksGroup'), kinds: FILE_KINDS.filter((kind) => kind.link) }
]

const others = computed(() => uncoveredTypes(accept.value ?? []).join(', '))

const toggle = (kind: FileKind, checked: boolean) => {
    const types: readonly string[] = kind.types
    const kept = (accept.value ?? []).filter((type) => !types.includes(type))
    accept.value = checked ? [...kept, ...types] : kept
}
</script>

<template>
    <div class="flex min-w-0 flex-col gap-2">
        <FormSelect
            :model-value="choice"
            :label="t('fieldProp.accept')"
            :options="choices"
            @update:model-value="choose"
        />
        <template v-if="choice === 'some'">
            <fieldset v-for="group in groups" :key="group.title">
                <legend class="eyebrow">{{ group.title }}</legend>
                <div class="flex flex-wrap gap-x-4 gap-y-1">
                    <FormCheckbox
                        v-for="kind in group.kinds"
                        :key="kind.key"
                        :model-value="holdsKind(accept ?? [], kind)"
                        :label="t(`fileKind.${kind.key}`)"
                        @update:model-value="toggle(kind, $event)"
                    />
                </div>
            </fieldset>
            <p v-if="others" class="text-sm break-all">
                {{ t('accept.others', { types: others }) }}
            </p>
        </template>
        <FieldErrors :errors="errors" />
    </div>
</template>
