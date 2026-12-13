const DETAILS={{.DrawerJSON}};
const ARCH={{.ArchJSON}};
const PRD={{.PRDJSON}};
const esc=s=>String(s||'').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
const trim=(s,n)=>{const a=[...String(s||'')];return a.length<=n?a.join(''):a.slice(0,n-1).join('')+'…';};
const modById=Object.fromEntries((ARCH.modules||[]).map(m=>[m.id,m]));
const ifById=Object.fromEntries((ARCH.interfaces||[]).map(x=>[x.id,x]));
let curMod=(ARCH.initialFocus&&modById[ARCH.initialFocus])?ARCH.initialFocus:((ARCH.modules||[]).find(m=>m.state!=='approved')?.id||(ARCH.modules||[])[0]?.id||'');
let curIf=(ARCH.initialFocus&&ifById[ARCH.initialFocus])?ARCH.initialFocus:((ARCH.interfaces||[])[0]?.id||'');

function setTab(t){
  document.querySelectorAll('.tabs button').forEach(b=>b.classList.toggle('active',b.dataset.tab===t));
  document.querySelectorAll('.tab-panel').forEach(p=>p.classList.toggle('active',p.id==='tab-'+t));
}
document.querySelectorAll('.tabs button').forEach(b=>b.addEventListener('click',()=>setTab(b.dataset.tab)));
setTab(document.getElementById('tab-'+(document.body.dataset.activeTab||'arch'))?(document.body.dataset.activeTab||'arch'):'arch');

function setC4(lvl){
  document.querySelectorAll('.c4-crumbs button').forEach(b=>b.classList.toggle('active',b.dataset.c4===lvl));
  document.querySelectorAll('.c4-panel').forEach(p=>p.classList.toggle('active',p.id==='c4-'+lvl));
  if(lvl==='l3')renderL3Mod();
  if(lvl==='l4')renderL4();
}
document.querySelectorAll('.c4-crumbs button').forEach(b=>b.addEventListener('click',()=>setC4(b.dataset.c4)));
document.querySelectorAll('[data-drill="l2"]').forEach(el=>el.addEventListener('click',()=>setC4('l2')));

const l2Hover=document.getElementById('l2-hover');
document.querySelectorAll('#c4-l2 .c4-comp').forEach(g=>{
  const id=g.dataset.nodeId;
  g.addEventListener('mouseenter',()=>{
    const m=modById[id];if(!m)return;
    const up=new Set(m.callers||[]),dn=new Set(m.depends||[]);
    document.querySelectorAll('#c4-l2 .c4-comp').forEach(o=>{
      const oid=o.dataset.nodeId;
      o.classList.remove('dimmed','hl-up','hl-down','hl-self');
      if(oid===id)o.classList.add('hl-self');
      else if(up.has(oid))o.classList.add('hl-up');
      else if(dn.has(oid))o.classList.add('hl-down');
      else o.classList.add('dimmed');
    });
    l2Hover.textContent=`${m.id} ${m.title} · 上游调用方 ${(m.callers||[]).length} (${(m.callers||[]).join(', ')||'无'}) · 下游依赖 ${(m.depends||[]).length} (${(m.depends||[]).join(', ')||'无'}) · 点击下钻 L3 →`;
  });
  g.addEventListener('mouseleave',()=>{
    document.querySelectorAll('#c4-l2 .c4-comp').forEach(o=>o.classList.remove('dimmed','hl-up','hl-down','hl-self'));
    l2Hover.textContent='悬停模块查看直接上下游关系 · 点击任意模块卡片下钻 L3 聚焦视图';
  });
  g.addEventListener('click',()=>{curMod=id;setC4('l3');setL3Sub('mod');});
});

const modSel=document.getElementById('l3-mod-sel');
(ARCH.modules||[]).forEach(m=>{const o=document.createElement('option');o.value=m.id;o.textContent=`${m.id} ${m.title} (${m.state==='approved'?'已批':m.state})`;modSel.appendChild(o);});
modSel.addEventListener('change',()=>{curMod=modSel.value;renderL3Mod();});
function setL3Sub(k){
  document.querySelectorAll('[data-l3]').forEach(b=>b.classList.toggle('active',b.dataset.l3===k));
  document.querySelectorAll('.l3-sub').forEach(p=>p.classList.toggle('active',p.id==='l3-'+k));
  if(k==='flow')renderL3Flow();
  if(k==='ext')renderL3Ext();
}
document.querySelectorAll('[data-l3]').forEach(b=>b.addEventListener('click',()=>setL3Sub(b.dataset.l3)));
document.getElementById('l3-open-drawer').addEventListener('click',()=>openDrawer(curMod));

function stBadge(st){return st==='approved'?'#10b981':st==='invalidated'?'#e11d48':'#f59e0b';}
function renderL3Mod(){
  const wrap=document.getElementById('l3-mod-svg'),rel=document.getElementById('l3-related');
  const m=modById[curMod];
  if(!m){wrap.innerHTML='<p class="muted">暂无模块</p>';rel.innerHTML='';return;}
  modSel.value=curMod;
  const ups=(m.callers||[]).map(id=>modById[id]).filter(Boolean);
  const dns=(m.depends||[]).map(id=>modById[id]).filter(Boolean);
  const added=new Set(m.addedDeps||[]),removed=m.removedDeps||[];
  const rightList=[...dns.map(x=>({m:x,kind:added.has(x.id)?'added':'normal'})),...removed.map(id=>({m:modById[id]||{id,title:'已移除依赖',state:'invalidated'},kind:'removed'}))];
  const rows=Math.max(ups.length,rightList.length,1);
  const h=Math.max(300,rows*70+96),w=1040,cy=h/2;
  const cx=360,cw=320,ch=Math.max(176,122+Math.ceil((m.interfaces||[]).length/3)*26);
  const cyTop=cy-ch/2;
  let svg=`<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}" class="c4-svg"><defs>`+
    `<marker id="l3-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#707070"/></marker>`+
    `<marker id="l3-add" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#10b981"/></marker>`+
    `<marker id="l3-del" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#e11d48"/></marker></defs>`;
  svg+=`<text x="120" y="24" text-anchor="middle" fill="#475569" font-size="12" font-weight="700">上游调用方（${ups.length}）</text>`;
  svg+=`<text x="910" y="24" text-anchor="middle" fill="#475569" font-size="12" font-weight="700">下游依赖（${rightList.length}）</text>`;
  svg+=`<rect x="${cx-18}" y="${cyTop-24}" width="${cw+36}" height="${ch+48}" rx="12" fill="#f8fbff" stroke="#666666" stroke-dasharray="6,4" stroke-width="1.5"/>`;
  svg+=`<text x="${cx-6}" y="${cyTop-8}" fill="#475569" font-size="11" font-weight="600">[Component Focus]</text>`;
  ups.forEach((u,i)=>{
    const y=50+i*68+((rows-ups.length)*34);
    svg+=`<path d="M230 ${y+26} C290 ${y+26}, 300 ${cy}, ${cx} ${cy}" fill="none" stroke="#707070" stroke-width="1.5" stroke-dasharray="5,3" marker-end="url(#l3-arr)"/>`;
    svg+=`<g class="graph-node" data-focus="${esc(u.id)}" transform="translate(24,${y})"><rect width="206" height="52" rx="7" fill="#85BBF0" stroke="#5D9AD4" stroke-width="1.6"/><circle cx="192" cy="12" r="4.5" fill="${stBadge(u.state)}" stroke="#fff"/><text x="12" y="21" font-size="12" font-weight="700" fill="#0f172a">${esc(trim(u.id+' '+u.title,22))}</text><text x="12" y="39" font-size="10.5" fill="#1e3a5f">[Component] 点击聚焦</text></g>`;
  });
  if(!ups.length)svg+=`<text x="120" y="${cy}" text-anchor="middle" fill="#94a3b8" font-size="12">无上游模块（入口层）</text>`;
  rightList.forEach((it,i)=>{
    const d=it.m,y=50+i*68+((rows-rightList.length)*34);
    const st=it.kind==='added'?'#10b981':it.kind==='removed'?'#e11d48':'#707070';
    const dash=it.kind==='added'?'':' stroke-dasharray="5,3"';
    const mk=it.kind==='added'?'l3-add':it.kind==='removed'?'l3-del':'l3-arr';
    svg+=`<path d="M${cx+cw} ${cy} C740 ${cy}, 750 ${y+26}, 806 ${y+26}" fill="none" stroke="${st}" stroke-width="${it.kind==='normal'?1.5:2.2}"${dash} marker-end="url(#${mk})"/>`;
    svg+=`<g class="graph-node" data-focus="${esc(d.id)}" transform="translate(808,${y})"><rect width="206" height="52" rx="7" fill="#85BBF0" stroke="${it.kind==='added'?'#10b981':it.kind==='removed'?'#e11d48':'#5D9AD4'}" stroke-width="1.8"/><circle cx="192" cy="12" r="4.5" fill="${stBadge(d.state)}" stroke="#fff"/><text x="12" y="21" font-size="12" font-weight="700" fill="#0f172a">${esc(trim(d.id+' '+d.title,22))}</text><text x="12" y="39" font-size="10.5" fill="#1e3a5f">${it.kind==='added'?'+ 新增依赖':it.kind==='removed'?'- 删除依赖':'[Component] 点击聚焦'}</text></g>`;
  });
  if(!rightList.length)svg+=`<text x="910" y="${cy}" text-anchor="middle" fill="#94a3b8" font-size="12">无下游依赖（叶子层）</text>`;
  svg+=`<g transform="translate(${cx},${cyTop})"><rect width="${cw}" height="${ch}" rx="10" fill="#438DD5" stroke="#08427B" stroke-width="2.2"/>`;
  svg+=`<circle cx="${cw-16}" cy="16" r="5.5" fill="${stBadge(m.state)}" stroke="#fff" stroke-width="1.5"/>`;
  svg+=`<text x="16" y="28" fill="#fff" font-size="15" font-weight="700">${esc(trim(m.id+' '+m.title,28))}</text>`;
  svg+=`<text x="16" y="46" fill="#dbeafe" font-size="11">[Component${m.core?' · Core':''}] 扇入 ${m.fanIn} · 扇出 ${m.fanOut} · 不稳定度 ${Number(m.instability||0).toFixed(2)}</text>`;
  svg+=`<text x="16" y="68" fill="#eff6ff" font-size="11.5">${esc(trim(m.desc||'模块职责见详情抽屉',36))}</text>`;
  svg+=`<text x="16" y="92" fill="#bfdbfe" font-size="11">对外接口（点击下钻 L4）：</text>`;
  (m.interfaces||[]).forEach((fid,idx)=>{
    const bx=16+(idx%3)*98,by=102+Math.floor(idx/3)*26;
    svg+=`<g class="l3-if-pill" data-if="${esc(fid)}" style="cursor:pointer" transform="translate(${bx},${by})"><rect width="90" height="21" rx="5" fill="#85BBF0" stroke="#fff"/><text x="45" y="14" text-anchor="middle" fill="#0f172a" font-size="10.5" font-weight="700">${esc(fid)}</text></g>`;
  });
  if(!(m.interfaces||[]).length)svg+=`<text x="16" y="114" fill="#dbeafe" font-size="11">无直接导出接口</text>`;
  svg+=`</g></svg>`;
  wrap.innerHTML=svg;
  wrap.querySelectorAll('[data-focus]').forEach(g=>g.addEventListener('click',()=>{if(modById[g.dataset.focus]){curMod=g.dataset.focus;renderL3Mod();}}));
  wrap.querySelectorAll('.l3-if-pill').forEach(g=>g.addEventListener('click',()=>{curIf=g.dataset.if;setC4('l4');}));
  const rFlows=(ARCH.flows||[]).filter(f=>(f.stepsText||'').includes(m.id)||(m.interfaces||[]).some(i=>(f.stepsText||'').includes(i)));
  const rExts=(ARCH.exts||[]).filter(e=>(e.closed||[]).includes(m.id)||(m.interfaces||[]).includes(e.interface));
  const rAdrs=(ARCH.adrs||[]).filter(a=>(a.relates||[]).includes(m.id)||(m.interfaces||[]).some(i=>(a.relates||[]).includes(i)));
  rel.innerHTML=`<div class="card"><h3>关联流程 (${rFlows.length})</h3>${rFlows.map(f=>`<div class="muted"><strong>${esc(f.id)}</strong> ${esc(f.title)}</div>`).join('')||'<p class="muted">无</p>'}</div>`+
    `<div class="card"><h3>关联扩展点 (${rExts.length})</h3>${rExts.map(e=>`<div class="muted"><strong>${esc(e.id)}</strong> ${esc(e.title)} (IF:${esc(e.interface)})</div>`).join('')||'<p class="muted">无</p>'}</div>`+
    `<div class="card"><h3>关联架构决策 (${rAdrs.length})</h3>${rAdrs.map(a=>`<div class="muted"><strong>${esc(a.id)}</strong> ${esc(a.title)}</div>`).join('')||'<p class="muted">无</p>'}</div>`;
}

const flowSel=document.getElementById('l3-flow-sel');
(ARCH.flows||[]).forEach(f=>{const o=document.createElement('option');o.value=f.id;o.textContent=`${f.id} ${f.title}`;flowSel.appendChild(o);});
flowSel.addEventListener('change',renderL3Flow);
function renderL3Flow(){
  const wrap=document.getElementById('l3-flow-svg');
  const f=(ARCH.flows||[]).find(x=>x.id===flowSel.value)||(ARCH.flows||[])[0];
  if(!f){wrap.innerHTML='<p class="muted">暂无调用流程</p>';return;}
  const steps=f.steps||[];
  const h=Math.max(160,steps.length*66+60),w=920;
  let svg=`<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}" class="c4-svg"><defs><marker id="fl-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#1168BD"/></marker></defs>`;
  steps.forEach((st,i)=>{
    const [caller,iface]=st.split('->').map(s=>s.trim());
    const targetMod=(ifById[iface]?.module)||'';
    const y=24+i*62;
    svg+=`<text x="20" y="${y+26}" fill="#475569" font-size="12" font-weight="700">#${i+1}</text>`;
    svg+=`<rect x="54" y="${y}" width="210" height="44" rx="7" fill="#85BBF0" stroke="#5D9AD4"/><text x="159" y="${y+26}" text-anchor="middle" fill="#0f172a" font-size="12" font-weight="700">${esc(caller+(modById[caller]?' '+modById[caller].title:''))}</text>`;
    svg+=`<line x1="264" y1="${y+22}" x2="620" y2="${y+22}" stroke="#1168BD" stroke-width="1.8" stroke-dasharray="5,3" marker-end="url(#fl-arr)"/>`;
    svg+=`<rect x="372" y="${y+9}" width="144" height="26" rx="13" fill="#fff" stroke="#438DD5"/><text x="444" y="${y+26}" text-anchor="middle" fill="#08427B" font-size="11.5" font-weight="700">${esc(iface)}</text>`;
    svg+=`<rect x="626" y="${y}" width="250" height="44" rx="7" fill="#438DD5" stroke="#08427B"/><text x="751" y="${y+26}" text-anchor="middle" fill="#fff" font-size="12" font-weight="700">${esc(targetMod?(targetMod+' '+(modById[targetMod]?.title||'')):iface)}</text>`;
  });
  svg+=`</svg>`;wrap.innerHTML=svg;
}

const extSel=document.getElementById('l3-ext-sel');
(ARCH.exts||[]).forEach(e=>{const o=document.createElement('option');o.value=e.id;o.textContent=`${e.id} ${e.title}`;extSel.appendChild(o);});
extSel.addEventListener('change',renderL3Ext);
function renderL3Ext(){
  const wrap=document.getElementById('l3-ext-svg');
  const e=(ARCH.exts||[]).find(x=>x.id===extSel.value)||(ARCH.exts||[])[0];
  if(!e){wrap.innerHTML='<p class="muted">暂无扩展点</p>';return;}
  const closed=e.closed||[],paths=e.paths||[];
  const h=Math.max(220,Math.max(closed.length,paths.length)*46+110),w=960;
  let svg=`<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}" class="c4-svg">`;
  svg+=`<rect x="20" y="64" width="220" height="74" rx="8" fill="#1168BD"/><text x="130" y="94" text-anchor="middle" fill="#fff" font-size="13" font-weight="700">${esc(e.id)} ${esc(trim(e.title,14))}</text><text x="130" y="116" text-anchor="middle" fill="#dbeafe" font-size="11">场景 ${esc(e.relates)} · 接口 ${esc(e.interface)}</text>`;
  svg+=`<rect x="280" y="20" width="320" height="${h-40}" rx="10" fill="#f0fdf4" stroke="#10b981" stroke-dasharray="6,4" stroke-width="1.6"/><text x="296" y="42" fill="#065f46" font-size="12" font-weight="700">允许新增/扩展路径（Open）</text>`;
  paths.forEach((p,i)=>{svg+=`<rect x="296" y="${58+i*42}" width="288" height="32" rx="6" fill="#fff" stroke="#10b981"/><text x="308" y="${78+i*42}" fill="#065f46" font-size="11">${esc(trim(p,36))}</text>`;});
  svg+=`<rect x="630" y="20" width="300" height="${h-40}" rx="10" fill="#fff1f2" stroke="#e11d48" stroke-dasharray="6,4" stroke-width="1.6"/><text x="646" y="42" fill="#9f1239" font-size="12" font-weight="700">封闭核心模块（Closed · 禁止修改）</text>`;
  closed.forEach((c,i)=>{svg+=`<rect x="646" y="${58+i*42}" width="268" height="32" rx="6" fill="#85BBF0" stroke="#e11d48"/><text x="658" y="${78+i*42}" fill="#0f172a" font-size="11.5" font-weight="700">${esc(c+(modById[c]?' '+modById[c].title:''))}</text>`;});
  svg+=`</svg>`;wrap.innerHTML=svg;
}

const ifSearch=document.getElementById('if-search'),ifOnlyWarn=document.getElementById('if-only-warn');
ifSearch.addEventListener('input',renderL4);ifOnlyWarn.addEventListener('change',renderL4);
function renderL4(){
  const tree=document.getElementById('if-tree'),det=document.getElementById('if-detail');
  const q=ifSearch.value.trim().toLowerCase(),only=ifOnlyWarn.checked;
  const groups={};
  (ARCH.interfaces||[]).forEach(x=>{
    if(only && x.state==='approved' && !x.breaking)return;
    if(q && !(x.id+' '+x.title+' '+x.module).toLowerCase().includes(q))return;
    (groups[x.module||'其他']||=[]).push(x);
  });
  tree.innerHTML=Object.entries(groups).map(([mod,list])=>`<div class="tree-group"><div class="tree-head">${esc(mod)} ${esc(modById[mod]?.title||'')} (${list.length})</div>`+
    list.map(x=>`<button type="button" class="tree-item${x.id===curIf?' active':''}" data-if="${esc(x.id)}"><span>${esc(x.id)} ${esc(trim(x.title,16))}</span><span>${x.breaking?'<span class="badge badge-breaking">B</span>':''}</span></button>`).join('')+`</div>`).join('')||'<p class="muted">无匹配接口</p>';
  tree.querySelectorAll('[data-if]').forEach(b=>b.addEventListener('click',()=>{curIf=b.dataset.if;renderL4();}));
  const x=ifById[curIf]||Object.values(groups).flat()[0];
  if(!x){det.innerHTML='<p class="muted">暂无接口</p>';return;}
  const callers=(ARCH.flows||[]).filter(f=>(f.stepsText||'').includes(x.id));
  det.innerHTML=`<div style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:8px"><h3>${esc(x.id)} ${esc(x.title)} <span class="badge badge-${esc(x.state)}">${esc(x.state)}</span>${x.breaking?'<span class="badge badge-breaking">Breaking</span>':''}</h3>`+
    `<button type="button" id="if-back-l3">← 回到 L3 聚焦 ${esc(x.module)}</button></div>`+
    `<div class="muted" style="margin:6px 0">所属模块：<strong>${esc(x.module)}</strong> · 覆盖需求：${(x.covers||[]).join(', ')||'无'}</div>`+
    (x.signature?`<pre>${esc(x.signature)}</pre>`:'<p class="muted">无签名块</p>')+
    (x.diff&&x.diff.length?`<h4>变更差异</h4><div>${x.diff.map(l=>`<span class="${l.startsWith('+')?'diff-add':'diff-del'}">${esc(l)}</span>`).join('')}</div>`:'')+
    `<h4 style="margin-top:12px">调用流程 (${callers.length})</h4><div>${callers.map(f=>`<span class="chip">${esc(f.id)} ${esc(f.title)}</span>`).join('')||'<span class="muted">无显式流程引用</span>'}</div>`;
  document.getElementById('if-back-l3')?.addEventListener('click',()=>{curMod=x.module;setC4('l3');setL3Sub('mod');});
}

document.querySelectorAll('[data-task-mode]').forEach(b=>b.addEventListener('click',()=>{
  const all=b.dataset.taskMode==='all';
  document.querySelectorAll('[data-task-mode]').forEach(x=>x.classList.toggle('active',x===b));
  document.getElementById('task-svg-active').style.display=all?'none':'block';
  document.getElementById('task-svg-all').style.display=all?'block':'none';
}));

const prdSearch=document.getElementById('prd-search');
let curPrd=(PRD||[]).find(r=>r.state!=='approved')?.id||(PRD||[])[0]?.id||'';
function renderPRD(){
  const listEl=document.getElementById('prd-list'),svgEl=document.getElementById('prd-focus-svg');
  const q=(prdSearch.value||'').trim().toLowerCase();
  const filtered=(PRD||[]).filter(r=>!q||(r.id+' '+r.title).toLowerCase().includes(q));
  listEl.innerHTML=filtered.slice(-80).reverse().map(r=>`<button type="button" class="tree-item${r.id===curPrd?' active':''}" data-prd="${esc(r.id)}"><span>${esc(r.id)} ${esc(trim(r.title,18))}</span><span class="badge badge-${esc(r.state)}">R${esc(r.release)}</span></button>`).join('')||'<p class="muted">无匹配需求</p>';
  listEl.querySelectorAll('[data-prd]').forEach(b=>b.addEventListener('click',()=>{curPrd=b.dataset.prd;renderPRD();}));
  const r=(PRD||[]).find(x=>x.id===curPrd)||filtered[0];
  if(!r){svgEl.innerHTML='<p class="muted">暂无需求</p>';return;}
  const ds=r.downstream||[];
  const designs=ds.filter(id=>!id.startsWith('T-')),tasks=ds.filter(id=>id.startsWith('T-'));
  const rows=Math.max(designs.length,tasks.length,1),h=Math.max(200,rows*42+70),w=860,cy=h/2;
  let svg=`<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}" class="c4-svg">`;
  svg+=`<rect x="18" y="${cy-38}" width="210" height="76" rx="8" fill="#1168BD"/><text x="123" y="${cy-8}" text-anchor="middle" fill="#fff" font-size="13" font-weight="700">${esc(r.id)}</text><text x="123" y="${cy+14}" text-anchor="middle" fill="#dbeafe" font-size="11">${esc(trim(r.title,18))}</text>`;
  designs.forEach((d,i)=>{const y=30+i*40;svg+=`<line x1="228" y1="${cy}" x2="320" y2="${y+16}" stroke="#707070" stroke-dasharray="4,3"/><rect x="320" y="${y}" width="210" height="32" rx="6" fill="#85BBF0" stroke="#5D9AD4"/><text x="425" y="${y+20}" text-anchor="middle" fill="#0f172a" font-size="11.5" font-weight="700">${esc(d)}</text>`;});
  tasks.forEach((tk,i)=>{const y=30+i*40;svg+=`<line x1="530" y1="${cy}" x2="620" y2="${y+16}" stroke="#707070" stroke-dasharray="4,3"/><rect x="620" y="${y}" width="210" height="32" rx="6" fill="#438DD5"/><text x="725" y="${y+20}" text-anchor="middle" fill="#fff" font-size="11.5" font-weight="700">${esc(tk)}</text>`;});
  svg+=`</svg>`;svgEl.innerHTML=svg;
}
prdSearch.addEventListener('input',renderPRD);renderPRD();

document.querySelectorAll('.filters button').forEach(b=>b.addEventListener('click',()=>{
  const only=b.dataset.filter==='pending';
  document.querySelectorAll('.filters button').forEach(x=>x.classList.toggle('active',x===b));
  document.querySelectorAll('.graph-node,.card[data-state]').forEach(el=>el.classList.toggle('dimmed',only && el.dataset.state==='approved'));
}));
const drawer=document.getElementById('drawer'),dTitle=document.getElementById('drawer-title'),dBody=document.getElementById('drawer-body');
document.getElementById('drawer-close').addEventListener('click',()=>drawer.classList.remove('open'));
function openDrawer(id){
  const info=DETAILS[id];dTitle.textContent=id+(info&&info.title?' '+info.title:'');
  if(!info){dBody.textContent='无附加详情';drawer.classList.add('open');return;}
  let html='';
  for(const [k,v] of Object.entries(info)){
    if(k==='diff'||k==='title'||v===null||v===''||(Array.isArray(v)&&!v.length))continue;
    html+='<p><strong>'+esc(k)+'</strong>: '+esc(Array.isArray(v)?v.join(', '):String(v))+'</p>';
  }
  if(info.diff&&info.diff.length){html+='<h4>变更差异</h4><div>'+info.diff.map(l=>'<span class="'+(l.startsWith('+')?'diff-add':'diff-del')+'">'+esc(l)+'</span>').join('')+'</div>';}
  dBody.innerHTML=html;drawer.classList.add('open');
}
document.querySelectorAll('#tab-tasks .graph-node, #l3-full .graph-node').forEach(g=>g.addEventListener('click',()=>openDrawer(g.dataset.nodeId)));
document.getElementById('copy-cmd').addEventListener('click',()=>{const txt=document.getElementById('approve-cmd').textContent;if(navigator.clipboard)navigator.clipboard.writeText(txt);});

setC4(ARCH.initialLevel||'l1');
if((ARCH.initialFocus||'').startsWith('FLOW-')){flowSel.value=ARCH.initialFocus;setL3Sub('flow');}
if((ARCH.initialFocus||'').startsWith('EXT-')){extSel.value=ARCH.initialFocus;setL3Sub('ext');}
