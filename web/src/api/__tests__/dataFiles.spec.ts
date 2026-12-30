import { describe, expect, it } from 'vitest'
import { isDataFile } from '../dataFiles'

const setupFile = (type: string, digest: string | null) => ({ type, digest })

describe('isDataFile', () => {
    it.each([['text/csv'], ['application/vnd.apache.parquet']])(
        'takes a %s with a digest',
        (type) => {
            expect(isDataFile(setupFile(type, 'digest-1'))).toBe(true)
        }
    )

    it('takes no link, which has no digest', () => {
        expect(isDataFile(setupFile('link/page', null))).toBe(false)
        expect(isDataFile(setupFile('text/csv', null))).toBe(false)
    })

    it('takes no other type', () => {
        expect(isDataFile(setupFile('application/pdf', 'digest-1'))).toBe(false)
    })
})
