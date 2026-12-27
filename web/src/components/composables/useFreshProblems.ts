import { shallowRef, watch } from 'vue'
import type { Problem } from '@/api/problems'

// The problems of each place, until what is typed there changes: they are told of the old value.
export function useFreshProblems(
    problems: () => Partial<Record<string, Problem[]>>,
    valueOf: (place: string) => unknown
) {
    const told = shallowRef<Record<string, string>>({})
    const written = (place: string) => JSON.stringify([valueOf(place)])

    watch(
        problems,
        (now) => {
            const places = Object.keys(now).map((place) => [place, written(place)])
            told.value = Object.fromEntries(places)
        },
        { immediate: true }
    )

    return (place: string): Problem[] =>
        told.value[place] === written(place) ? (problems()[place] ?? []) : []
}
