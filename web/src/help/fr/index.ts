import type { Chapter } from '../types'
import architecture from './architecture'
import apis from './apis'
import archives from './archives'
import data from './data'
import diagram from './diagram'
import functions from './functions'
import jobs from './jobs'
import maps from './maps'
import migrations from './migrations'
import records from './records'
import rules from './rules'
import settings from './settings'
import start from './start'
import tables from './tables'

// The chapters, in the order of the table of contents.
export default [
    architecture,
    start,
    tables,
    records,
    maps,
    data,
    rules,
    diagram,
    functions,
    apis,
    jobs,
    archives,
    migrations,
    settings
] as const satisfies readonly Chapter[]
