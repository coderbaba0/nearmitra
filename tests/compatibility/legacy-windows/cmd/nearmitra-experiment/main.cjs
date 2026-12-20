#!/usr/bin/env node
'use strict';
// Compatibility entry forwards to the same canonical implementation.
const entry = require('../../../../../integrations/cli/experiment/main.cjs');
if (require.main === module) process.exitCode = entry.main(process.argv.slice(2));
module.exports = entry;
