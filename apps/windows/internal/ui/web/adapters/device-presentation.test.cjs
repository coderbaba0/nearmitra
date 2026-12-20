'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),P=require('./device-presentation.js'),I=require('../assets/icons/registry.js');
test('Home and Chat avatar metadata accepts actual emoji and keeps text, markup and URLs out',()=>{
 for(const value of ['💎','💻','🎯','👩🏽‍💻','🇮🇳'])assert.equal(P.avatar(value),value);
 for(const value of ['',null,undefined,{},'A','https://invalid/avatar.png','<img src=x>','💎\u202e','💎'.repeat(17)])assert.equal(P.avatar(value),null);
});
test('shared device glyphs preserve platform and reported-type distinctions with a closed icon vocabulary',()=>{
 for(const [platform,type,glyph]of [['Android','','phone'],['iOS','','phone'],['Windows 11','','laptop'],['Linux','','laptop'],['macOS','','laptop'],['Nearby','tablet','phone'],['LAN','router','network'],['','camera','camera'],['','printer','document'],['','server','devices']]){assert.equal(P.deviceIcon(platform,type),glyph);assert.ok(I.names.includes(glyph));}
 assert.equal(P.deviceIcon('unknown','','globe'),'globe');assert.equal(P.deviceIcon('',null,'https://bad.example/icon.svg'),'devices');assert.equal(P.deviceIcon(undefined,{}),'devices');
});
test('metadata helpers are passive, immutable and do not coerce object-controlled values',()=>{
 const poison={toString(){throw Error('Must remain inert');}};assert.equal(P.avatar(poison),null);assert.equal(P.deviceIcon(poison,poison),'devices');assert.equal(Object.isFrozen(P),true);assert.throws(()=>{P.avatar=()=>true;},TypeError);
});
