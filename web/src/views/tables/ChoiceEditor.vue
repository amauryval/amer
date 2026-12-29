<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useId, useTemplateRef } from 'vue'
import { ArrowDown, ArrowUp, Plus, X } from '@lucide/vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

// The values allowed, one by line, kept exactly as typed.
const props = defineProps<{
    label: string
    errors: string[]
    inputmode: 'text' | 'numeric'
    // At least one choice.
    needed: boolean
}>()
const model = defineModel<string[] | null>({ required: true })

const id = useId()
const list = useTemplateRef<HTMLElement>('list')
const focused = ref(-1)
const lines = computed(() => model.value ?? [])

const focus = async (position: number) => {
    await nextTick()
    list.value?.querySelectorAll('input')[position]?.focus()
}

const put = (position: number, removed: number, ...added: string[]) => {
    const next = [...lines.value]
    next.splice(position, removed, ...added)
    model.value = next
}

const add = (position: number) => {
    put(position, 0, '')
    void focus(position)
}

const move = (position: number, by: number) => {
    const next = [...lines.value]
    next.splice(position + by, 0, ...next.splice(position, 1))
    model.value = next
}

const onInput = ({ target }: Event, position: number) => {
    if (target instanceof HTMLInputElement) put(position, 1, target.value)
}

const onEnter = (event: KeyboardEvent, position: number) => {
    if (!event.isComposing) add(position + 1)
}

const onPaste = (event: ClipboardEvent, position: number) => {
    const text = event.clipboardData?.getData('text') ?? ''
    const pasted = text.split(/\r?\n/).filter((line) => line !== '')
    if (!text.includes('\n') || pasted.length === 0) return
    event.preventDefault()
    const replaced = lines.value[position] === '' ? 1 : 0
    put(position + 1 - replaced, replaced, ...pasted)
    void focus(position + pasted.length - replaced)
}

// A line being typed in is not yet empty; a save refused tells every one.
const lineProblem = (line: string, position: number) => {
    if (line === '') {
        const typing = focused.value === position && props.errors.length === 0
        return typing ? '' : t('choices.empty')
    }
    return lines.value.indexOf(line) < position ? t('choices.twice') : ''
}

const shown = computed(() => {
    if (props.errors.length > 0) return props.errors
    return props.needed && lines.value.length === 0 ? [t('problem.noChoice')] : []
})

onMounted(() => {
    if (lines.value.length === 1 && lines.value[0] === '') void focus(0)
})
</script>

<template>
    <fieldset class="fieldset min-w-0">
        <FormLegend :text="label" />
        <ul ref="list" class="flex flex-col gap-1">
            <li v-for="(line, position) in lines" :key="position">
                <div class="flex items-center gap-1">
                    <input
                        class="input input-sm min-w-0 flex-1"
                        :class="{ 'input-error': lineProblem(line, position) }"
                        :value="line"
                        :inputmode="inputmode"
                        autocomplete="off"
                        :aria-label="t('choices.line', { position: position + 1 })"
                        :aria-invalid="lineProblem(line, position) !== ''"
                        :aria-describedby="
                            lineProblem(line, position) ? `${id}-${position}` : undefined
                        "
                        @input="onInput($event, position)"
                        @focus="focused = position"
                        @blur="focused = -1"
                        @keydown.enter.prevent="onEnter($event, position)"
                        @paste="onPaste($event, position)"
                    />
                    <IconButton
                        tone="plain"
                        :icon="ArrowUp"
                        :label="t('choices.up', { position: position + 1 })"
                        :disabled="position === 0"
                        @click="move(position, -1)"
                    />
                    <IconButton
                        tone="plain"
                        :icon="ArrowDown"
                        :label="t('choices.down', { position: position + 1 })"
                        :disabled="position === lines.length - 1"
                        @click="move(position, 1)"
                    />
                    <IconButton
                        tone="remove"
                        :icon="X"
                        :label="t('choices.remove', { position: position + 1 })"
                        @click="put(position, 1)"
                    />
                </div>
                <p
                    v-if="lineProblem(line, position)"
                    :id="`${id}-${position}`"
                    class="text-xs text-error"
                >
                    {{ lineProblem(line, position) }}
                </p>
            </li>
        </ul>
        <FieldErrors :errors="shown" />
        <IconButton
            tone="plain"
            named
            class="justify-self-start"
            :icon="Plus"
            :label="t('choices.add')"
            @click="add(lines.length)"
        />
    </fieldset>
</template>
