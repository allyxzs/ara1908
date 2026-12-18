package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1908 — Bread Baking Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#22d3ee33,transparent),radial-gradient(820px 520px at 112% 112%,#818cf82b,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#22d3ee,#818cf8);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:32px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #22d3ee}
.row.warn{border-left-color:#f87171}.row.best{border-left-color:#818cf8;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#22d3ee,#818cf8);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
.big{font-size:clamp(44px,7vw,72px);font-weight:800;line-height:1}
.loaf-card{margin-top:20px;background:linear-gradient(160deg,rgba(34,211,238,.16),rgba(255,255,255,.05))}
.loaf{margin:8px auto;max-width:640px;height:230px;border-radius:50%;background:radial-gradient(ellipse at 50% 38%,#e8b06a,#b97a35 72%);position:relative;box-shadow:inset 0 -26px 44px rgba(90,50,10,.55),0 24px 50px rgba(0,0,0,.4)}
.slash{position:absolute;top:34%;width:120px;height:15px;border-radius:999px;background:linear-gradient(90deg,#f7e3bb,#e8c98f);transform:rotate(28deg);box-shadow:0 3px 8px rgba(90,50,10,.5);animation:steam 3s ease-in-out infinite}
@keyframes steam{0%,100%{filter:brightness(1)}50%{filter:brightness(1.14)}}
.hyd{display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin-top:16px}
.hyd span{padding:7px 14px;border-radius:999px;background:rgba(0,0,0,.35);border:1px solid #22d3ee88;font-weight:700}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1908</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card loaf-card"><h2 data-i18n="hero"></h2>
<div class="loaf" id="loaf"></div><div class="hyd" id="hyd"></div>
<div class="row best"><strong data-i18n="style"></strong><span id="style">–</span></div>
<div class="row"><strong data-i18n="scoring"></strong><span id="scoring">–</span></div>
<h2 data-i18n="schedule"></h2><div id="sched"></div></section>
<div class="kpis"><div class="kpi"><span data-i18n="flour"></span><b id="k-flour">–</b></div><div class="kpi"><span data-i18n="water"></span><b id="k-water">–</b></div><div class="kpi"><span data-i18n="salt"></span><b id="k-salt">–</b></div><div class="kpi"><span data-i18n="yeast"></span><b id="k-yeast">–</b></div><div class="kpi"><span data-i18n="proof"></span><b id="k-proof">–</b></div><div class="kpi"><span data-i18n="bake"></span><b id="k-bake">–</b></div></div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en": {"title": "Bread Baking Planner", "subtitle": "Hydration, proofing and bake schedule from baker's percentages — private and offline.", "hero": "Loaf scoring board", "schedule": "Bake-day schedule", "flour": "Flour", "water": "Water", "salt": "Salt", "yeast": "Yeast", "bulk": "Bulk", "proof": "Proof", "bake": "Bake", "minutes": "min", "style": "Style", "scoring": "Scoring", "perloaf": "flour / loaf", "mix": "mix and knead", "bulkstep": "bulk fermentation (folds every 30 min)", "shape": "shape loaves", "scorebake": "score and bake", "out": "out of the oven, cool 1h", "try": "Plan your bake", "tryhint": "Paste JSON like the example (loaves, loaf_weight_g, hydration_pct, salt_pct, yeast_pct, temp_c, start_at) and plan locally.", "run": "Build plan", "ok": "Plan updated.", "err": "Invalid JSON or dough data.", "limits": "Honest limits: proof times are rules of thumb (about 2x per 10 °C, inverse in yeast). Flour, water and your oven differ — judge the dough by feel and the loaf by color and sound, not only by the clock."}, "pt": {"title": "Planejador de Pães", "subtitle": "Hidratação, fermentação e cronograma de fornada a partir de porcentagens de padeiro — privado e offline.", "hero": "Quadro de cortes do pão", "schedule": "Cronograma do dia de fornada", "flour": "Farinha", "water": "Água", "salt": "Sal", "yeast": "Fermento", "bulk": "1ª fermentação", "proof": "Fermentação final", "bake": "Forno", "minutes": "min", "style": "Estilo", "scoring": "Corte (scoring)", "perloaf": "farinha / pão", "mix": "misturar e sovar", "bulkstep": "primeira fermentação (dobras a cada 30 min)", "shape": "modelar os pães", "scorebake": "cortar e assar", "out": "fora do forno, esfriar 1h", "try": "Planeje sua fornada", "tryhint": "Cole JSON como o exemplo (loaves, loaf_weight_g, hydration_pct, salt_pct, yeast_pct, temp_c, start_at) e planeje localmente.", "run": "Montar plano", "ok": "Plano atualizado.", "err": "JSON ou dados da massa inválidos.", "limits": "Limites honestos: tempos de fermentação são regras práticas (cerca de 2x a cada 10 °C, inverso no fermento). Farinha, água e seu forno diferem — julgue a massa pelo toque e o pão pela cor e pelo som, não só pelo relógio."}, "es": {"title": "Planificador de Panes", "subtitle": "Hidratación, fermentación y cronograma de horneado desde porcentajes de panadero — privado y sin conexión.", "hero": "Tablero de greñado del pan", "schedule": "Cronograma del día de horneado", "flour": "Harina", "water": "Agua", "salt": "Sal", "yeast": "Levadura", "bulk": "1ª fermentación", "proof": "Fermentación final", "bake": "Horno", "minutes": "min", "style": "Estilo", "scoring": "Greñado", "perloaf": "harina / pan", "mix": "mezclar y amasar", "bulkstep": "primera fermentación (pliegues cada 30 min)", "shape": "formar los panes", "scorebake": "greñar y hornear", "out": "fuera del horno, enfriar 1h", "try": "Planifica tu horneado", "tryhint": "Pega JSON como el ejemplo (loaves, loaf_weight_g, hydration_pct, salt_pct, yeast_pct, temp_c, start_at) y planifica localmente.", "run": "Construir plan", "ok": "Plan actualizado.", "err": "JSON o datos de masa no válidos.", "limits": "Límites honestos: los tiempos de fermentación son reglas prácticas (unas 2x por cada 10 °C, inverso en levadura). Harina, agua y tu horno difieren — juzga la masa al tacto y el pan por color y sonido, no solo por el reloj."}};
let lang=localStorage.getItem("ara1908-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||"");
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function el(id){return document.getElementById(id);}
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function render(){const d=data,t=I18N[lang];
el("k-flour").textContent=d.flour_g+"g"; el("k-water").textContent=d.water_g+"g";
 el("k-salt").textContent=d.salt_g+"g"; el("k-yeast").textContent=d.yeast_g+"g";
 el("k-proof").textContent=d.proof_min+" "+t.minutes; el("k-bake").textContent=d.bake_min+" "+t.minutes+" · "+d.bake_temp_c+"°C";
 el("style").textContent=d.style+" · "+d.hydration_pct+"% · "+d.flour_per_loaf_g+"g "+t.perloaf;
 el("scoring").textContent=d.scoring;
 const n=d.hydration_pct>=80?0:d.hydration_pct<58?1:d.hydration_pct<66?2:3;
 el("loaf").innerHTML=Array.from({length:n},(_,i)=>'<div class="slash" style="left:'+(16+i*24)+'%"></div>').join("");
 el("hyd").innerHTML=[55,65,72,80].map(h=>'<span'+(Math.abs(h-d.hydration_pct)<4?' style="background:#22d3ee;color:#0a0e16"':"")+">"+h+"%</span>").join("");
 const stepKey=s=>s.startsWith("mix")?"mix":s.startsWith("bulk")?"bulkstep":s.startsWith("shape")?"shape":s.startsWith("score")?"scorebake":"out";
 el("sched").innerHTML=d.schedule.map(s=>'<div class="row best"><strong>'+esc(s.clock)+'</strong><span>'+esc(t[stepKey(s.step)]||s.step)+"</span></div>").join("");
}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1908-lang",lang);apply();});
el("run").onclick=async()=>{try{const r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:el("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
el("input").value=JSON.stringify({"loaves": 2, "loaf_weight_g": 800, "hydration_pct": 72, "salt_pct": 2.0, "yeast_pct": 0.8, "temp_c": 24, "start_at": "09:00"},null,2);
apply();
</script></body></html>
`
