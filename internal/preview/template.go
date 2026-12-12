package preview

import (
	"fmt"
	"html/template"
	"strings"
)

var pageTmpl = template.Must(template.New("preview").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title>
<style>
:root{--bg:#f8fafc;--card:#fff;--ink:#0f172a;--muted:#475569;--line:#e2e8f0;--brand:#2563eb;--ok:#10b981;--warn:#f59e0b;--bad:#f43f5e}
*{box-sizing:border-box}body{margin:0;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;background:var(--bg);color:var(--ink);padding-bottom:84px}
header{position:sticky;top:0;z-index:10;background:var(--card);border-bottom:1px solid var(--line);padding:12px 20px;display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.brand{display:flex;align-items:center;gap:10px;font-weight:700;font-size:15px}
.pill{font-size:12px;padding:2px 8px;border-radius:999px;background:#eff6ff;color:var(--brand);font-weight:600}
.tabs,.filters{display:flex;gap:6px;flex-wrap:wrap}
button{cursor:pointer;border:1px solid var(--line);background:var(--card);color:var(--ink);padding:6px 12px;border-radius:8px;font-size:13px;font-weight:500}
button.active{background:var(--brand);color:#fff;border-color:var(--brand)}
main{max-width:1360px;margin:0 auto;padding:18px 20px}
.tab-panel{display:none}.tab-panel.active{display:block}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(310px,1fr));gap:12px;margin-top:12px}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:14px}
.card[data-state="unapproved"]{border-left:4px solid var(--warn)}
.card[data-state="invalidated"]{border-left:4px solid var(--bad)}
.card[data-state="approved"]{border-left:4px solid var(--ok)}
.svg-wrap{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:12px;overflow:auto;margin:12px 0}
.graph-node{cursor:pointer}.graph-node:hover rect{filter:drop-shadow(0 2px 6px rgba(15,23,42,.12))}
.dimmed{opacity:.18}
.c4-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:10px;margin-bottom:12px}
.badge{display:inline-block;font-size:11px;padding:2px 6px;border-radius:6px;font-weight:600;margin-left:6px}
.badge-approved{background:#d1fae5;color:#065f46}.badge-unapproved{background:#fef3c7;color:#92400e}.badge-invalidated{background:#ffe4e6;color:#9f1239}
.badge-breaking{background:#fee2e2;color:#b91c1c}
pre{background:#0f172a;color:#e2e8f0;padding:10px;border-radius:8px;overflow:auto;font-size:12px;margin:8px 0 0}
.diff-add{color:#15803d;background:#f0fdf4;display:block;padding:1px 6px}.diff-del{color:#b91c1c;background:#fef2f2;display:block;padding:1px 6px}
.swatch{height:38px;border-radius:6px;border:1px solid var(--line);margin-bottom:6px}
.contrast-box{padding:12px;border-radius:8px;border:1px solid var(--line);font-weight:600}
aside#drawer{position:fixed;top:0;right:0;width:400px;max-width:92vw;height:100vh;background:var(--card);border-left:1px solid var(--line);box-shadow:-8px 0 24px rgba(15,23,42,.12);padding:18px;overflow:auto;transform:translateX(100%);transition:transform .18s ease;z-index:30}
aside#drawer.open{transform:translateX(0)}
footer{position:fixed;left:0;right:0;bottom:0;background:#0f172a;color:#f8fafc;padding:10px 20px;display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between;z-index:20}
footer code{background:#1e293b;padding:6px 10px;border-radius:6px;font-size:12.5px;color:#38bdf8}
.muted{color:var(--muted);font-size:12.5px}
h2{font-size:15px;margin:18px 0 8px}h3{font-size:14px;margin:0 0 6px}
</style>
</head>
<body data-active-tab="{{.ActiveTab}}">
<header>
  <div class="brand">harness 图文评审 <span class="pill">{{if .Target}}{{.Target}}{{else}}全量视图{{end}}</span> <span class="pill">待批准 {{len .PendingList}}</span></div>
  <nav class="tabs" role="tablist">
    <button type="button" data-tab="arch">架构视图</button>
    <button type="button" data-tab="tasks">任务 DAG</button>
    <button type="button" data-tab="prd">需求影响面</button>
    {{if .UI.Enabled}}<button type="button" data-tab="ui">UI Token</button>{{end}}
  </nav>
  <div class="filters">
    <button type="button" data-filter="all" class="active">全部</button>
    <button type="button" data-filter="pending">仅待批准/失效</button>
  </div>
</header>
<main>
  <section id="tab-arch" class="tab-panel">
    <div class="c4-grid">
      <div class="card"><h3>C4 L1 系统上下文</h3><p class="muted">{{.Arch.C4.L1}}</p></div>
      <div class="card"><h3>C4 L2 容器边界</h3><p class="muted">{{.Arch.C4.L2}}</p></div>
      <div class="card"><h3>C4 L3 模块层概览</h3><p class="muted">{{.Arch.C4.Summary}}</p></div>
    </div>
    <h2>模块依赖拓扑图（点击节点查看详情抽屉）</h2>
    <div class="svg-wrap">{{.Arch.GraphSVG}}</div>
    <h2>接口契约（IF）</h2>
    <div class="grid">
      {{range .Arch.Interfaces}}<article class="card if-card" data-id="{{.ID}}" data-state="{{.State}}">
        <h3>{{.ID}} {{.Title}}<span class="badge badge-{{.State}}">{{.State}}</span>{{if .Breaking}}<span class="badge badge-breaking">Breaking</span>{{end}}</h3>
        <div class="muted">模块：{{.Module}}</div>
        {{if .Signature}}<pre>{{.Signature}}</pre>{{end}}
      </article>{{else}}<p class="muted">暂无接口定义</p>{{end}}
    </div>
    <h2>调用流程（FLOW）</h2>
    <div class="grid">
      {{range .Arch.Flows}}<article class="card flow-card" data-id="{{.ID}}" data-state="{{.State}}">
        <h3>{{.ID}} {{.Title}}<span class="badge badge-{{.State}}">{{.State}}</span></h3>
        <p class="muted">{{.StepsText}}</p>
      </article>{{else}}<p class="muted">暂无调用流程</p>{{end}}
    </div>
    <h2>扩展点与封闭模块（EXT）</h2>
    <div class="grid">
      {{range .Arch.Exts}}<article class="card ext-card" data-id="{{.ID}}" data-state="{{.State}}">
        <h3>{{.ID}} {{.Title}}<span class="badge badge-{{.State}}">{{.State}}</span></h3>
        <div class="muted">接口：{{.Interface}} · 场景：{{.Relates}}</div>
      </article>{{else}}<p class="muted">暂无扩展点</p>{{end}}
    </div>
    <h2>架构决策（ADR）</h2>
    <div class="grid">
      {{range .Arch.ADRs}}<article class="card adr-card" data-id="{{.ID}}" data-state="{{.State}}">
        <h3>{{.ID}} {{.Title}}<span class="badge badge-{{.State}}">{{.State}}</span></h3>
        <div class="muted">状态：{{.Status}}</div>
      </article>{{else}}<p class="muted">暂无 ADR</p>{{end}}
    </div>
  </section>
  <section id="tab-tasks" class="tab-panel">
    <h2>任务依赖 DAG（点击节点查看详情）</h2>
    <div class="svg-wrap">{{.Tasks.GraphSVG}}</div>
    <div class="grid">
      {{range .Tasks.Items}}<article class="card task-card" data-id="{{.ID}}" data-state="{{.State}}">
        <h3>{{.ID}} {{.Title}}<span class="badge badge-{{.State}}">{{.State}}</span></h3>
        <div class="muted">{{.Status}} · {{.Kind}}</div>
      </article>{{else}}<p class="muted">暂无任务</p>{{end}}
    </div>
  </section>
  <section id="tab-prd" class="tab-panel">
    <h2>需求变更影响面追溯图</h2>
    <div class="svg-wrap">{{.PRD.GraphSVG}}</div>
    <div class="grid">
      {{range .PRD.Items}}<article class="card prd-card" data-id="{{.ID}}" data-state="{{.State}}">
        <h3>{{.ID}} {{.Title}}<span class="badge badge-{{.State}}">{{.State}}</span></h3>
        <div class="muted">Release {{.Release}} · {{.Priority}} · 下游 {{len .Downstream}}</div>
      </article>{{else}}<p class="muted">暂无需求</p>{{end}}
    </div>
  </section>
  {{if .UI.Enabled}}
  <section id="tab-ui" class="tab-panel">
    <h2>颜色 Token</h2>
    <div class="grid">
      {{range .UI.Colors}}<article class="card"><div class="swatch" style="background:{{.Value}}"></div><h3>{{.Path}}</h3><div class="muted">{{.Value}}{{if .Dark}} / dark: {{.Dark}}{{end}}</div></article>{{end}}
    </div>
    <h2>对比度组合（WCAG 2.2 AA）</h2>
    <div class="grid">
      {{range .UI.Contrasts}}<article class="card"><div class="contrast-box" style="color:{{.FgVal}};background:{{.BgVal}}">{{.FgPath}} on {{.BgPath}}（{{.Ratio}} · {{if .Pass}}PASS{{else}}FAIL{{end}}）</div></article>{{end}}
    </div>
    <h2>字号 / 间距 / 圆角与其余 Token</h2>
    <div class="grid">
      {{range .UI.Scales}}<article class="card"><h3>{{.Path}}</h3><div class="muted">{{.Type}}: {{.Value}}</div></article>{{end}}
    </div>
  </section>
  {{end}}
</main>
<aside id="drawer"><div style="display:flex;justify-content:space-between;align-items:center"><h3 id="drawer-title">详情</h3><button type="button" id="drawer-close">关闭</button></div><div id="drawer-body" class="muted"></div></aside>
<footer>
  <div><strong>只读评审页</strong> · 待批准 {{len .PendingList}} 项（请在终端确认）</div>
  <div style="display:flex;gap:8px;align-items:center"><code id="approve-cmd">{{.ApproveCmd}}</code><button type="button" id="copy-cmd">复制命令</button></div>
</footer>
<script>
const DETAILS={{.DrawerJSON}};
const activeTab=document.body.dataset.activeTab||'arch';
function setTab(t){
  document.querySelectorAll('.tabs button').forEach(b=>b.classList.toggle('active',b.dataset.tab===t));
  document.querySelectorAll('.tab-panel').forEach(p=>p.classList.toggle('active',p.id==='tab-'+t));
}
document.querySelectorAll('.tabs button').forEach(b=>b.addEventListener('click',()=>setTab(b.dataset.tab)));
setTab(document.getElementById('tab-'+activeTab)?activeTab:'arch');
document.querySelectorAll('.filters button').forEach(b=>b.addEventListener('click',()=>{
  const only=b.dataset.filter==='pending';
  document.querySelectorAll('.filters button').forEach(x=>x.classList.toggle('active',x===b));
  document.querySelectorAll('.graph-node,.card[data-state]').forEach(el=>{
    el.classList.toggle('dimmed',only && el.dataset.state==='approved');
  });
}));
const drawer=document.getElementById('drawer'),dTitle=document.getElementById('drawer-title'),dBody=document.getElementById('drawer-body');
document.getElementById('drawer-close').addEventListener('click',()=>drawer.classList.remove('open'));
document.querySelectorAll('.graph-node').forEach(g=>g.addEventListener('click',()=>{
  const id=g.dataset.nodeId,info=DETAILS[id];
  dTitle.textContent=id+(info&&info.title?' '+info.title:'');
  if(!info){dBody.textContent='无附加详情';drawer.classList.add('open');return;}
  let html='';
  for(const [k,v] of Object.entries(info)){
    if(k==='diff'||k==='title'||v===null||v===''||(Array.isArray(v)&&!v.length))continue;
    html+='<p><strong>'+k+'</strong>: '+(Array.isArray(v)?v.join(', '):String(v))+'</p>';
  }
  if(info.diff&&info.diff.length){
    html+='<h4>变更差异</h4><div>'+info.diff.map(l=>'<span class="'+(l.startsWith('+')?'diff-add':'diff-del')+'">'+l.replace(/</g,'&lt;')+'</span>').join('')+'</div>';
  }
  dBody.innerHTML=html;drawer.classList.add('open');
}));
document.getElementById('copy-cmd').addEventListener('click',()=>{
  const txt=document.getElementById('approve-cmd').textContent;
  if(navigator.clipboard){navigator.clipboard.writeText(txt);}
});
</script>
</body>
</html>`))

func renderHTML(d pageData) ([]byte, error) {
	var b strings.Builder
	if err := pageTmpl.Execute(&b, d); err != nil {
		return nil, fmt.Errorf("渲染预览页面失败：%w", err)
	}
	return []byte(b.String()), nil
}
