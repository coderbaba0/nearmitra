(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../components/primitives.js'));else root.NearMitraUIMetric=factory(root.NearMitraUIComponents);})(globalThis,C=>{
  'use strict';
  const definition=Object.freeze({
    type:'nearmitra.metric',version:1,allowedActions:[],
    validateConfig(config){return Object.keys(config).every(k=>k==='precision')&&(config.precision===undefined||Number.isInteger(config.precision)&&config.precision>=0&&config.precision<=6);},
    render(document,widget){
      const node=C.card(document,widget.title),value=C.element(document,'p','nm-metric-value'),source=C.element(document,'p','nm-description'),error=C.element(document,'p','nm-description');let state=C.status(document,'empty');node.append(value,state,source,error);
      return {node,update(snapshot){
        const number=snapshot?.fields?.[widget.binding?.field];
        value.textContent=typeof number==='number'&&Number.isFinite(number)?number.toFixed(widget.config?.precision??1)+(snapshot.unit?' '+String(snapshot.unit).slice(0,32):''):'—';
        const actual=C.status(document,snapshot?.state||'empty',snapshot?.simulated?'SIMULATED · '+(snapshot.state||'empty'):(snapshot?.state||'empty'));state.replaceWith(actual);state=actual;
        source.textContent=snapshot?.observedAt?'Source time: '+String(snapshot.observedAt).slice(0,64):'No saved source observation.';
        error.textContent=snapshot?.lastError?String(snapshot.lastError).slice(0,512):'';
      }};
    }
  });
  return {definition};
});
