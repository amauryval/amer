import { describe, expect, it } from 'vitest'
import { inputAccept, takesContents, takesLinks, takesType, uncoveredTypes } from '../fileKinds'

describe('takesType', () => {
    it('takes any content and no link without accept', () => {
        expect(takesType(undefined, 'image/png')).toBe(true)
        expect(takesType(undefined, 'link/page')).toBe(false)
    })

    it('takes everything with the star', () => {
        expect(takesType(['*'], 'image/png')).toBe(true)
        expect(takesType(['*'], 'link/page')).toBe(true)
    })

    it('takes the family of a wildcard kind', () => {
        expect(takesType(['image/*'], 'image/png')).toBe(true)
        expect(takesType(['image/*'], 'video/mp4')).toBe(false)
        expect(takesType(['link/*'], 'link/page')).toBe(true)
        expect(takesType(['link/*'], 'image/png')).toBe(false)
    })

    it('takes the exact type alone', () => {
        expect(takesType(['application/pdf'], 'application/pdf')).toBe(true)
        expect(takesType(['application/pdf'], 'application/zip')).toBe(false)
    })
})

describe('takesLinks', () => {
    it('takes no link without accept or with contents only', () => {
        expect(takesLinks(undefined)).toBe(false)
        expect(takesLinks([])).toBe(false)
        expect(takesLinks(['image/*'])).toBe(false)
    })

    it('takes links with the star or a link type', () => {
        expect(takesLinks(['*'])).toBe(true)
        expect(takesLinks(['link/page'])).toBe(true)
        expect(takesLinks(['image/*', 'link/video'])).toBe(true)
    })
})

describe('takesContents', () => {
    it('takes contents without accept', () => {
        expect(takesContents(undefined)).toBe(true)
    })

    it('takes no content when accept names links only or nothing', () => {
        expect(takesContents([])).toBe(false)
        expect(takesContents(['link/page'])).toBe(false)
    })

    it('takes contents with the star or a content type', () => {
        expect(takesContents(['*'])).toBe(true)
        expect(takesContents(['image/*'])).toBe(true)
    })
})

describe('inputAccept', () => {
    it('narrows nothing without accept or with the star', () => {
        expect(inputAccept(undefined)).toBeUndefined()
        expect(inputAccept(['*'])).toBeUndefined()
    })

    it('lists the content types alone', () => {
        expect(inputAccept(['image/png', 'link/page'])).toBe('image/png')
        expect(inputAccept(['image/*', 'application/pdf'])).toBe('image/*,application/pdf')
    })

    it('adds the extension of a Parquet file', () => {
        expect(inputAccept(['application/vnd.apache.parquet', 'link/page'])).toBe(
            'application/vnd.apache.parquet,.parquet'
        )
    })
})

describe('uncoveredTypes', () => {
    it('lists no type that a whole kind names', () => {
        expect(uncoveredTypes(['image/*'])).toEqual([])
        expect(uncoveredTypes(['application/pdf'])).toEqual([])
    })

    it('lists the types that no whole kind names', () => {
        expect(uncoveredTypes(['application/zip'])).toEqual(['application/zip'])
        expect(uncoveredTypes(['application/msword'])).toEqual(['application/msword'])
    })

    it('lists the types of a kind that is only partly named', () => {
        expect(
            uncoveredTypes([
                'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
            ])
        ).toEqual(['application/vnd.openxmlformats-officedocument.wordprocessingml.document'])
    })
})
