export interface Session {
    logged_in: boolean
    authorized: boolean
    roles?: string[]
    user?: { provider: string; id: string }
    profile?: { username?: string; name?: string; email?: string }
}

export type Writable = keyof Creates & keyof UserTables & string

export type Values<N extends Writable> = Omit<Creates[N], 'id'>

export type Changes<N extends Writable> = Partial<Values<N>>

export type Write =
    | {
          [N in Writable & CreateTables]: { op: 'create'; table: N; id?: string; values: Values<N> }
      }[Writable & CreateTables]
    | {
          [N in Writable & UpdateTables]: {
              op: 'update'
              table: N
              id: string
              _version: number
              values: Changes<N>
          }
      }[Writable & UpdateTables]
    | {
          [N in Writable & DeleteTables]: { op: 'delete'; table: N; id: string; _version: number }
      }[Writable & DeleteTables]

export type Written<W> = W extends { op: 'delete' }
    ? null
    : W extends { table: infer N extends Writable }
      ? UserTables[N]
      : never

function here(): string {
    return location.pathname + location.search
}

export function createUserClient(options: ClientOptions = {}) {
    const base = options.base ?? ''
    const send = sender(options)

    async function answered<T>(path: string, init: RequestInit): Promise<T> {
        const response = await send(path, init)
        return (await response.json()) as T
    }

    return {
        ...reader<UserView>(send, 'user', base),
        ...fileAddresses(base),
        ...dataFileReader(send, 'user', base),
        ...fileWriter(send),
        call: caller<UserFunction>(send),
        follow: follower<UserLiveTable, UserChannel>(base, ''),

        async create<N extends Writable & CreateTables>(
            table: N,
            values: Creates[N]
        ): Promise<UserTables[N]> {
            const request = json('POST', values)
            return (await answered<{ item: UserTables[N] }>(tablePath(table), request)).item
        },

        async update<N extends Writable & UpdateTables>(
            table: N,
            id: string,
            version: number,
            changes: Changes<N>
        ): Promise<UserTables[N]> {
            const request = json('PATCH', { ...changes, _version: version })
            return (await answered<{ item: UserTables[N] }>(tablePath(table, id), request)).item
        },

        async delete(table: Writable & DeleteTables, id: string, version: number): Promise<void> {
            await send(`${tablePath(table, id)}?_version=${version}`, { method: 'DELETE' })
        },

        async batch<const W extends readonly Write[]>(
            writes: W
        ): Promise<{ -readonly [K in keyof W]: Written<W[K]> }> {
            const request = json('POST', { writes })
            type Answer = { items: { -readonly [K in keyof W]: Written<W[K]> } }
            return (await answered<Answer>('/api/batch', request)).items
        },

        session(): Promise<Session> {
            return answered<Session>('/api/auth/session', {})
        },

        signIn(returnTo: string = here()): void {
            location.assign(`${base}/api/auth/login?return_to=${encodeURIComponent(returnTo)}`)
        },

        // A form leaves the page: the provider's logout is a redirection fetch cannot follow.
        signOut(returnTo: string = here()): void {
            const form = document.createElement('form')
            form.method = 'post'
            form.action = `${base}/api/auth/logout`
            const field = document.createElement('input')
            field.type = 'hidden'
            field.name = 'return_to'
            field.value = returnTo
            form.append(field)
            document.body.append(form)
            form.submit()
        }
    }
}
