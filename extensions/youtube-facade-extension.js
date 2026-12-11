'use strict'

/**
 * Replaces each YouTube iframe with a click-to-play placeholder that holds the
 * iframe in a <template>, so nothing loads from YouTube before a click (WBCT-1564).
 *
 * Runs on pagesComposed, after the markdown export, so exported markdown keeps the
 * plain video reference. Rewriting the final HTML covers video::ID[youtube] and raw
 * iframes alike.
 *
 * Posters: ui/src/img/video-posters/<id>.jpg (1280x720). Add one when adding a video;
 * without it the placeholder uses default.svg.
 */

const fs = require('fs')
const path = require('path')

const IFRAME = /<iframe\b[^>]*\bsrc=(["'])(?:https?:)?\/\/(?:www\.)?youtube(?:-nocookie)?\.com\/embed\/([\w-]{11})([^"']*)\1[^>]*>\s*<\/iframe>/gi
const TEMPLATE = /<template\b[\s\S]*?<\/template>/gi
const LEFTOVER = /<iframe\b[^>]*youtube(?:-nocookie)?\.com\/embed\//gi
// Asciidoctor puts a block title just before the iframe: <div class="title">…</div><div class="content">
const BLOCK_TITLE = /<div class="title">([\s\S]*?)<\/div>\s*<div class="content">\s*$/
const POSTER_DIR = path.join(__dirname, '..', 'ui', 'src', 'img', 'video-posters')

const escapeAttr = (s) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const stripTags = (s) => s.replace(/<[^>]*>/g, '').replace(/\s+/g, ' ').trim()

function buildFacade ({ id, title, query, uiRoot, hasPoster }) {
  const params = new URLSearchParams(query.replace(/^\?/, ''))
  params.set('autoplay', '1')
  const src = `https://www.youtube-nocookie.com/embed/${id}?${params.toString()}`
  const poster = `${uiRoot}/img/video-posters/${hasPoster ? `${id}.jpg` : 'default.svg'}`
  const label = escapeAttr(`Play video: ${title}`)
  const iframeTitle = escapeAttr(title)
  return [
    '<div class="video-facade" data-yt-facade>',
    `<button type="button" class="video-facade-play" data-yt-play aria-label="${label}">`,
    `<img src="${poster}" alt="" loading="lazy">`,
    '<svg width="68" height="48" viewBox="0 0 68 48" aria-hidden="true"><rect width="68" height="48" rx="12" fill="#161616" fill-opacity="0.8"></rect><path d="M27 14v20l18-10z" fill="#fff"></path></svg>',
    '</button>',
    '<p class="video-facade-notice">',
    '<span>Playing this video loads it from YouTube, which may set cookies. <a href="https://circleci.com/legal/privacy/" target="_blank" rel="noopener noreferrer">Privacy policy</a></span>',
    `<a href="https://www.youtube.com/watch?v=${id}" target="_blank" rel="noopener noreferrer">Watch on YouTube</a>`,
    '</p>',
    `<template><iframe data-yt-iframe src="${src}" title="${iframeTitle}" allow="autoplay; encrypted-media; picture-in-picture" allowfullscreen></iframe></template>`,
    '</div>',
  ].join('')
}

function rewrite (html, uiRoot, posters) {
  // Leave anything already inside a <template> alone
  const held = []
  const masked = html.replace(TEMPLATE, (m) => `\u0000T${held.push(m) - 1}\u0000`)
  let count = 0
  const out = masked.replace(IFRAME, (tag, _q, id, query, offset, whole) => {
    const before = whole.slice(Math.max(0, offset - 500), offset)
    const blockTitle = before.match(BLOCK_TITLE)
    const attrTitle = tag.match(/\btitle=(["'])(.*?)\1/i)
    const title = (blockTitle && stripTags(blockTitle[1])) || (attrTitle && attrTitle[2]) || 'YouTube video'
    count++
    return buildFacade({ id, title, query, uiRoot, hasPoster: posters.has(id) })
  })
  return { html: out.replace(/\u0000T(\d+)\u0000/g, (_, i) => held[i]), count }
}

module.exports.register = function () {
  this.on('pagesComposed', ({ playbook, contentCatalog }) => {
    const logger = this.getLogger('youtube-facade-extension')
    const uiOutputDir = (playbook.ui && playbook.ui.outputDir) || '_'
    const posters = new Set(
      (fs.existsSync(POSTER_DIR) ? fs.readdirSync(POSTER_DIR) : []).filter((f) => f.endsWith('.jpg')).map((f) => f.slice(0, -4))
    )
    let total = 0
    contentCatalog.getPages((page) => page.out && page.contents).forEach((page) => {
      const html = page.contents.toString()
      if (!/youtube(?:-nocookie)?\.com\/embed\//i.test(html)) return
      // Relative to the page, as Antora links UI assets, so previews served outside /docs/ work
      const uiRoot = path.posix.relative(path.posix.dirname(page.out.path), uiOutputDir) || '.'
      const result = rewrite(html, uiRoot, posters)
      if (result.count) {
        page.contents = Buffer.from(result.html)
        total += result.count
      }
      // An embed the pattern didn't match would load YouTube before any click
      const missed = (result.html.replace(TEMPLATE, '').match(LEFTOVER) || []).length
      if (missed) {
        logger.warn(`${page.src.relative}: ${missed} YouTube iframe(s) not replaced; they load before consent`)
      }
    })
    logger.info(`Replaced ${total} YouTube embed(s) with click-to-play placeholders`)
  })
}
