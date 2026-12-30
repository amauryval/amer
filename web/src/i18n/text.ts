import { toFailure } from '@/api/http'
import { problemsOf, type Problem } from '@/api/problems'
import { coveringKinds, uncoveredTypes } from '@/components/fileKinds'
import { formatNumber } from './formats'
import { i18n } from './i18n'
import type { MessageKey } from './keys'

export const t = (
    key: MessageKey,
    params: Record<string, string | number> = {},
    plural?: number
): string =>
    plural === undefined ? i18n.global.t(key, params) : i18n.global.t(key, params, plural)

export const countText = (key: MessageKey, count: number): string =>
    t(key, { count: formatNumber(count) }, count)

const fieldTypeText = (type: unknown): string => {
    const key = `fieldType.${String(type)}`
    return i18n.global.te(key) ? i18n.global.t(key) : String(type)
}

const shapeText = (shape: unknown): string => {
    const key = `geometry.shape.${String(shape)}`
    return i18n.global.te(key) ? i18n.global.t(key) : String(shape)
}

const valueText = (value: unknown): string =>
    typeof value === 'object' ? JSON.stringify(value) : String(value)

const textParams = (params: Record<string, unknown>): Record<string, string> =>
    Object.fromEntries(
        Object.entries(params).map(([name, value]) => [
            name,
            Array.isArray(value) ? value.map(valueText).join(', ') : valueText(value)
        ])
    )

// The message of a code the server sends, or a general one when the catalog does not hold it.
export const errorText = (code: string, params: Record<string, unknown> = {}): string => {
    // What a version serves is a table, or a field of one.
    const ofField = code === 'served' && typeof params.field === 'string'
    const key = ofField ? 'error.servedField' : `error.${code}`
    return i18n.global.te(key) ? i18n.global.t(key, textParams(params)) : t('error.unknown')
}

// A hook of the project chooses its own code: one the catalog does not hold is told as it is.
export const failureText = (code: string, params: Record<string, unknown> = {}): string => {
    const text = errorText(code, params)
    return i18n.global.te(`error.${code}`) ? text : t('error.withCode', { message: text, code })
}

// Types of files as one reads them: the kinds naming them, the others as they are.
export const typesText = (types: string[]): string =>
    [
        ...coveringKinds(types).map(({ key, link }) => {
            const name = t(`fileKind.${key}`)
            return link ? t('fileKind.linkOf', { name }) : name
        }),
        ...uncoveredTypes(types)
    ].join(', ')

// What a file field takes; none said, any content and no link.
export const acceptText = (accept: string[] | undefined): string => {
    if (!accept) return t('accept.files')
    return accept.join() === '*' ? t('accept.all') : typesText(accept)
}

// A refusal naming no type is of a link, to a field that takes none.
const refusedKindText = ({ accept }: Problem['params']): string =>
    Array.isArray(accept)
        ? t('problem.accept', { accept: typesText(accept.map(String)) })
        : t('problem.noLinks')

// What the engine asks of the name of a table or a field.
export const NAME_PATTERN = '^[a-z][a-z0-9_]*$'

const LINK_TARGET = /^fields\..+\.table$/

const problemMessage = ({ path, code, params }: Problem): string => {
    // Whatever the filter refuses of a change, the filter is changed first.
    if (path.startsWith('public.where.')) return t('problem.publicWhere')
    if (code === 'read_only' && path.startsWith('roles.')) return t('problem.adminRole')
    if (code === 'required' && LINK_TARGET.test(path)) return t('problem.target')
    if (code === 'pattern' && params.pattern === NAME_PATTERN) return t('problem.name')
    // The expression the server refuses with says nothing to who types an address.
    if (code === 'pattern' && path === 'map_style') return t('problem.mapStyle')
    if (code === 'accept') return refusedKindText(params)
    if (code === 'type' && params.type === 'geometry') return t('problem.geometry')
    // A collection has no multiple form.
    if (code === 'shape' && params.shape === 'geometrycollection')
        return t('problem.shapeCollection')
    const key = `problem.${code}`
    if (!i18n.global.te(key)) return t('error.unknown')
    const named = textParams(params)
    if (params.type !== undefined) named.type = fieldTypeText(params.type)
    if (params.shape !== undefined) named.shape = shapeText(params.shape)
    return i18n.global.t(key, named)
}

// What a problem says, then the number of records in place breaking the constraint.
export const problemTexts = (problem: Problem): string[] => {
    const { records } = problem.params
    // On a definition, these say it all with the number of records.
    if (problem.path.startsWith('fields.') && typeof records === 'number') {
        if (problem.code === 'accept') return [countText('problem.acceptRecords', records)]
        if (problem.code === 'shape') {
            const named = { count: formatNumber(records), shape: shapeText(problem.params.shape) }
            return [t('problem.shapeRecords', named, records)]
        }
    }
    const message = problemMessage(problem)
    if (typeof records !== 'number') return [message]
    return [message, countText('problem.records', records)]
}

// Why a request failed, in one text: its problems when it names some.
export const refusalText = (error: unknown): string => {
    const failure = toFailure(error)
    const problems = problemsOf(failure)
    return problems.length > 0
        ? problems.flatMap(problemTexts).join(' ')
        : errorText(failure.code, failure.params)
}
