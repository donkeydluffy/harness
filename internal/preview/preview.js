const DETAILS={{.DrawerJSON}};
const ARCH={{.ArchJSON}};
const PRD={{.PRDJSON}};
const TASKS={{.TasksJSON}};
const QUALITY={{.QualityJSON}};
const EVOLUTION={{.EvolutionJSON}};
const EVENTS={{.EventsJSON}};

const esc=s=>String(s||'').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
const trim=(s,n)=>{const a=[...String(s||'')];return a.length<=n?a.join(''):a.slice(0,n-1).join('')+'…';};
const wrapLines=(s,max,lines=2)=>{const a=[...String(s||'')],out=[];for(let i=0;i<a.length&&out.length<lines;i+=max){let c=a.slice(i,i+max).join('');if(out.length===lines-1&&i+max<a.length)c=trim(c,max);out.push(c);}return out.length?out:[''];};
const modById=Object.fromEntries((ARCH.modules||[]).map(m=>[m.id,m]));
const ifById=Object.fromEntries((ARCH.interfaces||[]).map(x=>[x.id,x]));
const taskById=Object.fromEntries((TASKS||[]).map(t=>[t.id,t]));
const prdById=Object.fromEntries((PRD||[]).map(r=>[r.id,r]));
const qualItems=(QUALITY.groups||[]).flatMap(g=>g.items||[]);
const qualById=Object.fromEntries(qualItems.map(q=>[q.id,q]));
const evoByMod=Object.fromEntries((EVOLUTION.modules||[]).map(m=>[m.module,m]));
const evtById=Object.fromEntries((EVENTS.items||[]).map(e=>[e.id,e]));

let activeTab=document.body.dataset.activeTab||'arch';
let c4Level=ARCH.initialLevel||document.body.dataset.c4Level||'l1';
let l3Mode='mod';
let curMod=(ARCH.initialFocus&&modById[ARCH.initialFocus])?ARCH.initialFocus:((ARCH.modules||[]).find(m=>m.state!=='approved')?.id||(ARCH.modules||[])[0]?.id||'');
let l2PinnedMod='';
let curIf=(ARCH.initialFocus&&ifById[ARCH.initialFocus])?ARCH.initialFocus:((ARCH.interfaces||[]).find(x=>x.module===curMod)?.id||(ARCH.interfaces||[])[0]?.id||'');
if(c4Level==='l4'&&ifById[curIf]?.module)curMod=ifById[curIf].module;
let curFlow=(ARCH.initialFocus&&(ARCH.flows||[]).find(f=>f.id===ARCH.initialFocus)?.id)||(ARCH.flows||[])[0]?.id||'';
let curExt=(ARCH.initialFocus&&(ARCH.exts||[]).find(e=>e.id===ARCH.initialFocus)?.id)||(ARCH.exts||[])[0]?.id||'';
if((ARCH.initialFocus||'').startsWith('FLOW-'))l3Mode='flow';
if((ARCH.initialFocus||'').startsWith('EXT-'))l3Mode='ext';
let curTaskMode='active';
let curTask=(TASKS||[]).find(t=>t.state!=='approved')?.id||(TASKS||[])[(TASKS||[]).length-1]?.id||'';
let curPrd=(PRD||[]).find(r=>r.state!=='approved')?.id||(PRD||[])[(PRD||[]).length-1]?.id||'';
const initTarget=document.body.dataset.target||'';
let curQual=(initTarget&&qualById[initTarget])?initTarget:(qualItems.find(q=>q.status==='fail'||q.status==='warn'||q.status==='unbound')?.id||qualItems[0]?.id||'');
let qualFilter='all';
let onlyPending=false,inspOpen=true,evoEnabled=false,evtEnabled=!!((ARCH.initialFocus||'').startsWith('EVT-')&&EVENTS&&EVENTS.enabled);

let zoom=1,panX=0,panY=0,dragging=false,dragSX=0,dragSY=0;
const canvasStage=document.querySelector('section.canvas-stage');
const panVP=document.getElementById('pan-viewport'),panContent=document.getElementById('pan-content');
const dynCanvas=document.getElementById('dyn-canvas'),docStage=document.getElementById('doc-stage');
const docL4=document.getElementById('doc-l4'),docQual=document.getElementById('doc-quality'),docUI=document.getElementById('doc-ui');
const hudTop=document.getElementById('canvas-hud-top'),hudCrumb=document.getElementById('hud-breadcrumb');
const hudL2Legend=document.getElementById('hud-l2-legend'),hudL2Evo=document.getElementById('hud-l2-evo'),hudL2Evt=document.getElementById('hud-l2-evt'),hudL3=document.getElementById('hud-l3-modes'),hudSubSel=document.getElementById('hud-sub-sel');
const hudZoom=document.getElementById('hud-zoom'),hudLegend=document.getElementById('hud-legend');

function applyTransform(noAnim){panContent.classList.toggle('no-anim',!!noAnim);panContent.style.transform=`translate(${panX}px,${panY}px) scale(${zoom})`;document.getElementById('z-val').textContent=Math.round(zoom*100)+'%';}
function fitCanvas(){
  zoom=1;panX=0;panY=0;
  const vis=[...panContent.children].find(c=>!c.classList.contains('hidden')),svg=vis?.querySelector('svg');
  if(svg&&panVP.clientWidth>0){const s=Math.min(1.05,(panVP.clientWidth-36)/(Number(svg.getAttribute('width'))||980),(panVP.clientHeight-96)/(Number(svg.getAttribute('height'))||560));if(s>0.2&&s<1)zoom=Number(s.toFixed(2));}
  applyTransform(false);
}
document.getElementById('z-in').addEventListener('click',()=>{zoom=Math.min(2.2,Number((zoom+0.12).toFixed(2)));applyTransform();});
document.getElementById('z-out').addEventListener('click',()=>{zoom=Math.max(0.2,Number((zoom-0.12).toFixed(2)));applyTransform();});
document.getElementById('z-fit').addEventListener('click',fitCanvas);
panVP.addEventListener('wheel',e=>{e.preventDefault();zoom=Math.max(0.2,Math.min(2.2,Number((zoom+(e.deltaY<0?0.08:-0.08)).toFixed(2))));applyTransform(true);},{passive:false});
panVP.addEventListener('mousedown',e=>{if(e.target.closest('.c4-node,.graph-node,.evo-arc,.evt-arc,button,select'))return;dragging=true;dragSX=e.clientX-panX;dragSY=e.clientY-panY;panVP.classList.add('dragging');});
window.addEventListener('mousemove',e=>{if(!dragging)return;panX=e.clientX-dragSX;panY=e.clientY-dragSY;applyTransform(true);});
window.addEventListener('mouseup',()=>{dragging=false;panVP.classList.remove('dragging');});

function showStageSlot(id){['ssr-l1','ssr-l2','ssr-full','ssr-task-active','ssr-task-all','ssr-prd-full','dyn-canvas'].forEach(k=>document.getElementById(k)?.classList.toggle('hidden',k!==id));}

function inspectEntity(kind,id){
  const kEl=document.getElementById('insp-kicker'),tEl=document.getElementById('drawer-title'),bEl=document.getElementById('insp-badge'),body=document.getElementById('drawer-body');
  if(kind==='system'){
    tEl.textContent=ARCH.projectName||'目标系统';kEl.textContent='C4-1 系统上下文';bEl.innerHTML='';
    body.innerHTML=`<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${(ARCH.modules||[]).length}</div><div class="metric-lbl">模块 MOD</div></div><div class="metric-cell"><div class="metric-val">${(ARCH.interfaces||[]).length}</div><div class="metric-lbl">接口 IF</div></div><div class="metric-cell"><div class="metric-val">${(ARCH.flows||[]).length}</div><div class="metric-lbl">时序 FLOW</div></div></div>`+
      `<div class="insp-block"><h4>系统上下文（C4-1）</h4><p class="insp-prose">${esc(cleanMd(ARCH.c4?.l1||''))}</p></div>`+
      `<div class="insp-block"><h4>架构分层准入标准</h4><div class="insp-list">${(ARCH.layers||[]).map(l=>`<div class="insp-row"><div class="insp-row-head"><span>${esc(l.tierName||l.name)}</span><span class="muted">${(l.modules||[]).length} MOD</span></div><div class="insp-row-sub">${esc(l.standard||l.desc||'')}</div></div>`).join('')}</div></div>`;
    return;
  }
  if(kind==='mod'){
    const m=modById[id];if(!m)return;
    tEl.textContent=`${m.id} ${m.title}`;kEl.textContent=`C4-3 组件${m.core?' · 核心模块':''}`;bEl.innerHTML=stBadgeHTML(m.state);
    const rFlows=(ARCH.flows||[]).filter(f=>(f.stepsText||'').includes(m.id)||(m.interfaces||[]).some(i=>(f.stepsText||'').includes(i)));
    const cleanedNon=(m.nonResp||[]).filter(x=>!/职责范围/.test(x)).map(cleanMd).filter(Boolean);
    const nonList=cleanedNon.length?cleanedNon:(m.nonResp||[]).map(cleanMd);
    body.innerHTML=`<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${m.fanIn}</div><div class="metric-lbl">上游扇入</div></div><div class="metric-cell"><div class="metric-val">${m.fanOut}</div><div class="metric-lbl">下游扇出</div></div><div class="metric-cell"><div class="metric-val">${Number(m.instability||0).toFixed(2)}</div><div class="metric-lbl">不稳定度 I</div></div></div>`+
      `<div class="scope-block scope-in"><span class="scope-label">✓ 职责范围</span>${esc(cleanMd(m.resp||m.desc||'见详细设计'))}</div>`+
      `<div class="scope-block scope-out"><span class="scope-label">✕ 非职责边界</span><ul>${nonList.map(x=>`<li>${esc(x)}</li>`).join('')}</ul></div>`+
      `<div class="insp-block"><h4>对外接口详细说明<span>${(m.interfaces||[]).length}</span></h4>${(m.interfaces||[]).length?'<div class="insp-list">'+(m.interfaces||[]).map(iid=>{const ix=ifById[iid];return`<div class="insp-row insp-if" data-if="${esc(iid)}"><div class="insp-row-head"><span>${esc(iid)} ${esc(ix?.title||'')}</span><span class="insp-row-action">契约 →</span></div><div class="insp-row-sub">${esc(trim(cleanMd(ix?.desc||''),72))}</div></div>`;}).join('')+'</div>':'<span class="muted">无直接导出接口</span>'}</div>`+
      `<div class="insp-block"><h4>依赖下游模块及调用接口<span>${(m.depends||[]).length}</span></h4>${(m.depends||[]).length?'<div class="insp-list">'+(m.depends||[]).map(did=>{const dm=modById[did],calls=(m.depCalls||{})[did]||[];return`<div class="insp-row insp-mod" data-mod="${esc(did)}"><div class="insp-row-head"><span>${esc(did)} ${esc(dm?.title||'')}</span><span class="insp-row-action">聚焦 →</span></div><div class="insp-row-mono">${calls.map(c=>`${esc(c.id)} (${esc(c.reason)})`).join(' · ')||'基础依赖'}</div></div>`;}).join('')+'</div>':'<span class="muted">无下游依赖（基础层）</span>'}</div>`+
      (m.diff&&m.diff.length?`<div class="insp-block"><h4>变更差异</h4>${m.diff.map(l=>`<span class="${l.startsWith('+')?'diff-add':'diff-del'}">${esc(l)}</span>`).join('')}</div>`:'')+
      renderModEventsSection(id)+
      renderModEvolutionSection(id)+
      `<div class="insp-block"><h4>相关场景时序图<span>${rFlows.length}</span></h4>${rFlows.length?'<div class="link-list">'+rFlows.map(f=>`<button type="button" class="inline-link insp-flow" data-flow="${esc(f.id)}"><span>${esc(f.id)} ${esc(f.title)}</span><span>时序 →</span></button>`).join('')+'</div>':'<span class="muted">无</span>'}</div>`;
    body.querySelectorAll('.insp-mod').forEach(el=>el.addEventListener('click',()=>{curMod=el.dataset.mod;c4Level='l3';l3Mode='mod';renderAll();}));
    body.querySelectorAll('.insp-if').forEach(el=>el.addEventListener('click',()=>{curIf=el.dataset.if;c4Level='l4';renderAll();}));
    body.querySelectorAll('.insp-evt').forEach(el=>el.addEventListener('click',()=>inspectEntity('evt',el.dataset.evt)));
    body.querySelectorAll('.insp-flow').forEach(el=>el.addEventListener('click',()=>{curFlow=el.dataset.flow;c4Level='l3';l3Mode='flow';renderAll();}));
    body.querySelectorAll('.insp-coupling').forEach(el=>el.addEventListener('click',()=>inspectEntity('coupling',Number(el.dataset.couplingIdx))));
    return;
  }
  if(kind==='evt'){
    const ev=evtById[id];if(!ev)return;
    tEl.textContent=`${ev.id} ${ev.title}`;kEl.textContent='领域事件 · 异步契约';
    bEl.innerHTML=stBadgeHTML(ev.state)+(ev.breaking?' <span class="badge badge-breaking">Breaking</span>':'');
    body.innerHTML=renderEvtInspector(id);
    body.querySelectorAll('.insp-mod').forEach(el=>el.addEventListener('click',()=>{curMod=el.dataset.mod;c4Level='l3';l3Mode='mod';renderAll();}));
    body.querySelectorAll('.insp-flow').forEach(el=>el.addEventListener('click',()=>{curFlow=el.dataset.flow;c4Level='l3';l3Mode='flow';renderAll();}));
    return;
  }
  if(kind==='coupling'){
    const c=(EVOLUTION.couplings||[])[id];if(!c)return;
    tEl.textContent=`${c.moduleA} ↔ ${c.moduleB}`;kEl.textContent='演进共现耦合';
    bEl.innerHTML=c.implicit?'<span class="badge badge-evo">隐性耦合</span>':c.crossOwner?'<span class="badge badge-q-warn">跨 Owner</span>':'<span class="badge badge-approved">显式共现</span>';
    body.innerHTML=renderCouplingInspector(id);
    body.querySelectorAll('.insp-mod').forEach(el=>el.addEventListener('click',()=>{curMod=el.dataset.mod;c4Level='l3';l3Mode='mod';renderAll();}));
    return;
  }
  if(kind==='task'){
    const t=taskById[id];if(!t)return;
    tEl.textContent=`${t.id} ${t.title}`;kEl.textContent=`任务 · ${t.kind||'feature'} · ${t.status}`;bEl.innerHTML=stBadgeHTML(t.state);
    body.innerHTML=`<div class="insp-block"><h4>覆盖需求</h4><div class="muted">${(t.covers||[]).join(', ')||'无'}</div></div>`+
      `<div class="insp-block"><h4>关联设计</h4><div class="link-list">${(t.design||[]).map(d=>`<button type="button" class="inline-link insp-d" data-id="${esc(d)}"><span>${esc(d)}</span><span>查看 →</span></button>`).join('')||'<span class="muted">无</span>'}</div></div>`+
      (t.diff&&t.diff.length?`<div class="insp-block"><h4>变更差异</h4>${t.diff.map(l=>`<span class="${l.startsWith('+')?'diff-add':'diff-del'}">${esc(l)}</span>`).join('')}</div>`:'');
    body.querySelectorAll('.insp-d').forEach(el=>el.addEventListener('click',()=>{if(modById[el.dataset.id]){activeTab='arch';curMod=el.dataset.id;c4Level='l3';renderAll();}}));
    return;
  }
  if(kind==='prd'){
    const r=prdById[id];if(!r)return;
    tEl.textContent=`${r.id} ${r.title}`;kEl.textContent=`需求定义 · Release ${r.release}`;bEl.innerHTML=stBadgeHTML(r.state);
    const rFlows=(ARCH.flows||[]).filter(f=>(f.covers||[]).includes(r.id));
    body.innerHTML=`<div class="insp-block"><h4>下游受影响元素<span>${(r.downstream||[]).length}</span></h4><div class="muted">${(r.downstream||[]).join(', ')||'无'}</div></div>`+
      `<div class="insp-block"><h4>关联业务场景时序图<span>${rFlows.length}</span></h4><div class="link-list">${rFlows.map(f=>`<button type="button" class="inline-link insp-flow" data-flow="${esc(f.id)}"><span>${esc(f.id)} ${esc(f.title)}</span><span>打开时序 →</span></button>`).join('')||'<span class="muted">无绑定流程</span>'}</div></div>`+
      (r.diff&&r.diff.length?`<div class="insp-block"><h4>变更差异</h4>${r.diff.map(l=>`<span class="${l.startsWith('+')?'diff-add':'diff-del'}">${esc(l)}</span>`).join('')}</div>`:'');
    body.querySelectorAll('.insp-flow').forEach(el=>el.addEventListener('click',()=>{activeTab='arch';c4Level='l3';l3Mode='flow';curFlow=el.dataset.flow;renderAll();}));
    return;
  }
  if(kind==='quality'){
    const q=qualById[id];
    if(!q){tEl.textContent='质量场景树';kEl.textContent='非功能需求与适应度守护';bEl.innerHTML='';body.innerHTML='<div class="state-empty">暂无非功能需求</div>';return;}
    tEl.textContent=`${q.id} ${q.title}`;kEl.textContent=`质量属性 · ${q.attribute}`;
    bEl.innerHTML=`<span class="st-tag st-tag-${esc(q.status)}">${esc(q.statusLabel)}</span>`;
    body.innerHTML=renderQualityInspector(q);
  }
}

function renderOutlines(){
  const mq=(document.getElementById('mod-search')?.value||'').trim().toLowerCase(),mo=document.getElementById('mod-outline');
  if(mo){
    mo.innerHTML=(ARCH.layers||[]).map(l=>{
      const ms=(l.modules||[]).map(id=>modById[id]).filter(m=>m&&(!mq||(m.id+' '+m.title).toLowerCase().includes(mq))&&(!onlyPending||m.state!=='approved'));
      return ms.length?`<div class="outline-group"><div class="outline-head"><span>${esc(l.tierName||l.name)}</span><span>${ms.length}</span></div>`+ms.map(m=>`<button type="button" class="outline-item${m.id===curMod?' active':''}" data-mod="${esc(m.id)}"><span class="outline-label">${esc(m.id)} ${esc(m.title)}</span><span class="st-dot st-${esc(m.state)}"></span></button>`).join('')+`</div>`:'';
    }).join('')||'<div class="state-empty">无匹配模块</div>';
    mo.querySelectorAll('[data-mod]').forEach(b=>b.addEventListener('click',()=>{curMod=b.dataset.mod;if(c4Level==='l2'){l2PinnedMod=curMod;updateL2FocusOverlay(curMod);inspectEntity('mod',curMod);renderOutlines();return;}if(c4Level==='l1')c4Level='l3';if(c4Level==='l4')curIf=(modById[curMod]?.interfaces||[])[0]||curIf;renderAll();}));
  }
  const tq=(document.getElementById('task-search')?.value||'').trim().toLowerCase(),to=document.getElementById('task-outline');
  if(to){
    to.innerHTML=(TASKS||[]).filter(t=>(!tq||(t.id+' '+t.title).toLowerCase().includes(tq))&&(!onlyPending||t.state!=='approved')).slice(-60).reverse().map(t=>`<button type="button" class="outline-item${t.id===curTask?' active':''}" data-task="${esc(t.id)}"><span class="outline-label">${esc(t.id)} ${esc(t.title)}</span><span class="st-dot st-${esc(t.state)}"></span></button>`).join('')||'<div class="state-empty">无匹配任务</div>';
    to.querySelectorAll('[data-task]').forEach(b=>b.addEventListener('click',()=>{curTask=b.dataset.task;renderAll();}));
  }
  const pq=(document.getElementById('prd-search')?.value||'').trim().toLowerCase(),po=document.getElementById('prd-outline');
  if(po){
    po.innerHTML=(PRD||[]).filter(r=>(!pq||(r.id+' '+r.title).toLowerCase().includes(pq))&&(!onlyPending||r.state!=='approved')).slice(-80).reverse().map(r=>`<button type="button" class="outline-item${r.id===curPrd?' active':''}" data-prd="${esc(r.id)}"><span class="outline-label">${esc(r.id)} ${esc(r.title)}</span><span class="outline-meta">R${esc(r.release)}</span></button>`).join('')||'<div class="state-empty">无匹配需求</div>';
    po.querySelectorAll('[data-prd]').forEach(b=>b.addEventListener('click',()=>{curPrd=b.dataset.prd;renderAll();}));
  }
  const qq=(document.getElementById('qual-search')?.value||'').trim().toLowerCase(),qo=document.getElementById('qual-outline');
  if(qo){
    qo.innerHTML=(QUALITY.groups||[]).map(g=>{
      const items=(g.items||[]).filter(q=>matchQualFilter(q,qq));
      return items.length?`<div class="outline-group"><div class="outline-head"><span>${esc(g.attribute)}</span><span>${items.length}</span></div>`+items.map(q=>`<button type="button" class="outline-item${q.id===curQual?' active':''}" data-qual="${esc(q.id)}"><span class="outline-label">${esc(q.id)} ${esc(q.title)}</span><span class="outline-meta outline-meta-${esc(q.status)}">${esc(q.status)}</span></button>`).join('')+`</div>`:'';
    }).join('')||'<div class="state-empty">无匹配质量场景</div>';
    qo.querySelectorAll('[data-qual]').forEach(b=>b.addEventListener('click',()=>{curQual=b.dataset.qual;renderAll();[...(docQual?.querySelectorAll('.qual-card')||[])].find(el=>el.dataset.qualId===curQual)?.scrollIntoView({behavior:'smooth',block:'nearest'});}));
  }
}

function renderAll(){
  document.querySelectorAll('.tabs button').forEach(b=>b.classList.toggle('active',b.dataset.tab===activeTab));
  ['arch','tasks','prd','quality','ui'].forEach(t=>document.getElementById('rail-'+t)?.classList.toggle('hidden',t!==activeTab));
  document.querySelectorAll('.ladder-btn').forEach(b=>b.classList.toggle('active',b.dataset.c4===c4Level));
  const isDoc=(activeTab==='arch'&&c4Level==='l4')||activeTab==='ui'||activeTab==='quality';
  canvasStage?.classList.toggle('is-doc',isDoc);
  panVP.classList.toggle('hidden',isDoc);hudZoom.classList.toggle('hidden',isDoc);hudLegend.classList.toggle('hidden',isDoc);hudTop.classList.toggle('hidden',isDoc);
  docStage.classList.toggle('hidden',!isDoc);docL4?.classList.toggle('hidden',!(activeTab==='arch'&&c4Level==='l4'));docQual?.classList.toggle('hidden',activeTab!=='quality');docUI?.classList.toggle('hidden',activeTab!=='ui');
  document.getElementById('workspace').classList.toggle('hide-right',!inspOpen||activeTab==='ui');
  renderOutlines();
  if(activeTab==='arch'){
    hudL2Legend.classList.toggle('hidden',c4Level!=='l2');hudL2Evo?.classList.toggle('hidden',c4Level!=='l2');hudL2Evt?.classList.toggle('hidden',c4Level!=='l2');hudL3.classList.toggle('hidden',c4Level!=='l3');
    if(c4Level==='l1'){hudCrumb.innerHTML=`<strong>${esc(ARCH.projectName||'系统')}</strong><span class="crumb-sep">›</span><span>C4-1 系统上下文</span>`;showStageSlot('ssr-l1');inspectEntity('system');}
    else if(c4Level==='l2'){hudCrumb.innerHTML=`<button type="button" class="crumb-link" data-jump="l1">C4-1</button><span class="crumb-sep">›</span><strong>C4-2 容器与分层</strong>`;showStageSlot('ssr-l2');if(l2PinnedMod)updateL2FocusOverlay(l2PinnedMod);updateL2EvoOverlay();updateL2EvtOverlay();if(!l2PinnedMod&&(ARCH.initialFocus||'').startsWith('EVT-')&&evtById[ARCH.initialFocus])inspectEntity('evt',ARCH.initialFocus);else inspectEntity('mod',l2PinnedMod||curMod);}
    else if(c4Level==='l3'){
      hudCrumb.innerHTML=`<button type="button" class="crumb-link" data-jump="l1">C4-1</button><span class="crumb-sep">›</span><button type="button" class="crumb-link" data-jump="l2">C4-2</button><span class="crumb-sep">›</span><strong>C4-3 ${l3Mode==='flow'?esc(curFlow):l3Mode==='ext'?esc(curExt):esc(curMod)}</strong>`;
      document.querySelectorAll('[data-l3]').forEach(b=>b.classList.toggle('active',b.dataset.l3===l3Mode));
      hudSubSel.classList.toggle('hidden',l3Mode==='mod'||l3Mode==='full');
      if(l3Mode==='full'){showStageSlot('ssr-full');}
      else{
        showStageSlot('dyn-canvas');
        if(l3Mode==='mod')dynCanvas.innerHTML=renderL3ModSVG();
        else if(l3Mode==='flow'){hudSubSel.innerHTML=(ARCH.flows||[]).map(f=>`<option value="${esc(f.id)}"${f.id===curFlow?' selected':''}>${esc(f.id)} ${esc(f.title)}</option>`).join('');dynCanvas.innerHTML=renderSequenceSVG();}
        else{hudSubSel.innerHTML=(ARCH.exts||[]).map(e=>`<option value="${esc(e.id)}"${e.id===curExt?' selected':''}>${esc(e.id)} ${esc(e.title)}</option>`).join('');dynCanvas.innerHTML=renderExtSVG();}
        dynCanvas.querySelectorAll('.c4-focus-jump').forEach(el=>el.addEventListener('click',()=>{if(modById[el.dataset.mod]){curMod=el.dataset.mod;l3Mode='mod';renderAll();}}));
        dynCanvas.querySelectorAll('.c4-if-pill').forEach(el=>el.addEventListener('click',()=>{if(ifById[el.dataset.if]){curIf=el.dataset.if;c4Level='l4';renderAll();}}));
        dynCanvas.querySelectorAll('.c4-evt-pill').forEach(el=>{const open=()=>{if(evtById[el.dataset.evt])inspectEntity('evt',el.dataset.evt);};el.addEventListener('click',open);el.addEventListener('keydown',e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();open();}});});
      }
      inspectEntity('mod',curMod);
    }else{renderL4Doc();inspectEntity('mod',ifById[curIf]?.module||curMod);}
    hudCrumb.querySelectorAll('[data-jump]').forEach(b=>b.addEventListener('click',()=>{c4Level=b.dataset.jump;renderAll();}));
    if(!isDoc)fitCanvas();
  }else if(activeTab==='tasks'){
    hudL2Legend.classList.add('hidden');hudL2Evo?.classList.add('hidden');hudL2Evt?.classList.add('hidden');hudL3.classList.add('hidden');
    hudCrumb.innerHTML=`<strong>任务依赖 DAG</strong><span class="crumb-sep">›</span><span>${curTaskMode==='active'?'活跃/近期视图':'全部历史'}</span>`;
    showStageSlot(curTaskMode==='active'?'ssr-task-active':'ssr-task-all');inspectEntity('task',curTask);fitCanvas();
  }else if(activeTab==='prd'){
    hudL2Legend.classList.add('hidden');hudL2Evo?.classList.add('hidden');hudL2Evt?.classList.add('hidden');hudL3.classList.add('hidden');
    hudCrumb.innerHTML=`<strong>需求影响面</strong><span class="crumb-sep">›</span><span>${esc(curPrd||'全部')}</span>`;
    showStageSlot('dyn-canvas');dynCanvas.innerHTML=renderPRDFocusSVG();
    dynCanvas.querySelectorAll('.c4-prd-jump').forEach(el=>el.addEventListener('click',()=>{const did=el.dataset.id;if(modById[did]){activeTab='arch';curMod=did;c4Level='l3';renderAll();}else if(evtById[did]){activeTab='arch';c4Level='l2';evtEnabled=true;renderAll();inspectEntity('evt',did);}}));
    dynCanvas.querySelectorAll('.c4-task-node').forEach(el=>el.addEventListener('click',()=>{activeTab='tasks';curTask=el.dataset.task;renderAll();}));
    inspectEntity('prd',curPrd);fitCanvas();
  }else if(activeTab==='quality'){
    renderQualityView();inspectEntity('quality',curQual);
  }
}

document.querySelectorAll('.tabs button').forEach(b=>b.addEventListener('click',()=>{activeTab=b.dataset.tab;renderAll();}));
document.querySelectorAll('.ladder-btn').forEach(b=>b.addEventListener('click',()=>{c4Level=b.dataset.c4;renderAll();}));
document.querySelectorAll('[data-drill="l2"]').forEach(el=>el.addEventListener('click',()=>{c4Level='l2';renderAll();}));
document.querySelectorAll('#ssr-l2 .c4-comp').forEach(g=>{
  const id=g.dataset.nodeId;
  g.addEventListener('mouseenter',()=>{updateL2FocusOverlay(id);inspectEntity('mod',id);});
  g.addEventListener('mouseleave',()=>{updateL2FocusOverlay(l2PinnedMod);if(l2PinnedMod)inspectEntity('mod',l2PinnedMod);});
  g.addEventListener('click',()=>{l2PinnedMod=(l2PinnedMod===id?'':id);curMod=id;updateL2FocusOverlay(l2PinnedMod);inspectEntity('mod',id);});
  g.addEventListener('dblclick',()=>{curMod=id;c4Level='l3';l3Mode='mod';renderAll();});
});
document.querySelectorAll('#ssr-task-active .graph-node,#ssr-task-all .graph-node').forEach(g=>g.addEventListener('click',()=>{curTask=g.dataset.nodeId;inspectEntity('task',curTask);}));
document.querySelectorAll('#ssr-full .graph-node').forEach(g=>g.addEventListener('click',()=>{curMod=g.dataset.nodeId;inspectEntity('mod',curMod);}));
document.querySelectorAll('[data-l3]').forEach(b=>b.addEventListener('click',()=>{l3Mode=b.dataset.l3;renderAll();}));
hudSubSel.addEventListener('change',()=>{if(l3Mode==='flow')curFlow=hudSubSel.value;else curExt=hudSubSel.value;renderAll();});
document.querySelectorAll('[data-tmode]').forEach(b=>b.addEventListener('click',()=>{curTaskMode=b.dataset.tmode;document.querySelectorAll('[data-tmode]').forEach(x=>x.classList.toggle('active',x===b));renderAll();}));
['mod-search','task-search','prd-search','qual-search'].forEach(id=>document.getElementById(id)?.addEventListener('input',()=>{renderOutlines();if(activeTab==='quality')renderQualityView();}));
document.querySelectorAll('[data-qfilter]').forEach(b=>b.addEventListener('click',()=>{qualFilter=b.dataset.qfilter;document.querySelectorAll('[data-qfilter]').forEach(x=>x.classList.toggle('active',x===b));renderAll();}));
document.querySelectorAll('.qual-card').forEach(c=>{const pick=()=>{curQual=c.dataset.qualId;renderQualityView();renderOutlines();inspectEntity('quality',curQual);};c.addEventListener('click',pick);c.addEventListener('keydown',e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();pick();}});});
document.querySelectorAll('[data-ui-jump]').forEach(b=>b.addEventListener('click',()=>{document.querySelectorAll('[data-ui-jump]').forEach(x=>x.classList.toggle('active',x===b));document.getElementById(b.dataset.uiJump)?.scrollIntoView({behavior:'smooth'});}));
document.getElementById('btn-only-pending').addEventListener('click',e=>{onlyPending=!onlyPending;e.currentTarget.classList.toggle('active',onlyPending);document.querySelectorAll('.graph-node').forEach(el=>el.classList.toggle('dimmed',onlyPending&&el.dataset.state==='approved'));renderOutlines();});
document.getElementById('btn-evo-overlay')?.addEventListener('click',()=>{if(!EVOLUTION||!EVOLUTION.available)return;evoEnabled=!evoEnabled;updateL2EvoOverlay();});
document.getElementById('btn-evt-overlay')?.addEventListener('click',()=>{if(!EVENTS||!EVENTS.enabled)return;evtEnabled=!evtEnabled;updateL2EvtOverlay();});
document.getElementById('btn-toggle-insp').addEventListener('click',e=>{inspOpen=!inspOpen;e.currentTarget.classList.toggle('active',!inspOpen);document.getElementById('workspace').classList.toggle('hide-right',!inspOpen||activeTab==='ui');setTimeout(fitCanvas,220);});
document.getElementById('btn-theme').addEventListener('click',e=>{const n=isDark()?'light':'dark';document.documentElement.dataset.theme=n;e.currentTarget.textContent=n==='dark'?'浅色模式':'深色模式';renderAll();});
document.getElementById('copy-cmd').addEventListener('click',e=>{const b=e.currentTarget;if(navigator.clipboard)navigator.clipboard.writeText(document.getElementById('approve-cmd').textContent).catch(()=>{});b.textContent='✓ 已复制';b.classList.add('copied');setTimeout(()=>{b.textContent='复制命令';b.classList.remove('copied');},1800);});
document.addEventListener('keydown',e=>{if(['INPUT','SELECT','TEXTAREA'].includes(document.activeElement?.tagName))return;if(['1','2','3','4'].includes(e.key)){activeTab='arch';c4Level='l'+e.key;renderAll();}});
renderAll();
