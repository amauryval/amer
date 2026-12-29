// What a field is shown as: its type, or a list of choices for a text with values allowed.
import type { FieldDefinition, FieldType } from '@/api/schema'
import { t } from '@/i18n/text'

export const isChoiceList = ({ type, values }: FieldDefinition): boolean =>
    type === 'text' && values !== undefined

export const kindName = (type: FieldType, choices = false): string =>
    t(choices ? 'fieldType.choices' : `fieldType.${type || 'other'}`)
