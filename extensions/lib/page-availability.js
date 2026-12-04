'use strict'

/**
 * Shared source of truth for the generated availability sidebar (see
 * page-availability-extension.js) and its markdown-mirror counterpart (see
 * markdown-export-extension.js). Wording and display names live here so
 * they're a one-file edit.
 */

const { versionNum } = require('./guides-server')

const ALL_PLANS = ['Free', 'Performance', 'Scale']

const VCS_DISPLAY_NAMES = {
  github: 'GitHub',
  'github-enterprise': 'GitHub Enterprise Server',
  gitlab: 'GitLab',
  'gitlab-self-hosted': 'GitLab self-managed',
  bitbucket: 'Bitbucket Cloud',
  'cursor-origin': 'Cursor Origin',
  forgejo: 'Forgejo',
}

const LABELS = {
  plan: 'Cloud plans',
  vcs: 'Version control',
  server: 'Server version',
}

const VCS_ALL_TEXT = 'All supported providers'
// Rendered path for VCS_ALL_TEXT's link.
const VCS_OVERVIEW_PATH = '/guides/integration/version-control-system-integration-overview/'

// Antora components in scope for the sidebar (checked via page-component-name).
const SCOPED_COMPONENTS = ['guides', 'reference']

// Returns the sidebar text for a Server build, or null when the page is
// available from the baseline (the earliest covered version, set by
// guides-versions-extension.js as the server-baseline-version attribute).
function getServerVersionAvailability(rawMin, rawBaseline) {
  const min = typeof rawMin === 'string' ? rawMin.replace(/"/g, '').trim() : ''
  if (!/^\d+\.\d+$/.test(min)) return null
  const baseline = typeof rawBaseline === 'string' ? rawBaseline.trim() : ''
  if (/^\d+\.\d+$/.test(baseline) && versionNum(min) <= versionNum(baseline)) return null
  return `${min} and later`
}

function parseList(rawValue) {
  if (!rawValue || typeof rawValue !== 'string') return []
  return rawValue.split(',').map((v) => v.trim()).filter(Boolean)
}

/**
 * @param {string} rawValue - the page-plan attribute value
 * @param {(msg: string) => void} [logWarning]
 * @returns {{ restricted: boolean, text: string } | null} null when there's
 *   nothing usable to show (attribute missing, blank, or every value unknown)
 */
function getPlanAvailability(rawValue, logWarning = console.warn) {
  const values = parseList(rawValue)
  if (values.length === 0) return null

  const known = values.filter((v) => {
    if (ALL_PLANS.includes(v)) return true
    logWarning(`page-availability: unknown page-plan value "${v}"`)
    return false
  })
  if (known.length === 0) return null

  return {
    restricted: known.length < ALL_PLANS.length,
    text: known.join(', '),
  }
}

/**
 * @param {string} rawValue - the page-vcs attribute value
 * @param {(msg: string) => void} [logWarning]
 * @returns {{ restricted: boolean, text: string, isAll: boolean } | null}
 */
function getVcsAvailability(rawValue, logWarning = console.warn) {
  const values = parseList(rawValue)
  if (values.length === 0) return null

  if (values.length === 1 && values[0] === 'all') {
    return { restricted: false, text: VCS_ALL_TEXT, isAll: true }
  }

  const known = values
    .filter((v) => {
      if (VCS_DISPLAY_NAMES[v]) return true
      logWarning(`page-availability: unknown page-vcs value "${v}"`)
      return false
    })
    .map((v) => VCS_DISPLAY_NAMES[v])
  if (known.length === 0) return null

  return { restricted: true, text: known.join(', '), isAll: false }
}

const PLATFORM_LABELS = { cloud: 'Cloud', server: 'Server' }

/**
 * Structured platform data for the page header.
 * @param {string} rawPlatform - the page-platform attribute value
 * @param {string} rawMinVersion - the page-server-min-version attribute value
 * @param {string} rawBaseline - the Server baseline version
 * @returns {Array<{ key: string, label: string }>} empty when nothing usable.
 *   The Server label is "Server X.Y" when the minimum version is later than
 *   the baseline, otherwise "Server".
 */
function getPlatforms(rawPlatform, rawMinVersion, rawBaseline) {
  const items = []
  parseList(rawPlatform).forEach((value) => {
    const key = value.toLowerCase()
    if (!PLATFORM_LABELS[key] || items.some((i) => i.key === key)) return
    let label = PLATFORM_LABELS[key]
    if (key === 'server' && getServerVersionAvailability(rawMinVersion, rawBaseline)) {
      label = `${label} ${String(rawMinVersion).replace(/"/g, '').trim()}`
    }
    items.push({ key, label })
  })
  return items
}

/**
 * Structured VCS data for the page header.
 * @param {string} rawValue - the page-vcs attribute value
 * @param {(msg: string) => void} [logWarning]
 * @returns {{ isAll: boolean, items: Array<{ key: string, label: string }> } | null}
 *   null when the attribute is missing or has no usable value. For "all",
 *   items lists every provider.
 */
function getVcsItems(rawValue, logWarning = console.warn) {
  const values = parseList(rawValue)
  if (values.length === 0) return null
  const toItem = (key) => ({ key, label: VCS_DISPLAY_NAMES[key] })
  if (values.length === 1 && values[0] === 'all') {
    return { isAll: true, items: Object.keys(VCS_DISPLAY_NAMES).map(toItem) }
  }
  const items = values
    .filter((v) => {
      if (VCS_DISPLAY_NAMES[v]) return true
      logWarning(`page-availability: unknown page-vcs value "${v}"`)
      return false
    })
    .map(toItem)
  if (items.length === 0) return null
  return { isAll: false, items }
}

/**
 * Plan badge text for the page header (Cloud build only; the caller decides).
 * @param {string} rawValue - the page-plan attribute value
 * @returns {string | null} "Performance & Scale", "Scale", or null for any
 *   other combination, including any list containing Free.
 */
function getPlanBadge(rawValue) {
  const values = parseList(rawValue)
  if (values.length === 0 || values.includes('Free')) return null
  const set = new Set(values)
  if (set.size === 1 && set.has('Scale')) return 'Scale'
  if (set.size === 2 && set.has('Performance') && set.has('Scale')) return 'Performance & Scale'
  return null
}

module.exports = {
  getPlatforms,
  getVcsItems,
  getPlanBadge,
  ALL_PLANS,
  VCS_DISPLAY_NAMES,
  LABELS,
  VCS_ALL_TEXT,
  VCS_OVERVIEW_PATH,
  SCOPED_COMPONENTS,
  parseList,
  getPlanAvailability,
  getVcsAvailability,
  getServerVersionAvailability,
}
