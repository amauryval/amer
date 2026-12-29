// The name itself, numbered from 2 when taken, whatever the case.
export const freeName = (base: string, taken: string[]): string => {
    const used = new Set(taken.map((name) => name.toLowerCase()))
    let name = base
    for (let number = 2; used.has(name.toLowerCase()); number++) name = `${base}_${number}`
    return name
}
