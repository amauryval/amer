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
    <fieldset class="min-w-0 space-y-2">
        <legend class="eyebrow flex min-h-9 items-center sm:float-left">
            {{ t('channels.fields') }}
        </legend>
        <div class="flex flex-wrap gap-1 sm:justify-end">
            <IconButton
                tone="plain"
                named
                class="max-sm:px-2"
                :icon="CheckCheck"
                :label="t('channels.allFields')"
                @click="checkAll"
            />
            <IconButton
                tone="plain"
                named
                class="max-sm:px-2"
                :icon="Square"
                :label="t('channels.noFields')"
                @click="checked = []"
            />
        </div>
        <ul class="clear-both grid grid-cols-[repeat(auto-fill,minmax(9rem,1fr))] gap-x-4">
            <li v-for="name in choices" :key="name" class="min-w-0">
                <label
                    class="label ident flex min-h-9 cursor-pointer text-sm text-base-content pointer-coarse:min-h-11"
                >
                    <input
                        type="checkbox"
                        class="checkbox checkbox-sm"
                        :checked="checked.includes(name)"
                        :aria-label="name"
                        @change="toggle(name)"
                    />
                    <span class="truncate" :title="name">{{ name }}</span>
                </label>
                <FieldErrors :errors="texts(name)" />
            </li>
        </ul>
    </fieldset>
</template>
