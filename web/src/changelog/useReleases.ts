import { lazyChunk } from '@/components/composables/useChunk'
import type { Release } from './types'

const {
    content: releases,
    failed,
    load
} = lazyChunk<readonly Release[]>(() => import('./releases'))

export const useReleases = () => ({ releases, failed, load })
