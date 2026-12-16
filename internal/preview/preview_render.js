function cleanMd(s){
  return String(s||'')
    .replace(/^[\s\-*•]+/,'')
    .replace(/\*\*/g,'')
    .replace(/`([^`]+)`/g,'$1')
    .replace(/^(?:C4-1\s*系统上下文|职责范围（In-Scope）|非职责边界（Out-of-Scope）)\s*[：:]\s*/,'')
    .trim();
}
function updateL2FocusOverlay(focusId){
  const root=document.getElementById('l2-svg-root');if(!root)return;
  const edgeLayer=root.querySelector('#l2-dynamic-edges');
  const nodes=root.querySelectorAll('.c4-comp');
  if(!focusId||!modById[focusId]){
    nodes.forEach(o=>o.classList.remove('dimmed','hl-up','hl-down','hl-self','hl-pinned'));
    if(edgeLayer)edgeLayer.innerHTML='';
    return;
  }
  const m=modById[focusId],up=new Set(m.callers||[]),dn=new Set(m.depends||[]),coords={};
  nodes.forEach(o=>{
    const oid=o.dataset.nodeId;
    coords[oid]={x:+o.dataset.x,y:+o.dataset.y,w:+o.dataset.w,h:+o.dataset.h,mx:+o.dataset.x+(+o.dataset.w)/2,my:+o.dataset.y+(+o.dataset.h)/2};
    o.classList.remove('dimmed','hl-up','hl-down','hl-self','hl-pinned');
    if(oid===focusId){o.classList.add('hl-self');if(oid===l2PinnedMod)o.classList.add('hl-pinned');}
    else if(up.has(oid))o.classList.add('hl-up');
    else if(dn.has(oid))o.classList.add('hl-down');
    else o.classList.add('dimmed');
  });
  if(!edgeLayer)return;
  const dark=isDark();let edges='';
  const drawEdge=(fromId,toId,color,marker,label)=>{
    const a=coords[fromId],b=coords[toId];if(!a||!b)return;
    const dy=b.my-a.my,x1=a.mx,y1=dy>=0?a.y+a.h:a.y,x2=b.mx,y2=dy>=0?b.y:b.y+b.h;
    const cy1=y1+(y2-y1)*0.45,cy2=y2-(y2-y1)*0.45,mx=(x1+x2)/2,my=(y1+y2)/2;
    edges+=`<path d="M${x1} ${y1} C${x1} ${cy1},${x2} ${cy2},${x2} ${y2}" fill="none" stroke="${color}" stroke-width="2.2" marker-end="url(#${marker})"/>`;
    if(label){
      const lw=Math.max(54,label.length*7.2+14);
      edges+=`<rect x="${mx-lw/2}" y="${my-9}" width="${lw}" height="18" rx="4" fill="${dark?'#101724':'#FFFFFF'}" stroke="${color}" stroke-width="1.3"/><text x="${mx}" y="${my+3.5}" text-anchor="middle" fill="${color}" font-size="10" font-weight="700">${esc(label)}</text>`;
    }
  };
  (m.callers||[]).forEach(uid=>{
    const calls=(modById[uid]?.depCalls||{})[focusId]||[];
    drawEdge(uid,focusId,'#1168BD','l2-arr-up',calls.map(c=>c.id).slice(0,2).join(',')||'calls');
  });
  (m.depends||[]).forEach(did=>{
    const calls=(m.depCalls||{})[did]||[];
    drawEdge(focusId,did,'#047857','l2-arr-dn',calls.map(c=>c.id).slice(0,2).join(',')||'uses');
  });
  edgeLayer.innerHTML=edges;
}

function renderL3ModSVG(){
  const m=modById[curMod];if(!m)return'<div class="state-empty">暂无模块</div>';
  const dark=isDark(),compFill=dark?'#7AB6EE':'#85BBF0',contFill='#438DD5',bndStr=dark?'#64748B':'#666666';
  const bndBg=dark?'rgba(16,23,36,0.78)':'rgba(255,255,255,0.88)',pillBg=dark?'#101724':'#FFFFFF';
  const ups=(m.callers||[]).map(id=>modById[id]).filter(Boolean);
  const dns=(m.depends||[]).map(id=>modById[id]).filter(Boolean);
  const added=new Set(m.addedDeps||[]),removed=m.removedDeps||[];
  const rightList=[...dns.map(x=>({m:x,kind:added.has(x.id)?'added':'normal'})),...removed.map(id=>({m:modById[id]||{id,title:'已移除依赖',state:'invalidated'},kind:'removed'}))];
  const rows=Math.max(ups.length,rightList.length,1),h=Math.max(400,rows*84+120),w=1220,cy=h/2;
  const cx=425,cw=370,ifRows=Math.max(1,Math.ceil((m.interfaces||[]).length/2)),ch=Math.max(228,150+ifRows*30),cyTop=cy-ch/2;
  const cleanResp=cleanMd(m.resp||m.desc||'');
  const cleanNon=cleanMd((m.nonResp||[]).find(x=>!/职责范围/.test(x))||(m.nonResp||[])[0]||'见右侧检查器');
  let s=`<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}"><defs>`+
    `<marker id="l3-up" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6.5" markerHeight="6.5" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#1168BD"/></marker>`+
    `<marker id="l3-dn" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6.5" markerHeight="6.5" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#047857"/></marker>`+
    `<marker id="l3-del" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6.5" markerHeight="6.5" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#BE123C"/></marker></defs>`+
    `<text x="128" y="28" text-anchor="middle" fill="#1168BD" font-size="12.5" font-weight="800">← 上游调用方（${ups.length}）</text>`+
    `<text x="1092" y="28" text-anchor="middle" fill="#047857" font-size="12.5" font-weight="800">下游依赖与接口用途（${rightList.length}）→</text>`+
    `<rect x="${cx-20}" y="${cyTop-20}" width="${cw+40}" height="${ch+54}" rx="14" fill="${bndBg}" stroke="${bndStr}" stroke-width="1.8" stroke-dasharray="8,6"/>`+
    `<text x="${cx-6}" y="${cyTop+ch+22}" fill="${dark?'#CBD5E1':'#334155'}" font-size="11.5" font-weight="800">${esc(m.id)} 职责边界 [C4-3]</text>`;
  ups.forEach((u,i)=>{
    const y=54+i*82+((rows-ups.length)*41),calls=(u.depCalls||{})[m.id]||[],callLbl=calls.map(c=>c.id).slice(0,2).join(', ')||'calls',mx=324,my=(y+32+cy)/2;
    s+=`<path d="M236 ${y+32} C310 ${y+32},330 ${cy},${cx} ${cy}" fill="none" stroke="#1168BD" stroke-width="1.8" stroke-dasharray="6,4" marker-end="url(#l3-up)"/>`+
      `<rect x="${mx-48}" y="${my-10}" width="96" height="20" rx="10" fill="${pillBg}" stroke="#1168BD" stroke-width="1.2"/><text x="${mx}" y="${my+3.5}" text-anchor="middle" fill="#1168BD" font-size="10" font-weight="800">${esc(trim(callLbl,14))}</text>`+
      `<g class="c4-node c4-focus-jump" data-mod="${esc(u.id)}" transform="translate(18,${y})"><rect class="node-box" width="218" height="64" rx="8" fill="${compFill}" stroke="#1168BD" stroke-width="1.8"/><circle cx="202" cy="14" r="4.8" fill="${stColor(u.state)}" stroke="#FFFFFF"/><text x="12" y="23" fill="#081E38" font-size="12.5" font-weight="800">${esc(trim(u.id+' '+u.title,19))}</text><text x="12" y="42" fill="#1E3A5F" font-size="10.5">调用：${esc(trim(calls.map(c=>c.id+' '+c.reason).join('·')||'入口',21))}</text></g>`;
  });
  if(!ups.length)s+=`<text x="128" y="${cy}" text-anchor="middle" fill="#707070" font-size="12.5">无上游调用方（入口层）</text>`;
  rightList.forEach((it,i)=>{
    const d=it.m,y=54+i*82+((rows-rightList.length)*41),calls=(m.depCalls||{})[d.id]||[];
    const col=it.kind==='removed'?'#BE123C':'#047857',mk=it.kind==='removed'?'l3-del':'l3-dn',dash=it.kind==='added'?'':' stroke-dasharray="6,4"';
    const callIds=it.kind==='added'?'+ 新增':it.kind==='removed'?'- 删除':(calls.map(c=>c.id).slice(0,2).join(', ')||'uses');
    const why=calls.map(c=>c.reason).slice(0,2).join(' / ')||d.title,mx=890,my=(y+32+cy)/2;
    s+=`<path d="M${cx+cw} ${cy} C875 ${cy},905 ${y+32},982 ${y+32}" fill="none" stroke="${col}" stroke-width="1.9"${dash} marker-end="url(#${mk})"/>`+
      `<rect x="${mx-54}" y="${my-10}" width="108" height="20" rx="10" fill="${pillBg}" stroke="${col}" stroke-width="1.2"/><text x="${mx}" y="${my+3.5}" text-anchor="middle" fill="${col}" font-size="10" font-weight="800">${esc(trim(callIds,16))}</text>`+
      `<g class="c4-node c4-focus-jump" data-mod="${esc(d.id)}" transform="translate(984,${y})"><rect class="node-box" width="218" height="64" rx="8" fill="${compFill}" stroke="${col}" stroke-width="1.8"/><circle cx="202" cy="14" r="4.8" fill="${stColor(d.state)}" stroke="#FFFFFF"/><text x="12" y="23" fill="#081E38" font-size="12.5" font-weight="800">${esc(trim(d.id+' '+d.title,19))}</text><text x="12" y="42" fill="#065F46" font-size="10.5" font-weight="600">用途：${esc(trim(why,20))}</text></g>`;
  });
  if(!rightList.length)s+=`<text x="1092" y="${cy}" text-anchor="middle" fill="#707070" font-size="12.5">无下游依赖（基础叶子层）</text>`;
  const dl=wrapLines(cleanResp,26,2);
  s+=`<g class="c4-node" data-mod="${esc(m.id)}" transform="translate(${cx},${cyTop})"><rect class="node-box" width="${cw}" height="${ch}" rx="8" fill="${contFill}" stroke="#08427B" stroke-width="2.2"/><circle cx="${cw-18}" cy="18" r="5.5" fill="${stColor(m.state)}" stroke="#FFFFFF" stroke-width="1.5"/>`+
    `<text x="18" y="32" fill="#081E38" font-size="16" font-weight="800">${esc(trim(m.id+' '+m.title,26))}</text>`+
    `<text x="18" y="51" fill="#081E38" font-size="11.5">[Component${m.core?' · Core':''}] ↑${m.fanIn} ↓${m.fanOut} · I=${Number(m.instability||0).toFixed(2)}</text>`+
    `<text x="18" y="75" fill="#081E38" font-size="12" font-weight="600">职责：${esc(dl[0])}</text>`+(dl[1]?`<text x="18" y="92" fill="#081E38" font-size="12">${esc(dl[1])}</text>`:'')+
    `<text x="18" y="113" fill="#081E38" font-size="11.5" font-weight="700">边界：${esc(trim(cleanNon,26))}</text>`+
    `<text x="18" y="136" fill="#081E38" font-size="11.5" font-weight="700">对外导出接口（点击查看契约）：</text>`;
  (m.interfaces||[]).forEach((fid,idx)=>{
    const ix=ifById[fid],bx=18+(idx%2)*170,by=144+Math.floor(idx/2)*30;
    s+=`<g class="c4-node c4-if-pill" data-if="${esc(fid)}" transform="translate(${bx},${by})"><rect width="162" height="24" rx="5" fill="#FFFFFF" stroke="#08427B" stroke-width="1.4"/><text x="8" y="16" fill="#08427B" font-size="10.5" font-weight="800">${esc(fid)}</text><text x="58" y="16" fill="#1E293B" font-size="10.5" font-weight="600">${esc(trim(ix?.title||'',11))}</text></g>`;
  });
  if(!(m.interfaces||[]).length)s+=`<text x="18" y="156" fill="#081E38" font-size="11.5">无直接导出接口</text>`;
  return s+`</g></svg>`;
}

function renderSequenceSVG(){
  const f=(ARCH.flows||[]).find(x=>x.id===curFlow)||(ARCH.flows||[])[0];
  if(!f)return'<div class="state-empty">暂无调用流程</div>';
  const dark=isDark(),steps=f.steps||[],parts=[];
  const addP=p=>{if(p&&!parts.includes(p))parts.push(p);};
  const parsed=steps.map(st=>{
    if(st.includes('=>')){
      const[l,r]=st.split('=>').map(x=>x.trim());
      const isPub=l.startsWith('MOD-')&&r.startsWith('EVT-');
      return{async:true,from:l,to:r,evt:isPub?r:l,kind:isPub?'pub':'sub'};
    }
    const[caller,iface]=st.split('->').map(x=>x.trim());
    return{async:false,from:caller,to:ifById[iface]?.module||iface,iface};
  });
  parsed.forEach(p=>{addP(p.from);addP(p.to);});
  if(!parts.length)return'<div class="state-empty">该流程无步骤</div>';
  const colW=210,padX=56,topY=58,boxW=168,boxH=54,stepH=68;
  const w=Math.max(820,padX*2+parts.length*colW),h=topY+boxH+parsed.length*stepH+74,px={};
  parts.forEach((p,i)=>px[p]=padX+i*colW+colW/2);
  const relC=dark?'#58A6EE':'#1168BD',retC=dark?'#94A3B8':'#707070',pillBg=dark?'#0F1A2B':'#FFFFFF';
  let s=`<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}"><defs>`+
    `<marker id="seq-c" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="${relC}"/></marker>`+
    `<marker id="seq-r" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6.5" markerHeight="6.5" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="${retC}"/></marker>`+
    `<marker id="seq-async" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto"><path d="M1 1 L9 5 L1 9" fill="none" stroke="var(--color-evt)" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></marker></defs>`+
    `<rect x="14" y="10" width="${w-28}" height="${h-20}" rx="12" fill="${dark?'#0F1A2B':'#FFFFFF'}" stroke="${dark?'#64748B':'#666666'}" stroke-width="1.6" stroke-dasharray="8,6"/>`+
    `<path d="M14 10 H360 L344 40 H14 Z" fill="#08427B"/><text x="28" y="30" fill="#FFFFFF" font-size="12.5" font-weight="800">sd ${esc(f.id)} · ${esc(trim(f.title,22))}</text>`+
    `<text x="${w-28}" y="30" text-anchor="end" fill="${dark?'#94A3B8':'#475569'}" font-size="11">关联需求：${esc((f.covers||[]).join(', ')||'通用流程')} · [Sequence]</text>`;
  parts.forEach((p,idx)=>{
    const x=px[p];
    if(p.startsWith('EVT-')){
      const ev=evtById[p];
      s+=`<line x1="${x}" y1="${topY+boxH}" x2="${x}" y2="${h-26}" stroke="var(--color-evt-border)" stroke-width="1.6" stroke-dasharray="4,4"/>`+
        `<g class="c4-node c4-evt-pill seq-evt-node" data-evt="${esc(p)}" tabindex="0" role="button" aria-label="${esc(p+' '+(ev?ev.title:'领域事件'))}" transform="translate(${x-boxW/2},${topY})"><rect class="node-box seq-evt-box" width="${boxW}" height="${boxH}" rx="8"/><text class="seq-evt-fg" x="${boxW/2}" y="22" text-anchor="middle" font-size="12" font-weight="800">⇄ ${esc(p)}</text><text class="seq-evt-fg" x="${boxW/2}" y="40" text-anchor="middle" font-size="10.5">${esc(trim(ev?ev.title:'领域事件',14))}</text></g>`;
      return;
    }
    const m=modById[p],fill=idx===0?'#1168BD':'#85BBF0',fg=idx===0?'#FFFFFF':'#081E38',sub=idx===0?'#DBEAFE':'#1E3A5F';
    s+=`<line x1="${x}" y1="${topY+boxH}" x2="${x}" y2="${h-26}" stroke="${dark?'#475E7E':'#94A3B8'}" stroke-width="1.6" stroke-dasharray="6,5"/>`+
      `<g class="c4-node c4-focus-jump" data-mod="${esc(p)}" transform="translate(${x-boxW/2},${topY})"><rect class="node-box" width="${boxW}" height="${boxH}" rx="8" fill="${fill}" stroke="#08427B" stroke-width="1.8"/><text x="${boxW/2}" y="23" text-anchor="middle" fill="${fg}" font-size="12.5" font-weight="800">${esc(p)}</text><text x="${boxW/2}" y="41" text-anchor="middle" fill="${sub}" font-size="10.5">${esc(trim(m?m.title:'参与者',14))}</text></g>`;
  });
  parsed.forEach((p,i)=>{
    const x1=px[p.from],x2=px[p.to],y=topY+boxH+34+i*stepH;
    if(p.async){
      const ev=evtById[p.evt],lbl=`${i+1}. [${p.kind}] ${p.evt}${ev?' '+ev.title:''}`;
      s+=`<rect class="seq-evt-act" x="${x2-5}" y="${y-4}" width="10" height="24" rx="3"/>`;
      const dir=x2>=x1?1:-1,sx=x1+dir*5,ex=x2-dir*7,mx=(sx+ex)/2,lw=Math.min(Math.max(110,Math.abs(ex-sx)-16),Math.max(110,lbl.length*7.8+20));
      s+=`<line class="seq-async-line" x1="${sx}" y1="${y}" x2="${ex}" y2="${y}" marker-end="url(#seq-async)"/>`+
        `<g class="c4-node c4-evt-pill" data-evt="${esc(p.evt)}" tabindex="0" role="button" aria-label="${esc(lbl)}"><rect class="seq-async-pill-bg" x="${mx-lw/2}" y="${y-22}" width="${lw}" height="20" rx="10"/><text class="seq-async-pill-fg" x="${mx}" y="${y-8}" text-anchor="middle" font-size="10.5" font-weight="800">${esc(trim(lbl,24))}</text></g>`;
      return;
    }
    const ix=ifById[p.iface],lbl=`${i+1}. ${p.iface} ${ix?ix.title:''}`;
    s+=`<rect x="${x2-5}" y="${y-4}" width="10" height="32" rx="3" fill="#438DD5" stroke="#08427B" stroke-width="1.2"/>`;
    if(x1===x2){
      s+=`<path d="M${x1+5} ${y} H${x1+56} V${y+22} H${x1+7}" fill="none" stroke="${relC}" stroke-width="2" marker-end="url(#seq-c)"/><text x="${x1+62}" y="${y+14}" fill="${relC}" font-size="11" font-weight="800">${esc(trim(lbl,22))}</text>`;
    }else{
      const dir=x2>x1?1:-1,sx=x1+dir*5,ex=x2-dir*7,mx=(sx+ex)/2,lw=Math.min(Math.abs(ex-sx)-16,Math.max(110,lbl.length*8+20));
      s+=`<line x1="${sx}" y1="${y}" x2="${ex}" y2="${y}" stroke="${relC}" stroke-width="2" marker-end="url(#seq-c)"/>`+
        `<g class="c4-node c4-if-pill" data-if="${esc(p.iface)}"><rect x="${mx-lw/2}" y="${y-22}" width="${lw}" height="20" rx="6" fill="${pillBg}" stroke="${relC}" stroke-width="1.2"/><text x="${mx}" y="${y-8}" text-anchor="middle" fill="${relC}" font-size="10.5" font-weight="800">${esc(trim(lbl,22))}</text></g>`+
        `<line x1="${ex}" y1="${y+24}" x2="${sx}" y2="${y+24}" stroke="${retC}" stroke-width="1.3" stroke-dasharray="4,3" marker-end="url(#seq-r)"/>`;
    }
  });
  return s+`</svg>`;
}

function renderExtSVG(){
  const e=(ARCH.exts||[]).find(x=>x.id===curExt)||(ARCH.exts||[])[0];
  if(!e)return'<div class="state-empty">暂无扩展点</div>';
  const dark=isDark(),closed=e.closed||[],paths=e.paths||[],h=Math.max(260,Math.max(closed.length,paths.length)*48+110),w=980;
  return `<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}">`+
    `<rect x="20" y="${h/2-46}" width="236" height="92" rx="10" fill="#1168BD" stroke="#0E5AA7" stroke-width="2"/><text x="138" y="${h/2-12}" text-anchor="middle" fill="#FFFFFF" font-size="14" font-weight="800">${esc(e.id)} ${esc(trim(e.title,12))}</text><text x="138" y="${h/2+8}" text-anchor="middle" fill="#DBEAFE" font-size="11">[Extension Point · OCP]</text><text x="138" y="${h/2+28}" text-anchor="middle" fill="#EFF6FF" font-size="11.5">接口 ${esc(e.interface)} · ${esc(e.relates)}</text>`+
    `<rect x="292" y="20" width="330" height="${h-40}" rx="12" fill="${dark?'#063326':'#ECFDF5'}" stroke="#047857" stroke-dasharray="7,5" stroke-width="1.8"/><text x="310" y="46" fill="${dark?'#34D399':'#047857'}" font-size="12.5" font-weight="800">+ 允许扩展路径（Open）</text>`+
    paths.map((p,i)=>`<rect x="310" y="${64+i*44}" width="294" height="34" rx="7" fill="${dark?'#0F1A2B':'#FFFFFF'}" stroke="#047857"/><text x="322" y="${85+i*44}" fill="${dark?'#34D399':'#047857'}" font-size="11">${esc(trim(p,36))}</text>`).join('')+
    `<rect x="650" y="20" width="310" height="${h-40}" rx="12" fill="${dark?'#450A19':'#FFE4E6'}" stroke="#BE123C" stroke-dasharray="7,5" stroke-width="1.8"/><text x="668" y="46" fill="${dark?'#FB7185':'#BE123C'}" font-size="12.5" font-weight="800">✕ 封闭核心模块（Closed）</text>`+
    closed.map((c,i)=>`<g class="c4-node c4-focus-jump" data-mod="${esc(c)}"><rect class="node-box" x="668" y="${64+i*44}" width="274" height="34" rx="7" fill="#85BBF0" stroke="#BE123C" stroke-width="1.6"/><text x="680" y="${85+i*44}" fill="#081E38" font-size="12" font-weight="800">${esc(c+(modById[c]?' '+modById[c].title:''))}</text></g>`).join('')+`</svg>`;
}

function renderPRDFocusSVG(){
  const r=prdById[curPrd]||(PRD||[])[0];if(!r)return'<div class="state-empty">暂无需求</div>';
  const dark=isDark(),rel=dark?'#94A3B8':'#707070',ds=r.downstream||[],designs=ds.filter(id=>!id.startsWith('T-')),tasks=ds.filter(id=>id.startsWith('T-'));
  const rows=Math.max(designs.length,tasks.length,1),h=Math.max(300,rows*52+100),w=1000,cy=h/2,designPos={},taskPos={};
  designs.forEach((d,i)=>{const y=52+i*48+((rows-designs.length)*24);designPos[d]={x:368,y,cy:y+19};});
  tasks.forEach((tk,i)=>{const y=52+i*48+((rows-tasks.length)*24);taskPos[tk]={x:734,y,cy:y+19};});
  let s=`<svg viewBox="0 0 ${w} ${h}" width="${w}" height="${h}"><defs><marker id="pr-a" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6.5" markerHeight="6.5" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="${rel}"/></marker></defs>`+
    `<text x="135" y="28" text-anchor="middle" fill="${dark?'#94A3B8':'#475569'}" font-size="12" font-weight="800">需求定义 [Requirement]</text>`+
    `<text x="488" y="28" text-anchor="middle" fill="${dark?'#94A3B8':'#475569'}" font-size="12" font-weight="800">架构设计元素 (${designs.length})</text>`+
    `<text x="854" y="28" text-anchor="middle" fill="${dark?'#94A3B8':'#475569'}" font-size="12" font-weight="800">实现任务 (${tasks.length})</text>`+
    `<rect x="20" y="${cy-46}" width="230" height="92" rx="10" fill="#1168BD" stroke="#0E5AA7" stroke-width="2"/><text x="135" y="${cy-12}" text-anchor="middle" fill="#FFFFFF" font-size="15" font-weight="800">${esc(r.id)}</text><text x="135" y="${cy+8}" text-anchor="middle" fill="#DBEAFE" font-size="11">[R${esc(r.release)} · ${esc(r.priority||'')}]</text><text x="135" y="${cy+28}" text-anchor="middle" fill="#EFF6FF" font-size="11.5">${esc(trim(r.title,18))}</text>`;
  designs.forEach(d=>{const dp=designPos[d];s+=`<path d="M250 ${cy} C308 ${cy},308 ${dp.cy},366 ${dp.cy}" fill="none" stroke="${rel}" stroke-width="1.6" stroke-dasharray="5,3" marker-end="url(#pr-a)"/>`;});
  tasks.forEach(tk=>{
    const tp=taskPos[tk],tObj=taskById[tk],matched=(tObj?.design||[]).filter(d=>designPos[d]);
    if(matched.length){matched.forEach(d=>{const dp=designPos[d];s+=`<path d="M608 ${dp.cy} C670 ${dp.cy},670 ${tp.cy},732 ${tp.cy}" fill="none" stroke="${rel}" stroke-width="1.6" stroke-dasharray="5,3" marker-end="url(#pr-a)"/>`;});}
    else if(designs.length){const dp=designPos[designs[0]];s+=`<path d="M608 ${dp.cy} C670 ${dp.cy},670 ${tp.cy},732 ${tp.cy}" fill="none" stroke="${rel}" stroke-width="1.3" stroke-dasharray="3,4" marker-end="url(#pr-a)"/>`;}
    else{s+=`<path d="M250 ${cy} C480 ${cy},480 ${tp.cy},732 ${tp.cy}" fill="none" stroke="${rel}" stroke-width="1.6" stroke-dasharray="5,3" marker-end="url(#pr-a)"/>`;}
  });
  designs.forEach(d=>{const dp=designPos[d],lbl=modById[d]?`${d} ${modById[d].title}`:ifById[d]?`${d} ${ifById[d].title}`:evtById[d]?`${d} ${evtById[d].title}`:d;s+=`<g class="c4-node c4-prd-jump" data-id="${esc(d)}" transform="translate(${dp.x},${dp.y})"><rect class="node-box" width="240" height="38" rx="7" fill="#85BBF0" stroke="#5D9AD4" stroke-width="1.6"/><text x="120" y="23" text-anchor="middle" fill="#081E38" font-size="11.5" font-weight="800">${esc(trim(lbl,22))}</text></g>`;});
  if(!designs.length)s+=`<text x="488" y="${cy}" text-anchor="middle" fill="${rel}" font-size="12">暂无直接关联设计元素</text>`;
  tasks.forEach(tk=>{const tp=taskPos[tk],tObj=taskById[tk];s+=`<g class="c4-node c4-task-node" data-task="${esc(tk)}" transform="translate(${tp.x},${tp.y})"><rect class="node-box" width="240" height="38" rx="7" fill="#438DD5" stroke="#08427B" stroke-width="1.6"/><text x="120" y="23" text-anchor="middle" fill="#081E38" font-size="11.5" font-weight="800">${esc(trim(tk+(tObj?' '+tObj.title:''),20))}</text></g>`;});
  if(!tasks.length)s+=`<text x="854" y="${cy}" text-anchor="middle" fill="${rel}" font-size="12">暂无关联实现任务</text>`;
  return s+`</svg>`;
}

function highlightGo(code){return esc(code).replace(/(\/\/[^\n]*)/g,'<span class="tok-cm">$1</span>').replace(/\b(func|type|struct|interface|return|error|string|bool|int|map|byte)\b/g,'<span class="tok-kw">$1</span>');}
function stColor(st){return st==='approved'?'#047857':st==='invalidated'?'#BE123C':'#D97706';}
function stBadgeHTML(st){const lbl=st==='approved'?'✓ 已批准':st==='invalidated'?'✕ 已失效':'● 待批准';return `<span class="st-tag st-tag-${esc(st||'unapproved')}">${lbl}</span>`;}
function isDark(){return document.documentElement.dataset.theme==='dark';}
function renderL4Doc(){
  const x=ifById[curIf]||(ARCH.interfaces||[])[0];
  if(!x){docL4.innerHTML='<div class="state-empty">暂无接口定义</div>';return;}
  const callers=(ARCH.flows||[]).filter(f=>(f.stepsText||'').includes(x.id));
  docL4.innerHTML=`<div class="doc-wrap-narrow"><div class="doc-sheet">`+
    `<div class="doc-sheet-head"><div class="doc-sheet-title"><h2 class="sec-h">${esc(x.id)} ${esc(x.title)}</h2>${stBadgeHTML(x.state)}${x.breaking?'<span class="badge badge-breaking">Breaking</span>':''}</div><button type="button" class="btn" id="l4-jump-l3">← 返回 C4-3 ${esc(x.module)}</button></div>`+
    `<div class="muted">所属模块：${esc(x.module)} ${esc(modById[x.module]?.title||'')} · 覆盖需求：${(x.covers||[]).join(', ')||'无'}</div>`+
    `<p class="insp-prose doc-mt-3">${esc(cleanMd(x.desc||x.title))}</p>`+
    (x.signature?`<pre class="code-block">${highlightGo(x.signature)}</pre>`:'<div class="state-empty">无签名块</div>')+
    (x.diff&&x.diff.length?`<div class="insp-block doc-mt-5"><h4>变更差异</h4><div>${x.diff.map(l=>`<span class="${l.startsWith('+')?'diff-add':'diff-del'}">${esc(l)}</span>`).join('')}</div></div>`:'')+
    `<div class="insp-block doc-mt-5"><h4>调用此接口的场景时序<span>${callers.length}</span></h4><div class="link-list">${callers.map(f=>`<button type="button" class="inline-link l4-flow-chip" data-flow="${esc(f.id)}"><span>${esc(f.id)} ${esc(f.title)}</span><span>查看时序 →</span></button>`).join('')||'<span class="muted">无显式调用流程引用</span>'}</div></div></div></div>`;
  document.getElementById('l4-jump-l3')?.addEventListener('click',()=>{curMod=x.module;c4Level='l3';l3Mode='mod';renderAll();});
  docL4.querySelectorAll('.l4-flow-chip').forEach(el=>el.addEventListener('click',()=>{curFlow=el.dataset.flow;c4Level='l3';l3Mode='flow';renderAll();}));
}

function matchQualFilter(q,query){
  if(qualFilter==='unbound'&&q.status!=='unbound')return false;
  if(qualFilter==='alert'&&q.status!=='warn'&&q.status!=='fail')return false;
  if(!query)return true;
  const hay=[q.id,q.title,q.attribute,q.priority,q.status,q.manual,...(q.fitness||[])].join(' ').toLowerCase();
  return hay.includes(query);
}

function renderQualityView(){
  if(!docQual)return;
  const qStr=(document.getElementById('qual-search')?.value||'').trim().toLowerCase();
  let visible=0;
  docQual.querySelectorAll('.qual-group').forEach(sec=>{
    let gVis=0;
    sec.querySelectorAll('.qual-card').forEach(card=>{
      const q=qualById[card.dataset.qualId],ok=q&&matchQualFilter(q,qStr);
      card.classList.toggle('hidden',!ok);
      card.classList.toggle('active',card.dataset.qualId===curQual);
      if(ok){gVis++;visible++;}
    });
    sec.classList.toggle('hidden',gVis===0);
  });
  document.getElementById('qual-empty-filter')?.classList.toggle('hidden',visible>0);
}

function renderQualityInspector(q){
  const imp=new Set(q.implicit||[]);
  const fitHTML=(q.fitness||[]).length?(q.fitness||[]).map(r=>`<code class="fit-code">${esc(r)}${imp.has(r)?' (隐式)':''}</code>`).join(' '):(q.manual?`<span class="muted">manual (${esc(q.manual)})</span>`:'<span class="muted">未绑定自动适应度函数</span>');
  const quadHTML=(q.stimulus||q.environment||q.response)?`<dl class="qual-quad"><div><dt>刺激源</dt><dd>${esc(q.stimulus||'无')}</dd></div><div><dt>环境</dt><dd>${esc(q.environment||'无')}</dd></div><div><dt>响应</dt><dd>${esc(q.response||'无')}</dd></div></dl>`:'<span class="muted">存量 NFR 未声明四元组</span>';
  const detHTML=(q.details||[]).length?`<div class="insp-block"><h4>规则诊断详情<span>${q.details.length}</span></h4>${q.details.map(d=>`<div class="muted">${esc(d)}</div>`).join('')}</div>`:'';
  return `<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${esc(q.priority||'无')}</div><div class="metric-lbl">优先级</div></div><div class="metric-cell"><div class="metric-val metric-val-text">${esc(q.type||'无')}</div><div class="metric-lbl">类型</div></div><div class="metric-cell"><div class="metric-val">${(q.fitness||[]).length}</div><div class="metric-lbl">绑定规则</div></div></div>`+
    `<div class="insp-block"><h4>质量场景四元组</h4>${quadHTML}</div>`+
    `<div class="insp-block"><h4>适应度函数绑定</h4><div class="qual-fit">${fitHTML}</div></div>`+detHTML;
}

function updateL2EvoOverlay(){
  const root=document.getElementById('l2-svg-root');
  const btn=document.getElementById('btn-evo-overlay');
  const keyEl=document.getElementById('evo-key');
  const on=!!(evoEnabled&&EVOLUTION&&EVOLUTION.available);
  if(btn){btn.classList.toggle('active',on);btn.setAttribute('aria-pressed',on?'true':'false');}
  if(keyEl)keyEl.classList.toggle('hidden',!on);
  if(!root)return;
  root.classList.toggle('evo-active',on);
  const badgeLayer=root.querySelector('#l2-evo-badges');
  const edgeLayer=root.querySelector('#l2-evo-edges');
  const nodes=root.querySelectorAll('.c4-comp');
  const coords={};
  nodes.forEach(o=>{
    o.classList.remove('evo-tier-0','evo-tier-1','evo-tier-2','evo-tier-3');
    const oid=o.dataset.nodeId;
    coords[oid]={x:+o.dataset.x,y:+o.dataset.y,w:+o.dataset.w,h:+o.dataset.h,mx:+o.dataset.x+(+o.dataset.w)/2,my:+o.dataset.y+(+o.dataset.h)/2};
    if(on){const em=evoByMod[oid];o.classList.add('evo-tier-'+(em?em.heatTier:0));}
  });
  if(!on){
    if(badgeLayer)badgeLayer.innerHTML='';
    if(edgeLayer)edgeLayer.innerHTML='';
    return;
  }
  if(badgeLayer){
    let bh='';
    nodes.forEach(o=>{
      const oid=o.dataset.nodeId,c=coords[oid],em=evoByMod[oid];if(!c||!em)return;
      const tier=em.heatTier||0,lbl=(em.hotspot?'▲ ':'')+'Δ'+em.commits;
      const bw=Math.max(40,lbl.length*7.4+12),bx=c.x+c.w-bw-8,by=c.y+c.h-22;
      bh+=`<g class="evo-badge" data-evo-mod="${esc(oid)}"><rect class="evo-badge-box evo-tier-bg-${tier}" x="${bx}" y="${by}" width="${bw}" height="17" rx="8.5"/><text class="evo-tier-fg-${tier}" x="${bx+bw/2}" y="${by+12}" text-anchor="middle" font-size="9.5" font-weight="800">${esc(lbl)}</text></g>`;
    });
    badgeLayer.innerHTML=bh;
  }
  if(edgeLayer){
    let eh='';
    (EVOLUTION.couplings||[]).forEach((cp,idx)=>{
      if(!cp.implicit&&!cp.crossOwner)return;
      const a=coords[cp.moduleA],b=coords[cp.moduleB];if(!a||!b)return;
      const dx=b.mx-a.mx,dy=b.my-a.my,dist=Math.hypot(dx,dy)||1;
      const bend=Math.min(96,Math.max(38,dist*0.24))*(idx%2===0?1:-1);
      const qx=(a.mx+b.mx)/2-(dy/dist)*bend,qy=(a.my+b.my)/2+(dx/dist)*bend;
      const lx=0.25*a.mx+0.5*qx+0.25*b.mx,ly=0.25*a.my+0.5*qy+0.25*b.my;
      const tags=[];
      if(cp.implicit)tags.push('无静态依赖');
      if(cp.crossOwner)tags.push('跨Owner');
      const lbl=`共现 ${cp.coChanges} · ${Number(cp.coupling||0).toFixed(2)}${tags.length?' · '+tags.join('/'):''}`;
      const lw=Math.max(96,lbl.length*7.2+18),cls=cp.implicit?'evo-arc evo-arc-implicit':'evo-arc evo-arc-cross';
      const d=`M${a.mx} ${a.my} Q${qx.toFixed(1)} ${qy.toFixed(1)} ${b.mx} ${b.my}`;
      eh+=`<g class="${cls}" data-coupling-idx="${idx}" tabindex="0" role="button" aria-label="${esc(cp.moduleA+' 与 '+cp.moduleB+' '+lbl)}">`+
        `<path d="${d}" fill="none" stroke="transparent" stroke-width="14"/>`+
        `<path class="evo-arc-line" d="${d}" fill="none" stroke-width="2.2" stroke-dasharray="7,4"/>`+
        `<rect class="evo-arc-pill-bg" x="${(lx-lw/2).toFixed(1)}" y="${(ly-10).toFixed(1)}" width="${lw}" height="20" rx="10" stroke-width="1.3"/>`+
        `<text class="evo-arc-pill-fg" x="${lx.toFixed(1)}" y="${(ly+3.5).toFixed(1)}" text-anchor="middle" font-size="9.5" font-weight="800">${esc(lbl)}</text></g>`;
    });
    edgeLayer.innerHTML=eh;
    edgeLayer.querySelectorAll('.evo-arc').forEach(el=>{
      const open=()=>inspectEntity('coupling',Number(el.dataset.couplingIdx));
      el.addEventListener('click',e=>{e.stopPropagation();open();});
      el.addEventListener('keydown',e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();open();}});
    });
  }
}

function renderModEvolutionSection(id){
  if(!EVOLUTION||!EVOLUTION.available){
    return `<div class="insp-block"><h4>演进与认知负载事实</h4><div class="muted">${esc(EVOLUTION?.insufficientReason||'暂无演进数据')}</div></div>`;
  }
  const em=evoByMod[id];
  if(!em)return'';
  const trig=em.triggers&&em.triggers.length?`<div class="evo-trigger-box"><strong>▲ 达到热点与结构承载阈值（不打分，仅列事实）</strong><ul>${em.triggers.map(x=>`<li>${esc(x)}</li>`).join('')}</ul></div>`:'';
  const pairs=(EVOLUTION.couplings||[]).map((c,i)=>({c,i})).filter(x=>x.c.moduleA===id||x.c.moduleB===id);
  const pairHTML=pairs.length?`<div class="insp-list">${pairs.map(({c,i})=>{
    const other=c.moduleA===id?c.moduleB:c.moduleA;
    const tags=(c.implicit?'无静态依赖':'')+(c.implicit&&c.crossOwner?' · ':'')+(c.crossOwner?'跨 Owner':'');
    return `<div class="insp-row insp-coupling" data-coupling-idx="${i}"><div class="insp-row-head"><span>┄ ${esc(other)} ${esc(modById[other]?.title||'')}</span><span class="insp-row-action">共现 ${c.coChanges} · ${Number(c.coupling||0).toFixed(2)}</span></div><div class="insp-row-sub">${tags||'有静态依赖且同 Owner'}</div></div>`;
  }).join('')}</div>`:'<span class="muted">窗口内无达到阈值的变更共现对</span>';
  return `<div class="insp-block"><h4>演进与认知负载事实<span>近 ${EVOLUTION.windowCommits} 次提交</span></h4>`+
    `<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${em.commits}</div><div class="metric-lbl">窗口变更</div></div><div class="metric-cell"><div class="metric-val">${em.tasks}</div><div class="metric-lbl">触达任务</div></div><div class="metric-cell"><div class="metric-val">${em.linesChanged}</div><div class="metric-lbl">增删行数</div></div></div>`+
    `<div class="muted">非测试文件 ${em.nonTestFiles} · 代码行数 ${em.loc} · 30天拦截 ${em.blocks30d} · 作者 ${em.authors} · Owner ${esc((em.owners||[]).join(', ')||'未声明')}</div>`+
    trig+`</div><div class="insp-block"><h4>关联变更共现对<span>${pairs.length}</span></h4>${pairHTML}</div>`;
}

function renderCouplingInspector(idx){
  const c=(EVOLUTION.couplings||[])[idx];if(!c)return'<div class="state-empty">未找到共现记录</div>';
  const ma=evoByMod[c.moduleA],mb=evoByMod[c.moduleB];
  const tags=[];
  if(c.implicit)tags.push('<span class="badge badge-evo">无静态依赖 (implicit)</span>');
  if(c.crossOwner)tags.push('<span class="badge badge-q-warn">跨 Owner (crossOwner)</span>');
  if(!tags.length)tags.push('<span class="badge badge-approved">已声明静态依赖且同 Owner</span>');
  const modRow=(id,em)=>`<div class="insp-row insp-mod" data-mod="${esc(id)}"><div class="insp-row-head"><span>${esc(id)} ${esc(modById[id]?.title||'')}</span><span class="insp-row-action">聚焦 →</span></div><div class="insp-row-sub">变更 ${em?em.commits:0} 次 · 文件 ${em?em.nonTestFiles:0} · 30天拦截 ${em?em.blocks30d:0} · Owner ${esc((em?.owners||[]).join(', ')||'未声明')}</div></div>`;
  return `<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${c.coChanges}</div><div class="metric-lbl">共现次数</div></div><div class="metric-cell"><div class="metric-val">${Number(c.coupling||0).toFixed(2)}</div><div class="metric-lbl">耦合度</div></div><div class="metric-cell"><div class="metric-val">${EVOLUTION.samples}</div><div class="metric-lbl">有效样本</div></div></div>`+
    `<div class="insp-block"><h4>耦合特征标签</h4><div class="qual-fit">${tags.join(' ')}</div></div>`+
    `<div class="insp-block"><h4>涉及模块演进事实</h4><div class="insp-list">${modRow(c.moduleA,ma)}${modRow(c.moduleB,mb)}</div></div>`+
    `<div class="insp-block"><h4>观测口径（只列事实不打分）</h4><div class="muted">窗口：近 ${EVOLUTION.windowCommits} 次提交 · 聚合维度：${esc(EVOLUTION.by)} · 耦合度 = C_AB / min(C_A, C_B)</div></div>`;
}

function updateL2EvtOverlay(){
  const root=document.getElementById('l2-svg-root');
  const btn=document.getElementById('btn-evt-overlay');
  const keyEl=document.getElementById('evt-key');
  const on=!!(evtEnabled&&EVENTS&&EVENTS.enabled);
  if(btn){btn.classList.toggle('active',on);btn.setAttribute('aria-pressed',on?'true':'false');}
  if(keyEl)keyEl.classList.toggle('hidden',!on);
  if(!root)return;
  const edgeLayer=root.querySelector('#l2-evt-edges');
  if(!edgeLayer)return;
  if(!on){edgeLayer.innerHTML='';return;}
  const coords={};
  root.querySelectorAll('.c4-comp').forEach(o=>{
    coords[o.dataset.nodeId]={x:+o.dataset.x,y:+o.dataset.y,w:+o.dataset.w,h:+o.dataset.h,mx:+o.dataset.x+(+o.dataset.w)/2,my:+o.dataset.y+(+o.dataset.h)/2};
  });
  let eh='';
  (EVENTS.edges||[]).forEach((ed,idx)=>{
    const a=coords[ed.publisher],b=coords[ed.subscriber];if(!a||!b)return;
    const lbl=`⇄ ${ed.eventId} ${trim(ed.title,14)}`;
    const lw=Math.max(88,lbl.length*7.4+16);
    let d,lx,ly;
    if(ed.publisher===ed.subscriber){
      const sx=a.x+a.w-36,ex=a.x+a.w-12,top=a.y-46;
      d=`M${sx.toFixed(1)} ${a.y.toFixed(1)} C${(sx-18).toFixed(1)} ${top.toFixed(1)}, ${(ex+18).toFixed(1)} ${top.toFixed(1)}, ${ex.toFixed(1)} ${a.y.toFixed(1)}`;
      lx=(sx+ex)/2;ly=top-6;
    }else{
      const dx=b.mx-a.mx,dy=b.my-a.my,dist=Math.hypot(dx,dy)||1;
      const bend=Math.min(104,Math.max(42,dist*0.26))*(idx%2===0?1:-1);
      const qx=(a.mx+b.mx)/2-(dy/dist)*bend,qy=(a.my+b.my)/2+(dx/dist)*bend;
      lx=0.25*a.mx+0.5*qx+0.25*b.mx;ly=0.25*a.my+0.5*qy+0.25*b.my;
      d=`M${a.mx} ${a.my} Q${qx.toFixed(1)} ${qy.toFixed(1)} ${b.mx} ${b.my}`;
    }
    eh+=`<g class="evt-arc" data-evt-id="${esc(ed.eventId)}" tabindex="0" role="button" aria-label="${esc(ed.publisher+' => '+ed.eventId+' => '+ed.subscriber)}">`+
      `<path d="${d}" fill="none" stroke="transparent" stroke-width="14"/>`+
      `<path class="evt-arc-line" d="${d}" fill="none" stroke-width="2.2" stroke-dasharray="7,4" marker-end="url(#l2-evt-arr)"/>`+
      `<rect class="evt-arc-pill-bg" x="${(lx-lw/2).toFixed(1)}" y="${(ly-10).toFixed(1)}" width="${lw}" height="20" rx="10" stroke-width="1.3"/>`+
      `<text class="evt-arc-pill-fg" x="${lx.toFixed(1)}" y="${(ly+3.5).toFixed(1)}" text-anchor="middle" font-size="9.5" font-weight="800">${esc(lbl)}</text></g>`;
  });
  edgeLayer.innerHTML=eh;
  edgeLayer.querySelectorAll('.evt-arc').forEach(el=>{
    const open=()=>inspectEntity('evt',el.dataset.evtId);
    el.addEventListener('click',e=>{e.stopPropagation();open();});
    el.addEventListener('keydown',e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();open();}});
  });
}

function renderModEventsSection(id){
  if(!EVENTS||!EVENTS.enabled)return'';
  const pubs=(EVENTS.items||[]).filter(ev=>(ev.publishers||[]).includes(id));
  const subs=(EVENTS.items||[]).filter(ev=>(ev.subscribers||[]).includes(id));
  const row=(ev,role)=>`<div class="insp-row insp-row-evt insp-evt" data-evt="${esc(ev.id)}"><div class="insp-row-head"><span>⇄ ${esc(ev.id)} ${esc(ev.title)}</span><span class="badge badge-evt">${role}</span></div><div class="insp-row-sub">${role==='发布'?'订阅方：'+esc((ev.subscribers||[]).join(', ')||'无（孤儿）'):'发布方：'+esc((ev.publishers||[]).join(', ')||'无')}</div></div>`;
  return `<div class="insp-block"><h4>发布的领域事件<span>${pubs.length}</span></h4>${pubs.length?'<div class="insp-list">'+pubs.map(e=>row(e,'发布')).join('')+'</div>':'<span class="muted">不发布领域事件</span>'}</div>`+
    `<div class="insp-block"><h4>订阅的领域事件<span>${subs.length}</span></h4>${subs.length?'<div class="insp-list">'+subs.map(e=>row(e,'订阅')).join('')+'</div>':'<span class="muted">不订阅领域事件</span>'}</div>`;
}

function renderEvtInspector(id){
  const ev=evtById[id];if(!ev)return'<div class="state-empty">未找到领域事件</div>';
  const idRe=new RegExp('(?:^|[^A-Za-z0-9-])'+ev.id.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')+'(?:$|[^A-Za-z0-9-])');
  const rFlows=(ARCH.flows||[]).filter(f=>idRe.test(f.stepsText||''));
  const modRow=m=>m==='External'?'<div class="muted">External（外部系统）</div>':`<button type="button" class="inline-link insp-mod" data-mod="${esc(m)}"><span>${esc(m)} ${esc(modById[m]?.title||'')}</span><span>聚焦 →</span></button>`;
  return `<div class="metric-strip"><div class="metric-cell"><div class="metric-val">${(ev.publishers||[]).length}</div><div class="metric-lbl">发布方</div></div><div class="metric-cell"><div class="metric-val">${(ev.subscribers||[]).length}</div><div class="metric-lbl">订阅方</div></div><div class="metric-cell"><div class="metric-val">${rFlows.length}</div><div class="metric-lbl">异步流程</div></div></div>`+
    `<div class="insp-block"><h4>发布方模块</h4><div class="link-list">${(ev.publishers||[]).map(modRow).join('')||'<span class="muted">无</span>'}</div></div>`+
    `<div class="insp-block"><h4>订阅方模块</h4><div class="link-list">${(ev.subscribers||[]).map(modRow).join('')||'<span class="badge badge-q-warn">孤儿事件（无订阅方）</span>'}</div></div>`+
    `<div class="insp-block"><h4>元数据与追溯</h4><div class="muted">覆盖需求：${esc((ev.covers||[]).join(', ')||'无')}${ev.channel?' · 通道：'+esc(ev.channel):''}${ev.delivery?' · 投递：'+esc(ev.delivery):''}${(ev.domain||[]).length?' · 领域：'+esc(ev.domain.join(', ')):''}${(ev.exemptCycle||[]).length?' · 环豁免：'+esc(ev.exemptCycle.join(', ')):''}</div></div>`+
    (ev.signature?`<div class="insp-block"><h4>Payload 契约签名</h4><pre class="code-block">${highlightGo(ev.signature)}</pre></div>`:'')+
    (ev.diff&&ev.diff.length?`<div class="insp-block"><h4>变更差异</h4>${ev.diff.map(l=>`<span class="${l.startsWith('+')?'diff-add':'diff-del'}">${esc(l)}</span>`).join('')}</div>`:'')+
    `<div class="insp-block"><h4>关联异步流程<span>${rFlows.length}</span></h4><div class="link-list">${rFlows.map(f=>`<button type="button" class="inline-link insp-flow" data-flow="${esc(f.id)}"><span>${esc(f.id)} ${esc(f.title)}</span><span>时序 →</span></button>`).join('')||'<span class="muted">无</span>'}</div></div>`;
}
