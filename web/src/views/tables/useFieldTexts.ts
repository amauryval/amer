import type { Ref } from 'vue'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import { problemTexts } from '@/i18n/text'
import { typedProperty, type FieldDraft } from './draft'
import type { FieldProblems, Place } from './placement'
import { isProperty } from './properties'

// What is told at each place of a field, until it is typed again.
export function useFieldTexts(field: Ref<FieldDraft>, problems: () => FieldProblems) {
    const typed = (place: string) => {
        const { name, type } = field.value
        if (place === 'row') return [name, type]
        return isProperty(place) ? [type, typedProperty(field.value, place)] : type
    }
    const fresh = useFreshProblems(problems, typed)

    return (place: Place): string[] => fresh(place).flatMap(problemTexts)
}
