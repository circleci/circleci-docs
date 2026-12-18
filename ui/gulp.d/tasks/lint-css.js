'use strict'

const stylelint = require('stylelint')

module.exports = (files) => async () => {
  const globs = [].concat(files)
  const { report, errored } = await stylelint.lint({ files: globs, formatter: 'string' })
  if (report) console.log(report)
  if (errored) throw new Error('CSS lint failed')
}
