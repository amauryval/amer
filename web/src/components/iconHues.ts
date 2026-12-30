// The hue of an icon says its family (spec/admin.md §A0.1); the tokens are in theme.css.
import type { Component } from 'vue'
import {
    Archive,
    ArchiveRestore,
    ArchiveX,
    ArrowLeftRight,
    ArrowRight,
    BookOpen,
    Check,
    CheckCheck,
    CircleQuestionMark,
    Columns3,
    Combine,
    Copy,
    Donut,
    Download,
    Eye,
    FileText,
    FileX,
    FilterX,
    House,
    Info,
    LayoutGrid,
    Link,
    List,
    ListFilter,
    ListTree,
    LogOut,
    Magnet,
    Map as MapIcon,
    MapPin,
    Maximize2,
    Minimize2,
    Monitor,
    Moon,
    Network,
    Paperclip,
    PenLine,
    Pencil,
    Pentagon,
    Pin,
    PinOff,
    Play,
    Plus,
    Redo2,
    RefreshCw,
    RotateCcw,
    RotateCw,
    Save,
    Spline,
    Square,
    SquarePen,
    Sun,
    Table2,
    TextCursorInput,
    Undo2,
    Upload,
    Waypoints
} from '@lucide/vue'
import type { FieldType } from '@/api/schema'

export const HUE = {
    sky: 'text-hue-sky',
    violet: 'text-hue-violet',
    green: 'text-hue-green',
    teal: 'text-hue-teal',
    orange: 'text-hue-orange',
    pink: 'text-hue-pink'
} as const

// Texts, numbers, dates, geometries, keys and files.
export const FIELD_HUES: Record<FieldType, string> = {
    text: HUE.sky,
    json: HUE.sky,
    integer: HUE.green,
    decimal: HUE.green,
    boolean: HUE.green,
    date: HUE.orange,
    instant: HUE.orange,
    geometry: HUE.teal,
    relation: HUE.violet,
    relations: HUE.violet,
    file: HUE.pink,
    files: HUE.pink,
    '': 'text-base-content/60'
}

const FAMILIES: [string, Component[]][] = [
    // Going and seeing.
    [
        HUE.sky,
        [
            Archive,
            ArrowRight,
            BookOpen,
            CircleQuestionMark,
            Eye,
            FileText,
            House,
            Info,
            LogOut,
            Network,
            Table2
        ]
    ],
    // Editing.
    [
        HUE.violet,
        [
            ArchiveX,
            Check,
            Combine,
            Link,
            PenLine,
            Pencil,
            Pin,
            PinOff,
            Play,
            Plus,
            Save,
            SquarePen,
            TextCursorInput
        ]
    ],
    // Taking back and reading again.
    [HUE.orange, [ArchiveRestore, FileX, Redo2, RefreshCw, RotateCcw, RotateCw, Undo2]],
    // Copying and moving files.
    [HUE.pink, [ArrowLeftRight, Copy, Download, Paperclip, Upload]],
    // Choosing what is shown.
    [
        HUE.green,
        [
            CheckCheck,
            Columns3,
            FilterX,
            LayoutGrid,
            List,
            ListFilter,
            ListTree,
            Maximize2,
            Minimize2,
            Monitor,
            Moon,
            Square,
            Sun
        ]
    ],
    // The map and its drawing.
    [HUE.teal, [Donut, Magnet, MapIcon, MapPin, Pentagon, Spline, Waypoints]]
]

const ACTION_HUES = new Map(
    FAMILIES.flatMap(([hue, icons]) => icons.map((icon): [Component, string] => [icon, hue]))
)

// An icon of no family, closing or moving, has the full colour of the text.
export const actionHue = (icon: Component): string => ACTION_HUES.get(icon) ?? 'text-base-content'
