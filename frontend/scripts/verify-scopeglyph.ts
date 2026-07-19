import { readdirSync, readFileSync } from 'node:fs'
import { join, relative, sep } from 'node:path'

type IconClassification =
  | 'scopeglyph'
  | 'tabler'
  | 'local-svg'
  | 'element-plus'
  | 'icon-catalog'
  | 'non-icon'
  | 'legacy'

type IconOccurrence = {
  file: string
  line: number
  icon: string
  classification: IconClassification
  migrationStatus: 'current' | 'temporary-allowlist' | 'blocked'
}

const sourceRoot = join(process.cwd(), 'src')
const sourceExtensions = new Set(['.ts', '.tsx', '.vue'])
const temporaryWaveAllowlist = [
  'src/views/Asset/',
  'src/views/Dashboard/',
  'src/views/Task/',
  'src/views/Traffic/',
  'src/views/Node/',
  'src/views/Project/',
  'src/views/Plugins/',
  'src/views/Configuration/',
  'src/views/Poc/',
  'src/views/Fingerprint/',
  'src/views/Sensitive/',
  'src/views/DictionaryManagement/',
  'src/views/Components/',
  'src/components/Dialog/',
  'src/components/Qrcode/',
  'src/components/Search/',
  'src/components/Setting/',
  'src/components/Table/',
  'src/components/TabMenu/',
  'src/components/TagsView/',
  'src/components/UserInfo/',
  'src/components/VideoPlayerViewer/'
]

const normalizePath = (path: string) => path.split(sep).join('/')

const collectFiles = (directory: string): string[] =>
  readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name)
    if (entry.isDirectory()) return collectFiles(path)
    if (entry.name.endsWith('.spec.ts')) return []
    const extension = entry.name.slice(entry.name.lastIndexOf('.'))
    return sourceExtensions.has(extension) ? [path] : []
  })

const classifyIcon = (file: string, icon: string): IconClassification => {
  if (file.startsWith('src/components/IconPicker/src/data/')) return 'icon-catalog'
  if (/^(?:onUpdate|traffic|update|virtual):/.test(icon)) return 'non-icon'
  if (icon.startsWith('scope.')) return 'scopeglyph'
  if (icon.startsWith('tabler:')) return 'tabler'
  if (icon.startsWith('svg-icon:')) return 'local-svg'
  if (icon.startsWith('element-plus:')) return 'element-plus'
  return 'legacy'
}

const isTemporarilyAllowed = (file: string) =>
  temporaryWaveAllowlist.some((directory) => file.startsWith(directory))

const explicitIconPattern = /(['"])(scope\.[a-z0-9.-]+|[a-z0-9-]+:[a-z0-9][a-z0-9-]*)\1/gi

const occurrences = collectFiles(sourceRoot).flatMap((absoluteFile): IconOccurrence[] => {
  const file = normalizePath(relative(process.cwd(), absoluteFile))
  const source = readFileSync(absoluteFile, 'utf8')

  return Array.from(source.matchAll(explicitIconPattern)).map((match) => {
    const icon = match[2]
    const line = source.slice(0, match.index).split(/\r?\n/).length
    const classification = classifyIcon(file, icon)
    const migrationStatus =
      classification !== 'legacy'
        ? 'current'
        : isTemporarilyAllowed(file)
          ? 'temporary-allowlist'
          : 'blocked'

    return { file, line, icon, classification, migrationStatus }
  })
})

const legacyIcons = occurrences.filter(({ classification }) => classification === 'legacy')
const blockedIcons = legacyIcons.filter(({ migrationStatus }) => migrationStatus === 'blocked')

for (const { file, line, icon, migrationStatus } of legacyIcons) {
  console.log(`file=${file} line=${line} legacyIcon=${icon} migrationStatus=${migrationStatus}`)
}

const classificationCounts = occurrences.reduce<Record<IconClassification, number>>(
  (counts, { classification }) => ({
    ...counts,
    [classification]: counts[classification] + 1
  }),
  {
    scopeglyph: 0,
    tabler: 0,
    'local-svg': 0,
    'element-plus': 0,
    'icon-catalog': 0,
    'non-icon': 0,
    legacy: 0
  }
)

console.log(
  `ScopeGlyph audit: scanned=${occurrences.length} scopeglyph=${classificationCounts.scopeglyph} tabler=${classificationCounts.tabler} localSvg=${classificationCounts['local-svg']} elementPlus=${classificationCounts['element-plus']} iconCatalog=${classificationCounts['icon-catalog']} nonIcon=${classificationCounts['non-icon']} legacy=${classificationCounts.legacy} blocked=${blockedIcons.length}`
)

if (blockedIcons.length > 0) process.exitCode = 1
