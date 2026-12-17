package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1392 — Archive of Possible Futures</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#123a8f,transparent),radial-gradient(820px 520px at 112% 112%,#0b2a6b,transparent),#030a1e;color:#e8f0ff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(147,197,253,.10);border:1px solid rgba(147,197,253,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#bfdbfe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2563eb,#38bdf8);color:#eff6ff;box-shadow:0 0 18px #2563eb88}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px}.sub{color:#a8c4ea;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(290px,430px) 1fr;gap:18px;margin-top:22px}
@media(max-width:840px){.grid{grid-template-columns:1fr}}
.card{background:rgba(96,165,250,.08);border:1px solid rgba(147,197,253,.24);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,10,.45)}
.capsule{width:min(300px,78vw);aspect-ratio:1;margin:14px auto;border-radius:50%;display:grid;place-items:center;position:relative;background:conic-gradient(#38bdf8 70%,rgba(147,197,253,.14) 0);box-shadow:0 0 54px #2563eb66,inset 0 0 40px #0b2a6b}
.capsule:before{content:"";position:absolute;inset:14px;border-radius:50%;border:2px dashed rgba(191,219,254,.55)}
.core{width:72%;aspect-ratio:1;border-radius:50%;background:radial-gradient(circle at 35% 30%,#1d4ed8,#071a42 72%);display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;border:1px solid rgba(147,197,253,.4);padding:12px}
.big{font-size:clamp(44px,8vw,66px);font-weight:850;line-height:1}.unit{color:#7dd3fc;font-size:24px}
.core span{color:#a8c4ea;font-size:13px;text-transform:uppercase;letter-spacing:.09em;margin-top:6px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(138px,1fr));gap:14px}
.kpi{background:rgba(96,165,250,.08);border:1px solid rgba(147,197,253,.20);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a8c4ea;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.shelf{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;padding:13px 16px;border-radius:6px 18px 18px 6px;background:linear-gradient(90deg,rgba(37,99,235,.28),rgba(96,165,250,.07));margin-top:10px;border-left:10px solid #38bdf8}
.shelf.critical{border-color:#f43f5e}.shelf.high{border-color:#fb923c}.shelf.medium{border-color:#facc15}
.shelf small{color:#a8c4ea;display:block;margin-top:3px;overflow-wrap:anywhere}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(147,197,253,.32);background:#04102a;color:#e8f0ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#2563eb,#38bdf8);color:#eff6ff;cursor:pointer;margin-top:12px;box-shadow:0 0 20px #2563eb66}
.note{color:#93b4dd;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1392</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="capsule"></h2>
<div class="capsule" id="capsule"><div class="core"><div class="big"><span id="integrity">–</span><span class="unit">%</span></div><span data-i18n="integrity"></span></div></div>
<p class="note" data-i18n="ringhint"></p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="records"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="complete"></span><b id="k-complete">–</b></div>
<div class="kpi"><span data-i18n="atrisk"></span><b id="k-atrisk">–</b></div>
<div class="kpi"><span data-i18n="duplicates"></span><b id="k-dup">–</b></div>
<div class="kpi"><span data-i18n="totalkb"></span><b id="k-kb">–</b></div></div>
<h2 data-i18n="shelves"></h2><div id="shelves"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="archive"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Archive of Possible Futures",subtitle:"A digital time capsule for the metadata of possible-futures records: completeness, preservation risk, duplicates and retention expiry — local and private.",capsule:"Integrity capsule",integrity:"integrity",ringhint:"The ring fills with 100 minus the mean preservation risk of the records on the shelves.",indicators:"Indicators",records:"Records",complete:"Complete",atrisk:"At risk",duplicates:"Duplicates",totalkb:"Total KB",shelves:"Shelves, riskiest first",risk:"risk",completeness:"completeness",expiry:"retention until",noexpiry:"no retention",try:"Archive your records",tryhint:"Paste JSON like the example ({\"records\":[...]}) and analyze locally.",archive:"Analyze archive",limits:"Honest limits: this organizes metadata of possible-futures records that you provide; scenarios are not predictions; it is not a backup or an official archive — it does not replace real safety copies or professional archival practice.",low:"low",medium:"medium",high:"high",critical:"critical",ok:"Archive updated.",err:"Invalid JSON or records."},
pt:{title:"Arquivo de Futuros Possíveis",subtitle:"Uma cápsula do tempo digital para os metadados de registros de futuros possíveis: completude, risco de preservação, duplicados e vencimento da retenção — local e privado.",capsule:"Cápsula de integridade",integrity:"integridade",ringhint:"O anel se preenche com 100 menos o risco médio de preservação dos registros nas prateleiras.",indicators:"Indicadores",records:"Registros",complete:"Completos",atrisk:"Em risco",duplicates:"Duplicados",totalkb:"KB no total",shelves:"Prateleiras, maior risco primeiro",risk:"risco",completeness:"completude",expiry:"retenção até",noexpiry:"sem retenção",try:"Arquive seus registros",tryhint:"Cole JSON como o exemplo ({\"records\":[...]}) e analise localmente.",archive:"Analisar arquivo",limits:"Limites honestos: isto organiza metadados de registros de futuros possíveis que você fornece; cenários não são previsões; não é backup nem arquivo oficial — não substitui cópias de segurança reais nem arquivística profissional.",low:"baixo",medium:"médio",high:"alto",critical:"crítico",ok:"Arquivo atualizado.",err:"JSON ou registros inválidos."},
es:{title:"Archivo de Futuros Posibles",subtitle:"Una cápsula del tiempo digital para los metadatos de registros de futuros posibles: integridad de metadatos, riesgo de preservación, duplicados y vencimiento de la retención — local y privado.",capsule:"Cápsula de integridad",integrity:"integridad",ringhint:"El anillo se llena con 100 menos el riesgo medio de preservación de los registros en los estantes.",indicators:"Indicadores",records:"Registros",complete:"Completos",atrisk:"En riesgo",duplicates:"Duplicados",totalkb:"KB en total",shelves:"Estantes, mayor riesgo primero",risk:"riesgo",completeness:"completitud",expiry:"retención hasta",noexpiry:"sin retención",try:"Archiva tus registros",tryhint:"Pega JSON como el ejemplo ({\"records\":[...]}) y analiza localmente.",archive:"Analizar archivo",limits:"Límites honestos: esto organiza metadatos de registros de futuros posibles que aportas; los escenarios no son predicciones; no es una copia de seguridad ni un archivo oficial — no sustituye copias de seguridad reales ni la archivística profesional.",low:"bajo",medium:"medio",high:"alto",critical:"crítico",ok:"Archivo actualizado.",err:"JSON o registros no válidos."}};
let lang=localStorage.getItem("ara1392-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("integrity").textContent=d.integrity_pct;
 document.getElementById("capsule").style.background="conic-gradient(#38bdf8 "+d.integrity_pct+"%,rgba(147,197,253,.14) 0)";
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-complete").textContent=d.complete;
 document.getElementById("k-atrisk").textContent=d.at_risk;
 document.getElementById("k-dup").textContent=d.duplicates;
 document.getElementById("k-kb").textContent=d.total_kb;
 document.getElementById("shelves").innerHTML=d.reports.map(r=>'<div class="shelf '+r.risk_band+'"><div><strong>'+esc(r.id)+" · "+esc(r.title)+"</strong><small>"+r.year+" · "+esc(r.type||"—")+" · "+(r.retention_expiry_year?t.expiry+" "+r.retention_expiry_year:t.noexpiry)+" · "+esc(r.issues.join(", "))+"</small></div><span>"+t.risk+" <strong>"+r.risk_score+"</strong> "+t[r.risk_band]+" · "+t.completeness+" "+r.completeness_pct+"%</span></div>").join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1392-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/archive",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"records":[{"id":"FUT-2035-01","title":"Coastal cities 2035 scenario","year":2026,"type":"pdf","tags":["climate","cities"],"checksum":"sha256:aa01","size_kb":4820,"retention_years":25,"source":"archive-a, archive-b"}]},null,2);
apply();
</script></body></html>`
