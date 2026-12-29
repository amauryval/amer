import { describe, expect, it } from 'vitest'
import type { MessageKey } from '@/i18n/keys'
import { t } from '@/i18n/text'
import { NBSP } from '@/test/server'
import { causeText } from '@/views/archives/causeText'

describe('causeText', () => {
    it.each<[string, MessageKey]>([
        ['unreadable', 'archives.unreadable'],
        ['damaged', 'archives.damaged'],
        ['key', 'archives.key'],
        ['newer', 'archives.newer'],
        ['disk_full', 'error.disk_full']
    ])('says the cause %s by its text, without its detail', (cause, key) => {
        expect(causeText(`${cause}: detail of the run`)).toBe(t(key))
    })

    it('says a full disk in one sentence', () => {
        expect(causeText('disk_full: no space left on device')).toBe(
            'Il ne reste plus assez de place sur le disque du serveur.'
        )
    })

    it('keeps a message whose prefix is no cause, raw', () => {
        expect(causeText('weird: detail')).toBe('weird: detail')
    })

    it('keeps a message without a prefix, raw', () => {
        expect(causeText('boom')).toBe('boom')
    })

    it('says a refusal of the migrations with its detail', () => {
        expect(causeText('migrations_refused: x')).toBe(
            `Les migrations de l’application refusent cette archive, rien n’a été changé${NBSP}: x`
        )
    })

    it('says a refusal of the migrations without detail by its error text', () => {
        expect(causeText('migrations_refused')).toBe(t('error.migrations_refused'))
    })
})
