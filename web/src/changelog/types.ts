// What a version of Amer brings, in sentences for who uses the admin or the API, marked as those of
// the documentation. What no published version has yet has neither number nor date.
export interface Release {
    version: string | null
    // The day of its publication, 'YYYY-MM-DD'.
    date: string | null
    added: readonly string[]
    changed: readonly string[]
    fixed: readonly string[]
}
