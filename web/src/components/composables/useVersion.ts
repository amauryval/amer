import { onMounted, shallowRef } from 'vue'
import { getVersion, type Version } from '@/api/version'

// The version of the server, null while it is read and when it cannot be.
export function useVersion() {
    const version = shallowRef<Version | null>(null)

    onMounted(async () => {
        try {
            version.value = await getVersion()
        } catch {
            version.value = null
        }
    })

    return version
}
