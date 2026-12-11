// Swaps a YouTube placeholder for the iframe in its <template> when play is selected (WBCT-1564).
;(function () {
  'use strict'

  function activate (facade) {
    var template = facade.querySelector('template')
    if (!template) return
    var iframe = template.content.querySelector('iframe').cloneNode(true)
    iframe.className = 'video-facade-iframe'
    facade.replaceWith(iframe)
    iframe.focus()
  }

  document.addEventListener('click', function (event) {
    var button = event.target.closest('[data-yt-facade] [data-yt-play]')
    if (!button) return
    event.preventDefault()
    activate(button.closest('[data-yt-facade]'))
  })
})()
