'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),{shortVersion,sidebarState}=require('./chrome.js');
test('version label stays short without presenting development pseudoversions as releases',()=>{assert.equal(shortVersion('v1.0.1-0.20261215113433-c972a1d44354+dirty'),'v1.0.1-dev');assert.equal(shortVersion('v2.1.23'),'v2.1.23');assert.equal(shortVersion('dev c972a1d44354+'),'dev c972a1d');assert.equal(shortVersion('v1.0.1-0.20261215113433-c972a1d44354+dirty').includes('...'),false);assert.equal(shortVersion(null),'Version unavailable');});

test('manual sidebar expansion cannot disable automatic collapse on a smaller window',()=>{
 const state=sidebarState(1440);assert.equal(state.resize(1440),false);assert.equal(state.toggle(),true);assert.equal(state.toggle(),false);assert.equal(state.resize(1024),true);assert.equal(state.toggle(),false);assert.equal(state.resize(1024),false);assert.equal(state.resize(1000),true);assert.equal(state.resize(1366),false);assert.equal(state.toggle(),true);assert.equal(state.resize(1400),true);
});
