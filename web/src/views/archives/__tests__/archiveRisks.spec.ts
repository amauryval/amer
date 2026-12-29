import { describe, expect, it } from 'vitest'
import type { ArchiveList } from '@/api/archives'
import type { Run } from '@/api/jobs'
import { aList, anArchive } from '@/test/archives'
import { aRun } from '@/test/jobs'
import { type ArchiveRisk, archiveRisks } from '@/views/archives/archiveRisks'

const SAVED = [anArchive({ on_storage: true })]

describe('archiveRisks', () => {
    it.each<[string, ArchiveList, Run | undefined, ArchiveRisk[]]>([
        ['nothing when the archives are on the storage', aList({ archives: SAVED }), undefined, []],
        ['nothing when the last run did not fail', aList({ archives: SAVED }), aRun(), []],
        ['none when no archive is made', aList(), undefined, ['none']],
        [
            'failed when the last run failed',
            aList({ archives: SAVED }),
            aRun({ state: 'failed' }),
            ['failed']
        ],
        [
            'failed rather than none when no archive is made',
            aList(),
            aRun({ state: 'failed' }),
            ['failed']
        ],
        [
            'noStorage when no storage is set',
            aList({ storage: false, archives: SAVED }),
            undefined,
            ['noStorage']
        ],
        [
            'storageError when the storage fails',
            aList({ storage_error: true, archives: SAVED }),
            undefined,
            ['storageError']
        ],
        [
            'storageError rather than noCopy when the storage fails',
            aList({ storage_error: true, archives: [anArchive()] }),
            undefined,
            ['storageError']
        ],
        [
            'noStorage hides a storage error',
            aList({ storage: false, storage_error: true, archives: SAVED }),
            undefined,
            ['noStorage']
        ],
        [
            'noCopy when no archive is on the storage',
            aList({ archives: [anArchive()] }),
            undefined,
            ['noCopy']
        ],
        [
            'failed and noCopy together',
            aList({ archives: [anArchive()] }),
            aRun({ state: 'failed' }),
            ['failed', 'noCopy']
        ]
    ])('gives the risks, %s', (_, list, lastRun, expected) => {
        expect(archiveRisks(list, lastRun)).toEqual(expected)
    })
})
