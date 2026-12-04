;(function () {
  'use strict'

  var MARGIN = 8

  // A help button inside [data-help-tooltip] describes itself with the
  // tooltip named by its aria-describedby. The tooltip opens on hover and
  // focus, and closes on Escape, mouseleave and blur. A tap toggles it on
  // touch screens.
  document.querySelectorAll('[data-help-tooltip]').forEach(function (wrap) {
    var button = wrap.querySelector('button')
    var tip = document.getElementById(button.getAttribute('aria-describedby'))

    function open () {
      // Measure unshifted, then nudge the box back inside the viewport.
      tip.style.removeProperty('--availability-shift')
      var rect = tip.getBoundingClientRect()
      var max = document.documentElement.clientWidth - MARGIN
      var shift = 0
      if (rect.left < MARGIN) shift = MARGIN - rect.left
      else if (rect.right > max) shift = max - rect.right
      tip.style.setProperty('--availability-shift', shift + 'px')
      wrap.classList.add('is-open')
    }

    function close () {
      wrap.classList.remove('is-open')
    }

    wrap.addEventListener('mouseenter', open)
    wrap.addEventListener('mouseleave', close)
    button.addEventListener('focus', open)
    button.addEventListener('blur', close)
    button.addEventListener('click', function () {
      if (wrap.classList.contains('is-open')) close()
      else open()
    })
    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape') close()
    })
  })
})()
