'use strict'

const { SCOPED_COMPONENTS, getPlatforms, getVcsItems, getPlanBadge } = require('./lib/page-availability')
const { BASELINE_ATTRIBUTE, isGuidesServerBuild } = require('./lib/guides-server')

/**
 * Antora extension that exposes structured page availability data to the UI.
 *
 * After conversion it writes these keys into page.asciidoc.attributes, which
 * the UI model exposes without the `page-` prefix:
 *
 *   page.attributes.availability-platforms  array of { key, label }, e.g.
 *                                           [{ key: 'cloud', label: 'Cloud' },
 *                                            { key: 'server', label: 'Server 4.9' }]
 *   page.attributes.availability-vcs        { isAll, items: [{ key, label }] }
 *                                           (Cloud build, guides and reference only)
 *   page.attributes.availability-plan       plan badge text (Cloud build only)
 *   page.attributes.availability-plan-url   site-relative URL of the plans
 *                                           overview page, set with the plan
 *
 * A key is omitted when it has no value. The guides Server build gets
 * platforms only. Labels and rules live in lib/page-availability.js.
 */
module.exports.register = function register() {
  this.on('documentsConverted', ({ contentCatalog }) => {
    const pages = contentCatalog.findBy({ family: 'page' })

    // The Server baseline is set on the Server build's pages only, so find it
    // there and use it for every build.
    let baseline
    for (const page of pages) {
      const value = page.asciidoc && page.asciidoc.attributes && page.asciidoc.attributes[BASELINE_ATTRIBUTE]
      if (value) {
        baseline = value
        break
      }
    }

    // The plan badge links to the plans overview page (Cloud guides).
    const planOverview = contentCatalog.getById({
      component: 'guides',
      version: '',
      module: 'plans-pricing',
      family: 'page',
      relative: 'plan-overview.adoc',
    })
    const planUrl = planOverview && planOverview.pub && planOverview.pub.url
    if (!planUrl) console.warn('Plans overview page not found, so plan badges will not link to it')

    pages.forEach((page) => {
      if (!page.asciidoc) return
      const attrs = page.asciidoc.attributes || (page.asciidoc.attributes = {})
      const { component, version } = page.src
      const file = `${page.src.component}:${page.src.relative}`
      const logWarning = (msg) => console.warn(`${msg} (${file})`)
      const serverBuild = isGuidesServerBuild(component, version)

      const platforms = getPlatforms(attrs['page-platform'], attrs['page-server-min-version'], baseline)
      if (platforms.length > 0) attrs['page-availability-platforms'] = platforms
      if (serverBuild) return

      if (SCOPED_COMPONENTS.includes(component)) {
        const vcs = getVcsItems(attrs['page-vcs'], logWarning)
        if (vcs) attrs['page-availability-vcs'] = vcs
      }
      const plan = getPlanBadge(attrs['page-plan'])
      if (plan) {
        attrs['page-availability-plan'] = plan
        if (planUrl) attrs['page-availability-plan-url'] = planUrl
      }
    })
  })
}
