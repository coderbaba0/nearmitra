'use strict';
// Small event/ownership double for deterministic component contracts only.
// Real browser focus, semantics, CSS and accessibility require separate checks.
class Element extends EventTarget {
  constructor(document,tag){
    super();this.ownerDocument=document;this.tagName=tag.toUpperCase();this.nodeType=1;this.children=[];this.parentNode=null;this._text='';this._attributes=new Map();this.className='';this.dataset={};this.hidden=false;this.disabled=false;this.inert=false;this.open=false;this.value='';this.id='';this.style={};this._tabIndex=undefined;
    this.classList={add:(...values)=>{this.className=Array.from(new Set((this.className+' '+values.join(' ')).split(/\s+/).filter(Boolean))).join(' ');},contains:value=>this.className.split(/\s+/).includes(value),remove:(...values)=>{this.className=this.className.split(/\s+/).filter(value=>!values.includes(value)).join(' ');}};
  }
  get parentElement(){return this.parentNode;}
  get nextSibling(){if(!this.parentNode)return null;return this.parentNode.children[this.parentNode.children.indexOf(this)+1]||null;}
  get isConnected(){let node=this;while(node){if(node===this.ownerDocument.documentElement)return true;node=node.parentNode;}return false;}
  get textContent(){return this._text+this.children.map(child=>child.textContent).join('');}
  set textContent(value){for(const child of this.children)child.parentNode=null;this.children=[];this._text=String(value);}
  get tabIndex(){return this._tabIndex??(['BUTTON','INPUT','SELECT','TEXTAREA','A'].includes(this.tagName)?0:-1);}
  set tabIndex(value){this._tabIndex=Number(value);}
  append(...nodes){for(const value of nodes){const node=typeof value==='object'?value:this.ownerDocument.createTextNode(String(value));node.remove();node.parentNode=this;this.children.push(node);}}
  prepend(...nodes){for(const node of [...nodes].reverse()){node.remove();node.parentNode=this;this.children.unshift(node);}}
  insertBefore(node,reference){if(reference.parentNode!==this)throw Error('Reference is not a child');node.remove();const index=this.children.indexOf(reference);node.parentNode=this;this.children.splice(index,0,node);return node;}
  remove(){if(this.parentNode){const children=this.parentNode.children,index=children.indexOf(this);if(index>=0)children.splice(index,1);this.parentNode=null;}}
  replaceChildren(...nodes){this.textContent='';this.append(...nodes);}
  setAttribute(name,value){this._attributes.set(name,String(value));if(name==='id')this.id=String(value);if(name==='tabindex')this.tabIndex=value;}
  getAttribute(name){return this._attributes.get(name)??null;}
  removeAttribute(name){this._attributes.delete(name);}
  hasAttribute(name){return this._attributes.has(name);}
  contains(node){return node===this||this.children.some(child=>child.contains(node));}
  focus(){if(this.isConnected&&!this.disabled)this.ownerDocument.activeElement=this;}
  getClientRects(){for(let node=this;node;node=node.parentNode)if(node.hidden)return [];return this.isConnected?[{}]:[];}
  matches(selector){if(selector.startsWith('.'))return this.classList.contains(selector.slice(1));if(selector==='[tabindex]')return this._tabIndex!==undefined;if(selector==='a[href]')return this.tagName==='A'&&this.hasAttribute('href');return this.tagName.toLowerCase()===selector.toLowerCase();}
  querySelectorAll(selector){const selectors=selector.split(',').map(value=>value.trim()),matches=[];function visit(node){for(const child of node.children){if(selectors.some(value=>child.matches(value)))matches.push(child);visit(child);}}visit(this);return matches;}
  querySelector(selector){return this.querySelectorAll(selector)[0]||null;}
  showModal(){if(!this.isConnected)throw Error('Detached dialog');this.open=true;}
  close(){this.open=false;this.dispatchEvent(new Event('close'));}
}
function document(){
  const document={createElement(tag){return new Element(document,tag);},createElementNS(namespace,tag){return new Element(document,tag);},createTextNode(value){const node=new Element(document,'#text');node.nodeType=3;node.textContent=value;return node;}};
  const events=new EventTarget();for(const method of ['addEventListener','removeEventListener','dispatchEvent'])document[method]=events[method].bind(events);
  document.documentElement=new Element(document,'html');document.body=new Element(document,'body');document.documentElement.append(document.body);document.activeElement=document.body;return document;
}
function event(type,properties={}){const event=new Event(type,{cancelable:true});for(const [key,value]of Object.entries(properties))Object.defineProperty(event,key,{value});return event;}
module.exports={document,event};
