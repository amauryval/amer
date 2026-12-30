// What a field is shown as: its type, a list of choices for a text with values allowed, or the shape
// of a geometry.
import type { FieldDefinition, FieldType, Shape } from '@/api/schema'
import { t } from '@/i18n/text'

export const isChoiceList = ({ type, values }: FieldDefinition): boolean =>
    type === 'text' && values !== undefined

export const kindName = (type: FieldType, choices = false, shape?: Shape): string => {
    if (shape) return t('geometry.kind', { shape: t(`geometry.shape.${shape}`) })
    return t(choices ? 'fieldType.choices' : `fieldType.${type || 'other'}`)
}
