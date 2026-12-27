import { onBeforeUnmount, shallowRef } from 'vue'
import { ApiError, onAccessLost } from '@/api/http'
import { getSession, type Session } from '@/api/session'

export type SessionState =
    | { kind: 'loading' }
    | { kind: 'signedOut' }
    | { kind: 'notAdministrator'; session: Session }
    | { kind: 'administrator'; session: Session }
    | { kind: 'unavailable'; code: string }

const stateOf = (session: Session): SessionState => {
    if (!session.logged_in) return { kind: 'signedOut' }
    return { kind: session.authorized ? 'administrator' : 'notAdministrator', session }
}

// Who is signed in, for the whole admin: asked once, then told by any call that loses the access.
export function useSession() {
    const state = shallowRef<SessionState>({ kind: 'loading' })

    const ask = async () => {
        try {
            state.value = stateOf(await getSession())
        } catch (error) {
            const code = error instanceof ApiError ? error.code : 'unreachable'
            state.value = { kind: 'unavailable', code }
        }
    }

    const retry = () => {
        state.value = { kind: 'loading' }
        void ask()
    }

    const stopListening = onAccessLost((loss) => {
        if (loss === 'unauthenticated') state.value = { kind: 'signedOut' }
        else if (state.value.kind === 'administrator') {
            state.value = { kind: 'notAdministrator', session: state.value.session }
        }
    })

    onBeforeUnmount(stopListening)

    void ask()

    return { state, retry }
}
