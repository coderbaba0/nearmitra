(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUIMarkdown=factory();})(globalThis,()=>{
  'use strict';
  // A deliberately small Markdown vocabulary for untrusted model text. It is
  // not an HTML parser: tags, attributes, scripts and embedded resources never
  // come from the response. Rendering owns no event, network or storage action.
  const LIMITS=Object.freeze({bytes:262144,lines:4096,lineLength:16384,nodes:4096,depth:8,work:2097152,tableColumns:16,tableRows:128,url:2048});
  class RenderLimit extends Error{}
  const encode=new TextEncoder();
  const punctuation=/[\\`*_{}\[\]()#+.!>~|\-]/;
  function boundedText(value){
    if(typeof value!=='string')return {text:'',truncated:false};
    const candidate=value.slice(0,LIMITS.bytes);let text=candidate,truncated=value.length>candidate.length;
    if(encode.encode(candidate).length>LIMITS.bytes){let size=0;const parts=[];for(const point of candidate){const width=encode.encode(point).length;if(size+width>LIMITS.bytes){truncated=true;break;}parts.push(point);size+=width;}text=parts.join('');}
    // Normalizing line endings does not interpret entities or HTML.
    return {text:text.replace(/\r\n?/g,'\n').replace(/\u0000/g,'\ufffd'),truncated};
  }
  function safeURL(value){
    if(typeof value!=='string'||value.length>LIMITS.url||!/^https?:\/\//i.test(value)||/[\u0000-\u0020\u007f\u202a-\u202e\u2066-\u2069]/.test(value))return null;
    try{const url=new URL(value);return ['http:','https:'].includes(url.protocol)&&!!url.hostname&&!url.username&&!url.password?url.href:null;}catch(_){return null;}
  }
  function indent(line){let width=0,index=0;for(;index<line.length;index++){if(line[index]===' ')width++;else if(line[index]==='\t')width+=4;else break;}return {width,index};}
  function unindent(line,width){let current=0,index=0;while(index<line.length&&current<width){if(line[index]===' ')current++;else if(line[index]==='\t')current+=4;else break;index++;}return line.slice(index);}
  const listMatch=line=>/^([ \t]*)([-+*]|[0-9]{1,9}[.)])([ \t]+)(.*)$/.exec(line);
  const fenceMatch=line=>/^ {0,3}(`{3,}|~{3,})([^\n]*)$/.exec(line);
  const rule=line=>/^ {0,3}(?:(?:\*[ \t]*){3,}|(?:-[ \t]*){3,}|(?:_[ \t]*){3,})$/.test(line);
  const quote=line=>/^ {0,3}>[ \t]?/.test(line);
  function render(document,value){
    if(typeof document?.createElement!=='function'||typeof document?.createTextNode!=='function')throw TypeError('A DOM document is required');
    const input=boundedText(value),root=document.createElement('div');root.className='nm-markdown';let nodes=1,work=0;
    function spend(amount=1){work+=amount;if(work>LIMITS.work)throw new RenderLimit();}
    function element(tag,className){if(++nodes>LIMITS.nodes)throw new RenderLimit();const node=document.createElement(tag);if(className)node.className=className;return node;}
    function text(parent,value){if(!value)return;if(++nodes>LIMITS.nodes)throw new RenderLimit();parent.append(document.createTextNode(value));}
    function find(source,marker,start){const index=source.indexOf(marker,start);spend((index<0?source.length:index+marker.length)-start);return index;}
    function closing(source,marker,start){let index=start;while(index<source.length){index=find(source,marker,index);if(index<0)return -1;let slashes=0;for(let p=index-1;p>=0&&source[p]==='\\';p--)slashes++;if(slashes%2===0)return index;index+=marker.length;}return -1;}
    function linkEnd(source,start){let depth=1;for(let p=start;p<source.length;p++){spend();if(source[p]==='\n')return -1;if(source[p]==='\\'){p++;continue;}if(source[p]==='('){depth++;if(depth>4)return -1;}if(source[p]===')'&&!--depth)return p;}return -1;}
    function inline(parent,source,depth=0,allowLinks=true){
      if(depth>LIMITS.depth)throw new RenderLimit();let plain='';const flush=()=>{text(parent,plain);plain='';};
      for(let p=0;p<source.length;){spend();const char=source[p];
        if(char==='\\'&&punctuation.test(source[p+1]||'')){plain+=source[p+1];p+=2;continue;}
        if(char==='\n'){if(plain.endsWith('  ')){plain=plain.slice(0,-2);flush();parent.append(element('br'));}else plain+=' ';p++;continue;}
        if(char==='`'){
          let size=1;while(source[p+size]==='`'){size++;spend();}const marker='`'.repeat(size),end=closing(source,marker,p+size);
          if(end>=0){flush();const code=element('code');let value=source.slice(p+size,end).replace(/\n/g,' ');if(value.startsWith(' ')&&value.endsWith(' ')&&value.trim())value=value.slice(1,-1);code.textContent=value;parent.append(code);p=end+size;continue;}
          plain+=marker;p+=size;continue;
        }
        if((char==='['||char==='!'&&source[p+1]==='[')&&allowLinks){
          const image=char==='!',labelStart=p+(image?2:1),labelEnd=closing(source,']',labelStart);
          if(labelEnd>=0&&source[labelEnd+1]==='('){const end=linkEnd(source,labelEnd+2);if(end>=0){
            const raw=source.slice(labelEnd+2,end).trim(),match=/^(?:<([^<>]*)>|([^\s]+?))(?:[ \t]+(?:"([^"\n]*)"|'([^'\n]*)'))?$/.exec(raw),url=match?safeURL(match[1]||match[2]):null,label=source.slice(labelStart,labelEnd);
            if(image){flush();const alt=element('span','nm-markdown-image-alt');text(alt,'[Image: ');inline(alt,label,depth+1,false);text(alt,']');parent.append(alt);p=end+1;continue;}
            if(url){flush();const anchor=element('a');anchor.setAttribute('href',url);anchor.setAttribute('target','_blank');anchor.setAttribute('rel','noopener noreferrer nofollow');anchor.setAttribute('referrerpolicy','no-referrer');if(match[3]||match[4])anchor.setAttribute('title',(match[3]||match[4]).slice(0,256));inline(anchor,label,depth+1,false);parent.append(anchor);p=end+1;continue;}
          }}
        }
        if(char==='<'&&allowLinks&&/^https?:\/\//i.test(source.slice(p+1,p+9))){const end=closing(source,'>',p+1);if(end>=0){const label=source.slice(p+1,end),url=safeURL(label);if(url){flush();const anchor=element('a');anchor.setAttribute('href',url);anchor.setAttribute('target','_blank');anchor.setAttribute('rel','noopener noreferrer nofollow');anchor.setAttribute('referrerpolicy','no-referrer');text(anchor,label);parent.append(anchor);p=end+1;continue;}}}
        const marker=source.startsWith('**',p)?'**':source.startsWith('__',p)?'__':source.startsWith('~~',p)?'~~':char==='*'||char==='_'?char:null;
        if(marker){const end=closing(source,marker,p+marker.length),inside=end>=0?source.slice(p+marker.length,end):'';const wordUnderscore=marker[0]==='_'&&/[\p{L}\p{N}]/u.test(source[p-1]||'')&&/[\p{L}\p{N}]/u.test(source[p+marker.length]||'');if(inside&&/\S/.test(inside)&&!/^\s|\s$/.test(inside)&&!wordUnderscore){flush();const node=element(marker==='~~'?'del':marker.length===2?'strong':'em');inline(node,inside,depth+1,allowLinks);parent.append(node);p=end+marker.length;continue;}}
        plain+=char;p++;
      }flush();
    }
    function cells(line){
      let source=line.trim();if(source.startsWith('|'))source=source.slice(1);if(source.endsWith('|')&&!source.endsWith('\\|'))source=source.slice(0,-1);const result=[];let part='',ticks=0;
      for(let p=0;p<source.length;p++){spend();const char=source[p];if(char==='\\'&&p+1<source.length){part+=char+source[++p];continue;}if(char==='`'){let n=1;while(source[p+n]==='`')n++;ticks=ticks===n?0:ticks||n;part+='`'.repeat(n);p+=n-1;continue;}if(char==='|'&&!ticks){result.push(part.trim());part='';}else part+=char;}result.push(part.trim());if(result.length>LIMITS.tableColumns)throw new RenderLimit();return result;
    }
    function tableDelimiter(line){if(!line.includes('|'))return null;const values=cells(line);return values.length&&values.every(cell=>/^:?-{3,}:?$/.test(cell))?values.map(cell=>cell.startsWith(':')&&cell.endsWith(':')?'center':cell.endsWith(':')?'right':'left'):null;}
    const startsBlock=(lines,index)=>{const line=lines[index];return !line.trim()||/^ {0,3}#{1,6}[ \t]+/.test(line)||!!fenceMatch(line)||rule(line)||quote(line)||!!listMatch(line)||index+1<lines.length&&!!tableDelimiter(lines[index+1]);};
    function blocks(parent,lines,depth=0){
      if(depth>LIMITS.depth)throw new RenderLimit();for(let p=0;p<lines.length;){spend(lines[p].length+1);const line=lines[p];if(!line.trim()){p++;continue;}
        const fence=fenceMatch(line);if(fence){const marker=fence[1],content=[];let closed=false;p++;for(;p<lines.length;p++){const end=new RegExp('^ {0,3}'+(marker[0]==='`'?'`':'~')+'{'+marker.length+',}[ \\t]*$');if(end.test(lines[p])){closed=true;p++;break;}content.push(lines[p]);spend(lines[p].length+1);}const frame=element('div','nm-markdown-code'),language=fence[2].trim();if(/^[a-z0-9_+#.-]{1,32}$/i.test(language)){const label=element('span','nm-markdown-language');label.textContent=language;frame.append(label);}const pre=element('pre'),code=element('code');code.textContent=content.join('\n')+(closed&&content.length?'\n':'');pre.tabIndex=0;pre.append(code);frame.append(pre);parent.append(frame);continue;}
        const heading=/^ {0,3}(#{1,6})[ \t]+(.*?)(?:[ \t]+#+[ \t]*)?$/.exec(line);if(heading){const node=element('h'+heading[1].length);inline(node,heading[2]);parent.append(node);p++;continue;}
        if(p+1<lines.length&&/^ {0,3}(?:=+|-+)[ \t]*$/.test(lines[p+1])&&line.trim()){const node=element(lines[p+1].trim()[0]==='='?'h1':'h2');inline(node,line.trim());parent.append(node);p+=2;continue;}
        if(rule(line)){parent.append(element('hr'));p++;continue;}
        if(quote(line)){const quoted=[];while(p<lines.length&&quote(lines[p]))quoted.push(lines[p++].replace(/^ {0,3}>[ \t]?/,''));const node=element('blockquote');blocks(node,quoted,depth+1);parent.append(node);continue;}
        const first=listMatch(line);if(first){const base=indent(first[1]).width,ordered=/^[0-9]/.test(first[2]),node=element(ordered?'ol':'ul');if(ordered&&parseInt(first[2],10)!==1)node.setAttribute('start',String(parseInt(first[2],10)));let count=0;
          while(p<lines.length){const match=listMatch(lines[p]);if(!match||indent(match[1]).width!==base||/^[0-9]/.test(match[2])!==ordered)break;if(++count>LIMITS.nodes)throw new RenderLimit();const item=element('li'),content=[match[4]];p++;
            while(p<lines.length){const candidate=lines[p],next=listMatch(candidate),width=indent(candidate).width;if(next&&indent(next[1]).width<=base)break;if(candidate.trim()&&width<=base&&startsBlock(lines,p))break;if(!candidate.trim()){if(p+1>=lines.length||lines[p+1].trim()&&indent(lines[p+1]).width<=base&&!listMatch(lines[p+1])){p++;break;}content.push('');p++;continue;}content.push(unindent(candidate,base+2));p++;}
            blocks(item,content,depth+1);node.append(item);
          }parent.append(node);continue;
        }
        const alignment=p+1<lines.length?tableDelimiter(lines[p+1]):null;if(alignment&&line.includes('|')){const header=cells(line);if(header.length!==alignment.length)throw new RenderLimit();const wrap=element('div','nm-markdown-table'),table=element('table'),thead=element('thead'),head=element('tr'),body=element('tbody');for(let i=0;i<header.length;i++){const cell=element('th');cell.setAttribute('scope','col');cell.style.textAlign=alignment[i];inline(cell,header[i]);head.append(cell);}thead.append(head);table.append(thead,body);p+=2;let rows=0;while(p<lines.length&&lines[p].trim()&&lines[p].includes('|')){if(++rows>LIMITS.tableRows)throw new RenderLimit();const values=cells(lines[p++]);if(values.length!==header.length)throw new RenderLimit();const row=element('tr');for(let i=0;i<header.length;i++){const cell=element('td');cell.style.textAlign=alignment[i];inline(cell,values[i]);row.append(cell);}body.append(row);}wrap.tabIndex=0;wrap.setAttribute('role','region');wrap.setAttribute('aria-label','Response table');wrap.append(table);parent.append(wrap);continue;}
        const paragraph=[line];p++;while(p<lines.length&&!startsBlock(lines,p)){paragraph.push(lines[p++]);}const node=element('p');inline(node,paragraph.join('\n'));parent.append(node);
      }
    }
    function fallback(reason){root.replaceChildren();root.dataset.markdown='plain';if(reason){const notice=document.createElement('p');notice.className='nm-markdown-limit';notice.textContent=reason;root.append(notice);}const plain=document.createElement('pre');plain.className='nm-markdown-plain';plain.textContent=input.text;root.append(plain);}
    const lines=input.text.split('\n');try{if(lines.length>LIMITS.lines||lines.some(line=>line.length>LIMITS.lineLength))throw new RenderLimit();blocks(root,lines);root.dataset.markdown='formatted';}catch(error){if(!(error instanceof RenderLimit))throw error;fallback('Showing plain text because this response exceeds the formatting complexity limit.');}
    if(input.truncated){root.dataset.markdown='truncated';const notice=document.createElement('p');notice.className='nm-markdown-limit';notice.textContent='Response display is limited to 256 KiB. Additional text is not shown.';root.prepend(notice);}return root;
  }
  return Object.freeze({LIMITS,render});
});
