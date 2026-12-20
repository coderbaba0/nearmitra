(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUITable=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,Scope,text,integer,life,notify}=S;
  const MAX_ROWS=500,MAX_COLUMNS=12;
  function columnsOf(columns){
    if(!Array.isArray(columns)||!columns.length||columns.length>MAX_COLUMNS)throw RangeError('One to 12 columns are required');
    const keys=new Set();return Object.freeze(columns.map(column=>{
      if(!column||typeof column.key!=='string'||!/^[A-Za-z][A-Za-z0-9_-]{0,47}$/.test(column.key)||['constructor','prototype','__proto__'].includes(column.key)||keys.has(column.key))throw TypeError('Unique safe column keys required');
      keys.add(column.key);return Object.freeze({key:column.key,label:text(column.label,128),type:column.type==='number'?'number':'text',sortable:column.sortable!==false});
    }));
  }
  function ownValue(object,key){const descriptor=Object.getOwnPropertyDescriptor(object,key);if(descriptor&&!('value'in descriptor))throw TypeError('Table cells cannot be accessors');return descriptor?.value;}
  function rowsOf(rows,columns){
    if(!Array.isArray(rows)||rows.length>MAX_ROWS)throw RangeError('At most 500 table rows are supported');
    const ids=new Set();return Object.freeze(rows.map((row,index)=>{
      if(!row||typeof row!=='object'||![Object.prototype,null].includes(Object.getPrototypeOf(row)))throw TypeError('Table rows must be plain records');
      const rawId=ownValue(row,'id'),id=text(rawId,128);
      if(!id||!['string','number'].includes(typeof rawId)||typeof rawId==='string'&&rawId.length>128||ids.has(id))throw TypeError('Unique bounded row IDs required');ids.add(id);
      const cells=Object.create(null);
      for(const column of columns){const value=ownValue(row,column.key);
        if(value!==null&&value!==undefined&&!['string','number','boolean'].includes(typeof value))throw TypeError('Only scalar table values are supported');
        cells[column.key]=typeof value==='number'&&!Number.isFinite(value)?null:typeof value==='string'?value.slice(0,512):value??null;
      }
      return Object.freeze({id,index,cells:Object.freeze(cells)});
    }));
  }
  function deriveRows(rows,columns,{filter='',sortKey=null,direction='ascending'}={}){
    const query=text(filter,128).trim().toLowerCase();
    const result=rows.filter(row=>!query||columns.some(column=>text(row.cells[column.key]).toLowerCase().includes(query)));
    const column=columns.find(item=>item.key===sortKey&&item.sortable);
    if(column)result.sort((left,right)=>{
      const a=left.cells[column.key],b=right.cells[column.key];
      const missing=value=>value===null||value===undefined||column.type==='number'&&typeof value!=='number';
      if(missing(a)||missing(b))return missing(a)===missing(b)?left.index-right.index:missing(a)?1:-1;
      const x=column.type==='number'?a:text(a).toLowerCase(),y=column.type==='number'?b:text(b).toLowerCase();
      const difference=x<y?-1:x>y?1:0;return difference?(direction==='descending'?-difference:difference):left.index-right.index;
    });return result;
  }
  function create(document,options={},parentScope){
    const columns=columnsOf(options.columns),pageSize=integer(options.pageSize,10,1,100);
    let rows=rowsOf(options.rows||[],columns),filter='',sortKey=null,direction='ascending',page=1,selectedId=null,pending=false,bodyScope=new Scope();
    const element=C.element(document,'section','nm-data-table'),scope=life(element,parentScope),heading=C.element(document,'div','nm-table-tools');
    const search=C.element(document,'input','nm-input nm-table-search');search.type='search';search.maxLength=128;search.placeholder='Filter these rows';search.setAttribute('aria-label','Filter '+(text(options.label,96)||'table'));
    if(options.searchable!==false)heading.append(search);else search.hidden=true;
    const viewport=C.element(document,'div','nm-table-scroll'),table=C.element(document,'table','nm-table'),caption=C.element(document,'caption','',text(options.label,128)||'Data');
    const thead=C.element(document,'thead'),header=C.element(document,'tr'),tbody=C.element(document,'tbody'),headers=new Map();
    for(const column of columns){const th=C.element(document,'th');th.scope='col';
      if(column.sortable){const button=C.button(document,column.label,scope,()=>{if(!pending)setSort(column.key,sortKey===column.key&&direction==='ascending'?'descending':'ascending');},{icon:'chevron-down'});button.classList.add('nm-sort-button');th.append(button);headers.set(column.key,{th,button});}
      else th.textContent=column.label;header.append(th);
    }
    if(options.selectable){const th=C.element(document,'th','',text(options.selectionLabel,64)||'Selection');th.scope='col';header.append(th);}
    thead.append(header);table.append(caption,thead,tbody);viewport.append(table);
    const pagination=C.element(document,'div','nm-table-pagination'),status=C.element(document,'span','nm-table-status');status.setAttribute('aria-live','polite');
    const previous=C.button(document,'Previous',scope,()=>{if(!pending)setPage(page-1);},{icon:'chevron-left'}),next=C.button(document,'Next',scope,()=>{if(!pending)setPage(page+1);},{icon:'chevron-right'});
    pagination.append(status,previous,next);element.append(heading,viewport,pagination);
    scope.own(()=>bodyScope.dispose());
    scope.listen(search,'input',()=>{if(!pending)setFilter(search.value);});
    function render(focusRowId=null){
      if(scope.closed)return;bodyScope.dispose();bodyScope=new Scope();tbody.replaceChildren();
      const filtered=deriveRows(rows,columns,{filter,sortKey,direction}),pages=Math.max(1,Math.ceil(filtered.length/pageSize));page=Math.min(Math.max(1,page),pages);
      const shown=filtered.slice((page-1)*pageSize,page*pageSize);
      for(const row of shown){const tr=C.element(document,'tr');tr.dataset.rowId=row.id;if(selectedId===row.id)tr.dataset.selected='true';
        for(const column of columns){const value=row.cells[column.key];tr.append(C.element(document,'td',column.type==='number'?'nm-numeric':'',value===null?'—':text(value)));}
        if(options.selectable){const cell=C.element(document,'td'),button=C.button(document,selectedId===row.id?'Selected':'Select',bodyScope,()=>{
          if(scope.closed||pending)return;selectedId=row.id;render(row.id);notify(options.onSelect,row.id);
        });button.setAttribute('aria-label',(selectedId===row.id?'Selected row ':'Select row ')+row.id);button.setAttribute('aria-pressed',selectedId===row.id?'true':'false');button.disabled=pending;cell.append(button);tr.append(cell);tbody.append(tr);if(row.id===focusRowId)button.focus();}else tbody.append(tr);
      }
      if(!shown.length){const tr=C.element(document,'tr'),cell=C.element(document,'td','nm-table-empty',filter?'No rows match this filter.':'No rows available.');cell.colSpan=columns.length+(options.selectable?1:0);tr.append(cell);tbody.append(tr);}
      for(const [key,entry]of headers){entry.th.setAttribute('aria-sort',sortKey===key?direction:'none');entry.button.disabled=pending;entry.button.title='Sort '+columns.find(column=>column.key===key).label+(sortKey===key&&direction==='ascending'?' descending':' ascending');}
      status.textContent=filtered.length?`${(page-1)*pageSize+1}–${Math.min(page*pageSize,filtered.length)} of ${filtered.length} rows · Page ${page} of ${pages}`:'0 rows';
      previous.disabled=pending||page<=1;next.disabled=pending||page>=pages;search.disabled=pending;element.setAttribute('aria-busy',pending?'true':'false');
    }
    function setRows(value){if(scope.closed)return false;const candidate=rowsOf(value,columns);rows=candidate;if(!rows.some(row=>row.id===selectedId))selectedId=null;render();return true;}
    function setFilter(value){if(scope.closed)return false;filter=text(value,128);search.value=filter;page=1;render();return true;}
    function setSort(key,order='ascending'){if(scope.closed||!columns.some(column=>column.key===key&&column.sortable)||!['ascending','descending'].includes(order))return false;sortKey=key;direction=order;page=1;render();return true;}
    function setPage(value){if(scope.closed||!Number.isInteger(value))return false;page=value;render();return true;}
    render();
    return Object.freeze({element,setRows,setFilter,setSort,setPage,setPending(value){if(!scope.closed){pending=!!value;render();}},getState:()=>Object.freeze({page,pageSize,filter,sortKey,direction,selectedId,rowCount:rows.length}),dispose:()=>scope.dispose()});
  }
  return Object.freeze({create,columnsOf,rowsOf,deriveRows,MAX_ROWS,MAX_COLUMNS});
});
