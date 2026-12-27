<script setup lang="ts">
import { CheckCheck, Square } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import FieldErrors from '@/components/form/FieldErrors.vue'
import IconButton from '@/components/IconButton.vue'
import { problemTexts, t } from '@/i18n/text'

const props = defineProps<{ choices: string[]; problems: Map<string, Problem[]> }>()
const checked = defineModel<string[]>({ required: true })

const toggle = (name: string) =>
    (checked.value = checked.value.includes(name)
        ? checked.value.filter((other) => other !== name)
        : [...checked.value, name])

const checkAll = () => (checked.value = [...new Set([...checked.value, ...props.choices])])

const fresh = useFreshProblems(
    () => Object.fromEntries(props.problems),
    (name) => checked.value.includes(name)
)
const texts = (name: string) => fresh(name).flatMap(problemTexts)
</script>

<template>
    <fieldset class="space-y-1">
        <legend class="eyebrow">{{ t('channels.fields') }}</legend>
        <div class="flex gap-2">
            <IconButton
                :icon="CheckCheck"
                :label="t('channels.allFields')"
                variant="ghost"
                @click="checkAll"
            />
            <IconButton
                :icon="Square"
                :label="t('channels.noFields')"
                variant="ghost"
                @click="checked = []"
            />
        </div>
        <ul class="flex flex-wrap gap-x-4 gap-y-1">
            <li v-for="name in choices" :key="name">
                <label class="label cursor-pointer text-sm text-base-content">
                    <input
                        type="checkbox"
                        class="checkbox checkbox-sm"
                        :checked="checked.includes(name)"
                        :aria-label="name"
                        @change="toggle(name)"
                    />
                    {{ name }}
                </label>
                <FieldErrors :errors="texts(name)" />
            </li>
        </ul>
    </fieldset>
</template>
