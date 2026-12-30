import { lazyChunk } from '@/components/composables/useChunk'
import type { Chapter } from './types'

const { content: chapters, failed, load } = lazyChunk<readonly Chapter[]>(() => import('./fr'))

export const useHelpChapters = () => ({ chapters, failed, load })
