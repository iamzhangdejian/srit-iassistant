import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { test } from 'node:test'

import { LOCALE_BUNDLES, collectLocaleKeys, type LocaleName } from '../localeKeyAudit.ts'

/**
 * Guards keys that are assembled from a local string constant, e.g.
 *
 *   const w = 'knowledgeEditor.wikiBrowser'
 *   t(`${w}.tabDocuments`)
 *
 * The existing audit (localeKeyAudit.test.ts / localeGapScan.ts) only resolves
 * template literals whose *literal* prefix is statically known, so `${w}.foo`
 * slips through: nothing references that full key anywhere in the sources, and
 * no locale has to define it. When it is missing, vue-i18n renders the raw key
 * ("knowledgeEditor.wikiBrowser.tabDocuments") straight into the UI — which is
 * exactly how the knowledge-base tab bar shipped broken.
 *
 * This test extracts every `const <name> = '<prefix>'` declaration and every
 * `${<name>}.<key>` usage in that same file, joins them, and requires the key to
 * exist in every shipped locale.
 */

const SOURCE_ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..')
const SOURCE_EXT = /\.(vue|ts)$/
const SKIP_DIR = /\/i18n\/locales$|\/node_modules$/
const CONST_PREFIX = /const\s+([A-Za-z0-9_]+)\s*(?::\s*string\s*)?=\s*'([A-Za-z0-9_.]+)'/g

function walk(dir: string, out: string[] = []): string[] {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) {
      if (!SKIP_DIR.test(path)) walk(path, out)
    } else if (SOURCE_EXT.test(entry.name) && !entry.name.endsWith('.test.ts')) {
      out.push(path)
    }
  }
  return out
}

/** prefix.key -> first file that references it, for readable failures. */
function collectConstPrefixedKeys(rootDir: string): Map<string, string> {
  const found = new Map<string, string>()
  for (const file of walk(rootDir)) {
    const source = readFileSync(file, 'utf8')
    const prefixes = new Map<string, string>()
    for (const match of source.matchAll(CONST_PREFIX)) prefixes.set(match[1], match[2])
    if (prefixes.size === 0) continue
    for (const [name, prefix] of prefixes) {
      // Capture the whole dotted tail, not just the first segment: `${NS}.attr.builtin_page`
      // must be checked as `...gallery.attr.builtin_page`, not `...gallery.attr`.
      const usage = new RegExp(`\\$\\{${name}\\}((?:\\.[A-Za-z0-9_]+)+)`, 'g')
      for (const match of source.matchAll(usage)) {
        const end = match.index + match[0].length
        // A trailing `${` means the next segment is interpolated at runtime
        // (e.g. `${NS}.attr.${flag}`) — the full key cannot be known statically.
        if (source.startsWith('$', end)) continue
        found.set(`${prefix}${match[1]}`, file)
      }
    }
  }
  return found
}

let keysByLocale: Record<LocaleName, Set<string>>
let constKeys: Map<string, string>

test('const-prefixed i18n keys exist in every locale', () => {
  keysByLocale = Object.fromEntries(
    Object.entries(LOCALE_BUNDLES).map(([name, bundle]) => [name, collectLocaleKeys(bundle)]),
  ) as Record<LocaleName, Set<string>>

  constKeys = collectConstPrefixedKeys(SOURCE_ROOT)
  assert.ok(constKeys.size > 0, 'expected the scan to find at least one const-prefixed key')

  const missing: string[] = []
  for (const [key, file] of constKeys) {
    for (const [locale, keys] of Object.entries(keysByLocale)) {
      if (!keys.has(key)) {
        missing.push(`${locale}: ${key} (used in ${file.slice(SOURCE_ROOT.length + 1)})`)
      }
    }
  }

  assert.deepEqual(
    missing,
    [],
    'template literals built from a local constant still need real translations; '
      + 'add the key to every locale under src/i18n/locales/',
  )
})