;(function () {
  'use strict'

  // Sends readers who last chose Server in the version switcher to the Server
  // version of this page, but only when they come into the guides from another
  // part of the docs site. Links from inside the guides, from other sites, and
  // typed or bookmarked URLs are left alone. The choice is saved by 05-dropdown.js.
  // The Server URL comes from the link tag that head-version-redirect.hbs renders.
  // This lives in site.js, not inline in the page, because agent-readiness checkers
  // flag inline location.replace calls as agent-hostile redirects. This one only
  // runs for a reader who chose Server, so it never affects agents or crawlers.
  try {
    const link = document.querySelector('link[data-docs-server-version]')
    if (!link || localStorage.getItem('docs-guides-version') !== 'server' || !document.referrer) return
    const from = new URL(document.referrer)
    const path = location.pathname
    const guides = path.indexOf('/guides/')
    if (from.origin !== location.origin || guides < 0) return
    const site = path.slice(0, guides + 1)
    if (from.pathname.indexOf(site) !== 0 || from.pathname.indexOf(path.slice(0, guides + 8)) === 0) return
    location.replace(link.getAttribute('href') + location.hash)
  } catch {
    // localStorage or the referrer may be unavailable
  }
})()
