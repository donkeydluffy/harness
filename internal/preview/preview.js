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

const C1_CTX=[
  {id:'person-dev',group:'角色 (Person)',kind:'Person',name:'开发者 / 架构师',proto:'CLI / TTY',desc:'澄清需求、评审架构并在终端人工批准。通过 harness check / preview / approve 审阅产物与变更。'},
  {id:'person-ai',group:'角色 (Person)',kind:'Person',name:'AI 编程代理',proto:'Hook JSON',desc:'按 skill 编写产物与源码，所有读写与命令均受门禁（PreToolUse / PostToolUse / Stop）约束。'},
  {id:'sys-main',group:'核心系统 (System)',kind:'Software System',name:ARCH.projectName||'目标系统',proto:'Single Binary',desc:cleanMd(ARCH.c4?.l1||'目标核心软件系统。')},
  {id:'ext-git',group:'外部系统 (External)',kind:'External System',name:'Git 仓库与产物',proto:'FS / Git',desc:'存放 PRD、架构总览、模块详细设计、ADR、任务列表、源码与锁文件。'},
  {id:'ext-reg',group:'外部系统 (External)',kind:'External System',name:'外部包仓库服务',proto:'HTTPS GET',desc:'仅在执行依赖白名单与许可审计（audit deps）时按需访问。'},
  {id:'ext-os',group:'外部系统 (External)',kind:'External System',name:'工具链与浏览器',proto:'Local OS',desc:'运行本地测试、Lint 报告采集，并在浏览器中打开离线只读图文评审页。'}
];
const ctxById=Object.fromEntries(C1_CTX.map(c=>[c.id,c]));
const layerById=Object.fromEntries((ARCH.layers||[]).map(l=>[l.id,l]));
const flowById=Object.fromEntries((ARCH.flows||[]).map(f=>[f.id,f]));
const extById=Object.fromEntries((ARCH.exts||[]).map(e=>[e.id,e]));

let activeTab=document.body.dataset.activeTab||'arch';
let c4Level=ARCH.initialLevel||document.body.dataset.c4Level||'l1';
let l3Mode='mod';
let curCtx='sys-main';
let curTier='';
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

let zoom=1,panX=0,panY=0,dragging=false,dragMoved=false,dragSX=0,dragSY=0,dragStartX=0,dragStartY=0;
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
panVP.addEventListener('mousedown',e=>{if(e.target.closest('.c4-node,.graph-node,.evo-arc,.evt-arc,button,select'))return;dragging=true;dragMoved=false;dragStartX=e.clientX;dragStartY=e.clientY;dragSX=e.clientX-panX;dragSY=e.clientY-panY;panVP.classList.add('dragging');});
window.addEventListener('mousemove',e=>{if(!dragging)return;if(Math.abs(e.clientX-dragStartX)>3||Math.abs(e.clientY-dragStartY)>3)dragMoved=true;panX=e.clientX-dragSX;panY=e.clientY-dragSY;applyTransform(true);});
window.addEventListener('mouseup',()=>{dragging=false;panVP.classList.remove('dragging');});
panVP.addEventListener('click',e=>{
  if(dragMoved){dragMoved=false;return;}
  if(c4Level==='l2'&&l2PinnedMod&&!e.target.closest('.c4-comp,.evo-arc,.evt-arc,button,select')){
    l2PinnedMod='';updateL2FocusOverlay('');if(curTier)inspectEntity('tier',curTier);renderArchOutline();
  }
});

function applyPendingFilter(){
  document.querySelectorAll('.graph-node,.c4-comp').forEach(el=>el.classList.toggle('pending-dimmed',onlyPending&&el.dataset.state==='approved'));
}

function showStageSlot(id){['ssr-l1','ssr-l2','ssr-full','ssr-task-active','ssr-task-all','ssr-prd-full','dyn-canvas'].forEach(k=>document.getElementById(k)?.classList.toggle('hidden',k!==id));}

function updateL1FocusOverlay(ctxId){
  const nodes=document.querySelectorAll('#ssr-l1 [data-ctx-id]');
  const active=ctxId&&ctxId!=='sys-main';
  nodes.forEach(n=>{
    const hit=n.dataset.ctxId===ctxId;
    n.classList.toggle('hl-ctx',active&&hit);
    n.classList.toggle('dimmed',active&&!hit&&n.dataset.ctxId!=='sys-main');
  });
}

function updateL2TierHighlight(layerId){
  document.querySelectorAll('#ssr-l2 .c4-container').forEach(g=>{
    const hit=g.dataset.layer===layerId;
    g.classList.toggle('hl-tier',!!layerId&&hit);
    g.classList.toggle('dimmed',!!layerId&&!hit);
  });
}

function inspectEntity(kind,id){
  const kEl=document.getElementById('insp-kicker'),tEl=document.getElementById('drawer-title'),bEl=document.getElementById('insp-badge'),body=document.getElementById('drawer-body');
  if(kind==='system'){
    tEl.textContent=ARCH.projectName||'目标系统';kEl.textContent='C4-1 系统上下文';bEl.innerHTML='';
    body.innerHTML=`<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${(ARCH.modules||[]).length}</div><div class="metric-lbl">模块 MOD</div></div><div class="metric-cell"><div class="metric-val">${(ARCH.interfaces||[]).length}</div><div class="metric-lbl">接口 IF</div></div><div class="metric-cell"><div class="metric-val">${(ARCH.flows||[]).length}</div><div class="metric-lbl">时序 FLOW</div></div></div>`+
      `<div class="insp-block"><h4>系统上下文（C4-1）</h4><p class="insp-prose">${esc(cleanMd(ARCH.c4?.l1||''))}</p></div>`+
      `<div class="insp-block"><h4>架构分层准入标准</h4><div class="insp-list">${(ARCH.layers||[]).map(l=>`<div class="insp-row insp-tier-jump" data-layer="${esc(l.id)}"><div class="insp-row-head"><span>${esc(l.tierName||l.name)}</span><span class="insp-row-action">${(l.modules||[]).length} MOD →</span></div><div class="insp-row-sub">${esc(l.standard||l.desc||'')}</div></div>`).join('')}</div></div>`;
    body.querySelectorAll('.insp-tier-jump').forEach(el=>el.addEventListener('click',()=>{curTier=el.dataset.layer;c4Level='l2';renderAll();}));
    return;
  }
  if(kind==='ctx'){
    if(id==='sys-main'){inspectEntity('system');return;}
    const c=ctxById[id];if(!c)return;
    tEl.textContent=c.name;kEl.textContent=`C4-1 ${c.kind}`;bEl.innerHTML='';
    body.innerHTML=`<div class="insp-block"><h4>交互协议</h4><div class="muted">${esc(c.proto)}</div></div>`+
      `<div class="insp-block"><h4>职责与交互说明</h4><p class="insp-prose">${esc(c.desc)}</p></div>`+
      `<div class="insp-block"><h4>关联核心系统</h4><div class="link-list"><button type="button" class="inline-link insp-drill-l2"><span>${esc(ARCH.projectName||'目标系统')} · 下钻容器分层</span><span>C4-2 →</span></button></div></div>`;
    body.querySelector('.insp-drill-l2')?.addEventListener('click',()=>{c4Level='l2';renderAll();});
    return;
  }
  if(kind==='tier'){
    const l=layerById[id];if(!l)return;
    const ms=(l.modules||[]).map(mid=>modById[mid]).filter(Boolean);
    tEl.textContent=l.tierName||l.name;kEl.textContent=`C4-2 容器分层 · ${l.tierEn||'Container'}`;bEl.innerHTML='';
    body.innerHTML=`<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${ms.length}</div><div class="metric-lbl">包含模块</div></div><div class="metric-cell"><div class="metric-val">${ms.reduce((a,m)=>a+(m.interfaces||[]).length,0)}</div><div class="metric-lbl">导出接口</div></div><div class="metric-cell"><div class="metric-val">${ms.filter(m=>m.core).length}</div><div class="metric-lbl">核心模块</div></div></div>`+
      `<div class="scope-block scope-in"><span class="scope-label">分层职责</span>${esc(l.desc||'')}</div>`+
      `<div class="insp-block"><h4>准入标准</h4><p class="insp-prose">${esc(l.standard||'')}</p></div>`+
      `<div class="insp-block"><h4>包含模块<span>${ms.length}</span></h4><div class="insp-list">${ms.map(m=>`<div class="insp-row insp-mod" data-mod="${esc(m.id)}"><div class="insp-row-head"><span>${esc(m.id)} ${esc(m.title)}</span><span class="insp-row-action">聚焦 →</span></div><div class="insp-row-sub">IF:${(m.interfaces||[]).length} · ↑${m.fanIn} ↓${m.fanOut}</div></div>`).join('')}</div></div>`;
    body.querySelectorAll('.insp-mod').forEach(el=>el.addEventListener('click',()=>{curMod=el.dataset.mod;c4Level='l3';l3Mode='mod';renderAll();}));
    return;
  }
  if(kind==='flow'){
    const f=flowById[id];if(!f)return;
    tEl.textContent=`${f.id} ${f.title}`;kEl.textContent='C4-3 业务场景时序';bEl.innerHTML=stBadgeHTML(f.state);
    body.innerHTML=`<div class="insp-block"><h4>覆盖需求</h4><div class="muted">${(f.covers||[]).join(', ')||'无'}</div></div>`+
      `<div class="insp-block"><h4>调用步骤<span>${(f.steps||[]).length}</span></h4><div class="insp-list">${(f.steps||[]).map((st,i)=>`<div class="insp-row"><div class="insp-row-mono">${i+1}. ${esc(st)}</div></div>`).join('')}</div></div>`;
    return;
  }
  if(kind==='ext'){
    const e=extById[id];if(!e)return;
    tEl.textContent=`${e.id} ${e.title}`;kEl.textContent='C4-3 扩展点 (OCP)';bEl.innerHTML=stBadgeHTML(e.state);
    body.innerHTML=`<div class="insp-block"><h4>扩展接口与关联需求</h4><div class="muted">接口 ${esc(e.interface)} · 关联 ${esc(e.relates||'无')}</div></div>`+
      `<div class="scope-block scope-in"><span class="scope-label">+ 允许扩展路径</span><ul>${(e.paths||[]).map(p=>`<li>${esc(p)}</li>`).join('')}</ul></div>`+
      `<div class="scope-block scope-out"><span class="scope-label">✕ 封闭核心模块</span><ul>${(e.closed||[]).map(c=>`<li>${esc(c)} ${esc(modById[c]?.title||'')}</li>`).join('')}</ul></div>`;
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

function renderArchOutline(){
  const mq=(document.getElementById('mod-search')?.value||'').trim().toLowerCase();
  const mo=document.getElementById('mod-outline');
  const titleEl=document.getElementById('arch-outline-title');
  const cntEl=document.getElementById('mod-count');
  const searchEl=document.getElementById('mod-search');
  if(!mo)return;

  if(c4Level==='l1'){
    if(titleEl)titleEl.textContent='系统上下文要素';
    if(searchEl)searchEl.placeholder='筛选角色、系统或外部依赖';
    const items=C1_CTX.filter(c=>!mq||(c.name+' '+c.kind+' '+c.proto+' '+c.desc).toLowerCase().includes(mq));
    if(cntEl)cntEl.textContent=items.length;
    const groups=['角色 (Person)','核心系统 (System)','外部系统 (External)'];
    mo.innerHTML=groups.map(g=>{
      const list=items.filter(c=>c.group===g);
      return list.length?`<div class="outline-group"><div class="outline-head"><span>${esc(g)}</span><span>${list.length}</span></div>`+list.map(c=>`<button type="button" class="outline-item${c.id===curCtx?' active':''}" data-ctx="${esc(c.id)}"><span class="outline-label">${esc(c.name)}</span><span class="outline-meta">${esc(c.proto)}</span></button>`).join('')+`</div>`:'';
    }).join('')||'<div class="state-empty">无匹配上下文要素</div>';
    mo.querySelectorAll('[data-ctx]').forEach(b=>b.addEventListener('click',()=>{curCtx=b.dataset.ctx;updateL1FocusOverlay(curCtx);inspectEntity('ctx',curCtx);renderArchOutline();}));
    return;
  }

  if(c4Level==='l2'){
    if(titleEl)titleEl.textContent='架构分层容器';
    if(searchEl)searchEl.placeholder='筛选分层或 MOD-n';
    const layers=ARCH.layers||[];
    if(!mq){
      if(cntEl)cntEl.textContent=layers.length;
      mo.innerHTML=layers.map(l=>{
        const ms=(l.modules||[]).map(id=>modById[id]).filter(Boolean);
        const pending=ms.filter(m=>m.state!=='approved').length;
        return `<button type="button" class="outline-item${l.id===curTier?' active':''}" data-tier="${esc(l.id)}"><span class="outline-label">${esc(l.tierName||l.name)}</span><span class="outline-meta${pending?' outline-meta-warn':''}">${ms.length} MOD</span></button>`;
      }).join('')||'<div class="state-empty">暂无分层容器</div>';
      mo.querySelectorAll('[data-tier]').forEach(b=>b.addEventListener('click',()=>{
        curTier=(curTier===b.dataset.tier?'':b.dataset.tier);
        l2PinnedMod='';updateL2FocusOverlay('');updateL2TierHighlight(curTier);
        if(curTier)inspectEntity('tier',curTier);else inspectEntity('mod',curMod);
        renderArchOutline();
      }));
      return;
    }
    const matchedMods=(ARCH.modules||[]).filter(m=>(m.id+' '+m.title).toLowerCase().includes(mq)&&(!onlyPending||m.state!=='approved'));
    const matchedTiers=layers.filter(l=>(l.tierName+' '+l.name+' '+l.desc).toLowerCase().includes(mq));
    if(cntEl)cntEl.textContent=matchedTiers.length+matchedMods.length;
    let html='';
    if(matchedTiers.length)html+=`<div class="outline-group"><div class="outline-head"><span>分层容器</span><span>${matchedTiers.length}</span></div>`+matchedTiers.map(l=>`<button type="button" class="outline-item${l.id===curTier?' active':''}" data-tier="${esc(l.id)}"><span class="outline-label">${esc(l.tierName||l.name)}</span><span class="outline-meta">${(l.modules||[]).length} MOD</span></button>`).join('')+`</div>`;
    if(matchedMods.length)html+=`<div class="outline-group"><div class="outline-head"><span>匹配模块</span><span>${matchedMods.length}</span></div>`+matchedMods.map(m=>`<button type="button" class="outline-item${m.id===curMod?' active':''}" data-mod="${esc(m.id)}"><span class="outline-label">${esc(m.id)} ${esc(m.title)}</span><span class="st-dot st-${esc(m.state)}"></span></button>`).join('')+`</div>`;
    mo.innerHTML=html||'<div class="state-empty">无匹配分层或模块</div>';
    mo.querySelectorAll('[data-tier]').forEach(b=>b.addEventListener('click',()=>{curTier=b.dataset.tier;l2PinnedMod='';updateL2FocusOverlay('');updateL2TierHighlight(curTier);inspectEntity('tier',curTier);renderArchOutline();}));
    mo.querySelectorAll('[data-mod]').forEach(b=>b.addEventListener('click',()=>{curTier='';updateL2TierHighlight('');curMod=b.dataset.mod;l2PinnedMod=curMod;updateL2FocusOverlay(curMod);inspectEntity('mod',curMod);renderArchOutline();}));
    return;
  }

  if(c4Level==='l4'){
    if(titleEl)titleEl.textContent='接口契约清单';
    if(searchEl)searchEl.placeholder='筛选 IF-n、签名或模块';
    const ifs=(ARCH.interfaces||[]).filter(x=>(!mq||(x.id+' '+x.title+' '+x.module+' '+(modById[x.module]?.title||'')).toLowerCase().includes(mq))&&(!onlyPending||x.state!=='approved'));
    if(cntEl)cntEl.textContent=ifs.length;
    const byMod=new Map();
    ifs.forEach(x=>{const k=x.module||'未归属';if(!byMod.has(k))byMod.set(k,[]);byMod.get(k).push(x);});
    mo.innerHTML=[...byMod.entries()].map(([mid,list])=>`<div class="outline-group"><div class="outline-head"><span>${esc(mid)} ${esc(modById[mid]?.title||'')}</span><span>${list.length}</span></div>`+list.map(x=>`<button type="button" class="outline-item${x.id===curIf?' active':''}" data-if="${esc(x.id)}"><span class="outline-label">${esc(x.id)} ${esc(x.title)}</span><span class="st-dot st-${esc(x.state)}"></span></button>`).join('')+`</div>`).join('')||'<div class="state-empty">无匹配接口</div>';
    mo.querySelectorAll('[data-if]').forEach(b=>b.addEventListener('click',()=>{curIf=b.dataset.if;curMod=ifById[curIf]?.module||curMod;renderAll();}));
    return;
  }

  if(c4Level==='l3'&&l3Mode==='flow'){
    if(titleEl)titleEl.textContent='业务场景时序';
    if(searchEl)searchEl.placeholder='筛选 FLOW-n 或场景名称';
    const flows=(ARCH.flows||[]).filter(f=>(!mq||(f.id+' '+f.title+' '+(f.covers||[]).join(' ')).toLowerCase().includes(mq))&&(!onlyPending||f.state!=='approved'));
    if(cntEl)cntEl.textContent=flows.length;
    mo.innerHTML=flows.map(f=>`<button type="button" class="outline-item${f.id===curFlow?' active':''}" data-flow="${esc(f.id)}"><span class="outline-label">${esc(f.id)} ${esc(f.title)}</span><span class="outline-meta">${(f.steps||[]).length} 步</span></button>`).join('')||'<div class="state-empty">无匹配流程</div>';
    mo.querySelectorAll('[data-flow]').forEach(b=>b.addEventListener('click',()=>{curFlow=b.dataset.flow;renderAll();}));
    return;
  }

  if(c4Level==='l3'&&l3Mode==='ext'){
    if(titleEl)titleEl.textContent='扩展点清单 (OCP)';
    if(searchEl)searchEl.placeholder='筛选 EXT-n 或接口';
    const exts=(ARCH.exts||[]).filter(e=>(!mq||(e.id+' '+e.title+' '+e.interface).toLowerCase().includes(mq))&&(!onlyPending||e.state!=='approved'));
    if(cntEl)cntEl.textContent=exts.length;
    mo.innerHTML=exts.map(e=>`<button type="button" class="outline-item${e.id===curExt?' active':''}" data-ext="${esc(e.id)}"><span class="outline-label">${esc(e.id)} ${esc(e.title)}</span><span class="outline-meta">${esc(e.interface)}</span></button>`).join('')||'<div class="state-empty">无匹配扩展点</div>';
    mo.querySelectorAll('[data-ext]').forEach(b=>b.addEventListener('click',()=>{curExt=b.dataset.ext;renderAll();}));
    return;
  }

  if(titleEl)titleEl.textContent='按架构分层大纲';
  if(searchEl)searchEl.placeholder='筛选 MOD-n 或名称';
  let total=0;
  mo.innerHTML=(ARCH.layers||[]).map(l=>{
    const ms=(l.modules||[]).map(id=>modById[id]).filter(m=>m&&(!mq||(m.id+' '+m.title).toLowerCase().includes(mq))&&(!onlyPending||m.state!=='approved'));
    total+=ms.length;
    return ms.length?`<div class="outline-group"><div class="outline-head"><span>${esc(l.tierName||l.name)}</span><span>${ms.length}</span></div>`+ms.map(m=>`<button type="button" class="outline-item${m.id===curMod?' active':''}" data-mod="${esc(m.id)}"><span class="outline-label">${esc(m.id)} ${esc(m.title)}</span><span class="st-dot st-${esc(m.state)}"></span></button>`).join('')+`</div>`:'';
  }).join('')||'<div class="state-empty">无匹配模块</div>';
  if(cntEl)cntEl.textContent=total;
  mo.querySelectorAll('[data-mod]').forEach(b=>b.addEventListener('click',()=>{curMod=b.dataset.mod;renderAll();}));
}

function renderOutlines(){
  renderArchOutline();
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
  const showInsp=inspOpen&&activeTab!=='ui';
  document.getElementById('workspace').classList.toggle('hide-right',!showInsp);
  const inspBtn=document.getElementById('btn-toggle-insp');
  if(inspBtn){inspBtn.classList.toggle('active',showInsp);inspBtn.setAttribute('aria-pressed',String(showInsp));}
  applyPendingFilter();
  renderOutlines();
  if(activeTab==='arch'){
    hudL2Legend.classList.toggle('hidden',c4Level!=='l2');hudL2Evo?.classList.toggle('hidden',c4Level!=='l2');hudL2Evt?.classList.toggle('hidden',c4Level!=='l2');hudL3.classList.toggle('hidden',c4Level!=='l3');
    if(c4Level==='l1'){hudCrumb.innerHTML=`<strong>${esc(ARCH.projectName||'系统')}</strong><span class="crumb-sep">›</span><span>C4-1 系统上下文</span>`;showStageSlot('ssr-l1');updateL1FocusOverlay(curCtx);inspectEntity('ctx',curCtx);}
    else if(c4Level==='l2'){hudCrumb.innerHTML=`<button type="button" class="crumb-link" data-jump="l1">C4-1</button><span class="crumb-sep">›</span><strong>C4-2 容器与分层</strong>`;showStageSlot('ssr-l2');updateL2TierHighlight(curTier);if(l2PinnedMod)updateL2FocusOverlay(l2PinnedMod);updateL2EvoOverlay();updateL2EvtOverlay();if(!l2PinnedMod&&(ARCH.initialFocus||'').startsWith('EVT-')&&evtById[ARCH.initialFocus])inspectEntity('evt',ARCH.initialFocus);else if(curTier)inspectEntity('tier',curTier);else inspectEntity('mod',l2PinnedMod||curMod);}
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
      if(l3Mode==='flow')inspectEntity('flow',curFlow);
      else if(l3Mode==='ext')inspectEntity('ext',curExt);
      else inspectEntity('mod',curMod);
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
document.querySelectorAll('.ladder-btn').forEach(b=>b.addEventListener('click',()=>{c4Level=b.dataset.c4;const s=document.getElementById('mod-search');if(s)s.value='';renderAll();}));
document.querySelectorAll('[data-drill="l2"]').forEach(el=>el.addEventListener('click',()=>{c4Level='l2';renderAll();}));
document.querySelectorAll('#ssr-l1 [data-ctx-id]:not([data-drill])').forEach(g=>g.addEventListener('click',()=>{curCtx=g.dataset.ctxId;updateL1FocusOverlay(curCtx);inspectEntity('ctx',curCtx);renderArchOutline();}));
document.querySelectorAll('#ssr-l2 .c4-comp').forEach(g=>{
  const id=g.dataset.nodeId;
  g.addEventListener('mouseenter',()=>{
    if(l2PinnedMod)return;
    if(onlyPending&&g.dataset.state==='approved')return;
    updateL2FocusOverlay(id);inspectEntity('mod',id);
  });
  g.addEventListener('mouseleave',()=>{
    if(l2PinnedMod)return;
    updateL2FocusOverlay('');if(curTier)inspectEntity('tier',curTier);
  });
  g.addEventListener('click',e=>{
    e.stopPropagation();
    curTier='';updateL2TierHighlight('');
    l2PinnedMod=(l2PinnedMod===id?'':id);
    curMod=id;
    updateL2FocusOverlay(l2PinnedMod);
    inspectEntity('mod',id);
    renderArchOutline();
  });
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
document.getElementById('btn-only-pending').addEventListener('click',e=>{
  onlyPending=!onlyPending;
  e.currentTarget.classList.toggle('active',onlyPending);
  e.currentTarget.setAttribute('aria-pressed',String(onlyPending));
  if(onlyPending&&l2PinnedMod&&modById[l2PinnedMod]?.state==='approved'){l2PinnedMod='';updateL2FocusOverlay('');}
  applyPendingFilter();
  renderOutlines();
});
document.getElementById('btn-evo-overlay')?.addEventListener('click',()=>{if(!EVOLUTION||!EVOLUTION.available)return;evoEnabled=!evoEnabled;updateL2EvoOverlay();});
document.getElementById('btn-evt-overlay')?.addEventListener('click',()=>{if(!EVENTS||!EVENTS.enabled)return;evtEnabled=!evtEnabled;updateL2EvtOverlay();});
document.getElementById('btn-toggle-insp').addEventListener('click',e=>{
  inspOpen=!inspOpen;
  const showInsp=inspOpen&&activeTab!=='ui';
  e.currentTarget.classList.toggle('active',showInsp);
  e.currentTarget.setAttribute('aria-pressed',String(showInsp));
  document.getElementById('workspace').classList.toggle('hide-right',!showInsp);
  setTimeout(fitCanvas,220);
});
document.getElementById('btn-theme').addEventListener('click',e=>{const n=isDark()?'light':'dark';document.documentElement.dataset.theme=n;e.currentTarget.textContent=n==='dark'?'浅色模式':'深色模式';renderAll();});
document.getElementById('copy-cmd')?.addEventListener('click',e=>{const b=e.currentTarget;if(navigator.clipboard)navigator.clipboard.writeText(document.getElementById('approve-cmd').textContent).catch(()=>{});b.textContent='✓ 已复制';b.classList.add('copied');setTimeout(()=>{b.textContent='复制命令';b.classList.remove('copied');},1800);});
document.addEventListener('keydown',e=>{
  if(['INPUT','SELECT','TEXTAREA'].includes(document.activeElement?.tagName))return;
  if(e.key==='Escape'&&c4Level==='l2'&&l2PinnedMod){l2PinnedMod='';updateL2FocusOverlay('');if(curTier)inspectEntity('tier',curTier);renderArchOutline();return;}
  if(['1','2','3','4'].includes(e.key)){activeTab='arch';c4Level='l'+e.key;renderAll();}
});
renderAll();

if(document.body.dataset.loopback==='true'){
  (function initLoopbackApproval(){
    const m=(location.hash||'').match(/token=([0-9a-fA-F]+)/);
    const lbToken=m?m[1]:'';
    if(m&&history.replaceState)history.replaceState(null,'',location.pathname+location.search);
    const modal=document.getElementById('pin-modal'),pinIn=document.getElementById('pin-input'),pinBtn=document.getElementById('btn-pin-unlock'),pinSt=document.getElementById('pin-status');
    const qEl=document.getElementById('lb-queue'),msgEl=document.getElementById('lb-msg'),digEl=document.getElementById('lb-digest');
    const okBtn=document.getElementById('btn-approve-batch'),skBtn=document.getElementById('btn-skip-batch');
    let lbState=null,busy=false;
    const hdr=()=>({'Content-Type':'application/json','X-Harness-Token':lbToken});
    const inspectBatch=b=>{
      if(!b)return;
      document.getElementById('drawer-title').textContent=`${b.id} ${b.title}`;
      document.getElementById('insp-kicker').textContent=`回环审批批次 · ${b.layer} · ${b.file}`;
      const stCls=b.status==='approved'?'approved':b.status==='skipped'?'warn':'unapproved';
      document.getElementById('insp-badge').innerHTML=`<span class="st-tag st-tag-${stCls}">${esc(b.status)}</span>`;
      const diffs=Object.entries(b.diffs||{}).map(([uid,lines])=>`<div class="insp-block"><h4>${esc(uid)} 变更差异</h4>${(lines||[]).map(l=>`<span class="${l.startsWith('+')?'diff-add':'diff-del'}">${esc(l)}</span>`).join('')}</div>`).join('');
      const hints=(b.hints||[]).length?`<div class="insp-block"><h4>复用与检查提示</h4><ul>${b.hints.map(h=>`<li>${esc(h)}</li>`).join('')}</ul></div>`:'';
      document.getElementById('drawer-body').innerHTML=
        `<div class="insp-block"><h4>包含单位 (${(b.unitIds||[]).length}) · 校验码 <code>${esc(b.digest)}</code></h4><div class="muted">${(b.unitIds||[]).map(esc).join(', ')}</div></div>`+
        (b.dependsOn?.length?`<div class="insp-block"><h4>前置依赖批次</h4><div class="muted">${b.dependsOn.map(esc).join(', ')}</div></div>`:'')+
        (b.skipReason?`<div class="insp-block"><h4>跳过原因</h4><div class="muted">${esc(b.skipReason)}</div></div>`:'')+hints+diffs;
    };
    const renderLoopback=st=>{
      lbState=st;
      if(modal)modal.classList.toggle('hidden',!!st.unlocked);
      const bs=st.batches||[],cur=st.currentIndex;
      if(qEl){
        qEl.innerHTML=bs.map((b,i)=>{
          const icon=b.status==='approved'?'✓':b.status==='skipped'?'⊘':i===cur?'●':'○';
          const cls=b.status==='approved'?'lb-pill-approved':b.status==='skipped'?'lb-pill-skipped':i===cur?'lb-pill-cur':'';
          return `<button type="button" class="lb-pill ${cls}" data-bidx="${i}" title="${esc(b.skipReason||b.title)}">${icon} ${esc(b.id)} ${esc(trim(b.title,16))}</button>`;
        }).join('');
        qEl.querySelectorAll('[data-bidx]').forEach(btn=>btn.addEventListener('click',()=>inspectBatch(bs[Number(btn.dataset.bidx)])));
        const curPill=qEl.querySelector('.lb-pill-cur');
        if(curPill)qEl.scrollLeft=Math.max(0,curPill.offsetLeft-Math.max(0,(qEl.clientWidth-curPill.offsetWidth)/2));
      }
      if(st.done){
        if(msgEl){msgEl.textContent='✓ 全部批次已处理完成，审批服务已关闭，可返回终端继续';msgEl.title=msgEl.textContent;msgEl.classList.remove('lb-msg-err');}
        if(digEl)digEl.textContent='DONE';
        if(okBtn)okBtn.disabled=true;
        if(skBtn)skBtn.disabled=true;
        return;
      }
      const head=cur>=0&&cur<bs.length?bs[cur]:null;
      if(digEl)digEl.textContent=head?head.digest:'--------';
      if(msgEl){msgEl.textContent=head?`当前首位：${head.id} ${head.title}（${(head.unitIds||[]).length} 单位）`:'等待队列加载';msgEl.title=msgEl.textContent;msgEl.classList.remove('lb-msg-err');}
      const canAct=!!st.unlocked&&!st.locked&&!!head&&!busy;
      if(okBtn)okBtn.disabled=!canAct;
      if(skBtn)skBtn.disabled=!canAct;
      if(head)inspectBatch(head);
    };
    const api=async(path,method,body)=>{
      const resp=await fetch(path,{method,headers:hdr(),body:body?JSON.stringify(body):undefined});
      const data=await resp.json().catch(()=>({}));
      return {ok:resp.ok,status:resp.status,data};
    };
    const unlock=async()=>{
      const pin=(pinIn?.value||'').trim();
      if(pin.length!==4){if(pinSt)pinSt.textContent='请输入 4 位数字 PIN 码';return;}
      if(pinBtn)pinBtn.disabled=true;
      const res=await api('/api/unlock','POST',{pin});
      if(pinBtn)pinBtn.disabled=false;
      if(!res.ok){
        if(pinSt)pinSt.textContent=res.data.error||'PIN 码错误';
        if(pinIn){pinIn.value='';pinIn.focus();}
        if(res.data.locked&&pinBtn)pinBtn.disabled=true;
        return;
      }
      if(pinSt)pinSt.textContent='';
      renderLoopback(res.data);
    };
    pinBtn?.addEventListener('click',unlock);
    pinIn?.addEventListener('keydown',e=>{if(e.key==='Enter')unlock();});
    okBtn?.addEventListener('click',async()=>{
      if(!lbState||lbState.currentIndex<0||busy)return;
      const head=(lbState.batches||[])[lbState.currentIndex];
      if(!head)return;
      busy=true;okBtn.disabled=true;skBtn.disabled=true;
      const res=await api('/api/approve','POST',{batchIndex:lbState.currentIndex,digest:head.digest});
      busy=false;
      if(!res.ok){
        if(msgEl){msgEl.textContent=res.data.error||`批准失败 (${res.status})`;msgEl.title=msgEl.textContent;msgEl.classList.add('lb-msg-err');}
        okBtn.disabled=false;skBtn.disabled=false;
        return;
      }
      renderLoopback(res.data);
    });
    skBtn?.addEventListener('click',async()=>{
      if(!lbState||lbState.currentIndex<0||busy)return;
      busy=true;okBtn.disabled=true;skBtn.disabled=true;
      const res=await api('/api/skip','POST',{batchIndex:lbState.currentIndex});
      busy=false;
      if(!res.ok){
        if(msgEl){msgEl.textContent=res.data.error||`跳过失败 (${res.status})`;msgEl.title=msgEl.textContent;msgEl.classList.add('lb-msg-err');}
        okBtn.disabled=false;skBtn.disabled=false;
        return;
      }
      renderLoopback(res.data);
    });
    api('/api/state','GET').then(res=>{if(res.ok)renderLoopback(res.data);else if(pinSt)pinSt.textContent=res.data.error||'会话令牌无效';});
    pinIn?.focus();
  })();
}
