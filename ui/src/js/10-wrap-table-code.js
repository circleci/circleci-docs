// Let long identifiers in table cells wrap at natural break points.
//
// Inline code in tables does not wrap (see .tableblock code in doc.css), so a
// long name such as pipeline.trigger_parameters.github_app.pull_request_head_sha
// sets the width of its whole column. For code with no spaces that contains
// "." or "/", this inserts a <wbr> after each separator and lets the code
// wrap. The browser then breaks only after a separator, and only when the column
// is too narrow. Underscores are not break points, so names such as
// CIRCLE_PULL_REQUEST stay whole. Commands and other code with spaces keep the
// nowrap rule.
//
// This runs before 11-datatables.js, so the datatables copy the updated cells.
;(function () {
  'use strict'

  const SEPARATOR = /[./]/

  function wrapIdentifiers () {
    document.querySelectorAll('.doc .tableblock code:not(.hljs)').forEach((code) => {
      if (code.children.length) return
      const text = code.textContent
      if (/\s/.test(text) || !SEPARATOR.test(text.slice(1, -1))) return

      const fragment = document.createDocumentFragment()
      let start = 0
      for (let i = 1; i < text.length - 1; i++) {
        if (SEPARATOR.test(text[i])) {
          fragment.appendChild(document.createTextNode(text.slice(start, i + 1)))
          fragment.appendChild(document.createElement('wbr'))
          start = i + 1
        }
      }
      fragment.appendChild(document.createTextNode(text.slice(start)))
      code.textContent = ''
      code.appendChild(fragment)
      code.classList.add('wrap-identifier')
    })
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', wrapIdentifiers)
  } else {
    wrapIdentifiers()
  }
})()
