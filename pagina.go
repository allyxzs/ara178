package main

// UI: grafite/âmbar, vidro, neon âmbar. Herói = planta da casa com
// cômodos clicáveis; ao lado, checklist do cômodo e diagnóstico guiado.

func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 178 · Casa &amp; Manutenção</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#f5ead6;
    background:radial-gradient(900px 500px at 85% -10%,rgba(255,176,32,.20),transparent 60%),
               radial-gradient(700px 500px at -10% 110%,rgba(255,90,60,.12),transparent 60%),
               linear-gradient(160deg,#1c1913,#12100c 70%);min-height:100vh}
  .wrap{max-width:1180px;margin:0 auto;padding:28px 20px 48px}
  header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
  h1{font-size:34px;margin:0;letter-spacing:-.5px}
  h1 .n{color:#ffb020;text-shadow:0 0 22px rgba(255,176,32,.55)}
  .sub{color:#b8a888;margin-top:4px}
  nav{display:flex;gap:8px;flex-wrap:wrap}
  .pill{border:1px solid rgba(255,176,32,.35);background:rgba(255,255,255,.04);color:#f5ead6;
    padding:8px 16px;border-radius:999px;cursor:pointer;font-size:14px;backdrop-filter:blur(8px)}
  .pill.ativa{background:linear-gradient(135deg,#ffb020,#ff7a1a);color:#1c1206;font-weight:700;border-color:transparent}
  .grade{display:grid;grid-template-columns:1.15fr .85fr;gap:18px;margin-top:22px}
  @media(max-width:900px){.grade{grid-template-columns:1fr}}
  .vidro{background:rgba(255,255,255,.045);border:1px solid rgba(255,214,140,.16);border-radius:22px;
    padding:20px;backdrop-filter:blur(14px);box-shadow:0 18px 50px rgba(0,0,0,.45)}
  .numeros{display:flex;gap:14px;margin-top:18px;flex-wrap:wrap}
  .num{flex:1;min-width:140px;text-align:center}
  .num b{display:block;font-size:44px;color:#ffb020;text-shadow:0 0 18px rgba(255,176,32,.45)}
  .num span{color:#b8a888;font-size:13px}
  .planta{display:grid;grid-template-columns:1.2fr 1fr 1fr;grid-template-rows:130px 130px;gap:10px;margin-top:6px}
  .comodo{border:2px solid rgba(255,214,140,.25);border-radius:16px;padding:14px;cursor:pointer;
    background:linear-gradient(150deg,rgba(255,176,32,.10),rgba(255,255,255,.02));transition:.15s}
  .comodo:hover{border-color:#ffb020}
  .comodo.sel{border-color:#ffb020;box-shadow:0 0 0 1px #ffb020,0 0 26px rgba(255,176,32,.35)}
  .comodo h3{margin:0 0 4px;font-size:17px}
  .comodo .nota{font-size:30px;font-weight:800;color:#ffb020}
  .comodo small{color:#b8a888;display:block}
  .cozinha{grid-row:span 2}
  .geral{grid-column:span 2}
  h2{margin:0 0 12px;font-size:20px}
  .tarefa{display:flex;gap:10px;align-items:flex-start;padding:10px 0;border-bottom:1px solid rgba(255,214,140,.10)}
  .tarefa:last-child{border-bottom:none}
  .tarefa input{margin-top:3px;accent-color:#ffb020;width:17px;height:17px}
  .tarefa .d{color:#b8a888;font-size:13px;margin-top:2px}
  .selo{font-size:11px;padding:2px 9px;border-radius:999px;border:1px solid rgba(255,176,32,.4);color:#ffd166;white-space:nowrap}
  .selo.prof{border-color:rgba(255,90,60,.6);color:#ff9a85}
  .sit{font-size:12px;font-weight:700}
  .vencida{color:#ff7a5c}.nunca_feita{color:#ff7a5c}.vence_logo{color:#ffd166}.em_dia{color:#9fe870}
  select,button.acao{background:rgba(0,0,0,.35);color:#f5ead6;border:1px solid rgba(255,176,32,.4);
    border-radius:12px;padding:10px 14px;font-size:15px}
  button.acao{background:linear-gradient(135deg,#ffb020,#ff7a1a);color:#1c1206;font-weight:700;cursor:pointer;border:none}
  ol{margin:10px 0;padding-left:22px;line-height:1.55}
  .alerta{border:1px solid rgba(255,90,60,.55);background:rgba(255,90,60,.10);border-radius:16px;padding:14px 16px;margin-top:18px;line-height:1.5}
  .urg li{margin:6px 0}
  footer{color:#8a7c5f;font-size:13px;margin-top:26px;text-align:center}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1><span class="n">ARA 178</span> · Casa &amp; Manutenção</h1>
      <div class="sub">A planta da sua casa com o checklist de cada cômodo — e o limite claro do “faça você mesmo”.</div>
    </div>
    <nav>
      <button class="pill ativa" data-aba="planta">Planta &amp; checklist</button>
      <button class="pill" data-aba="diag">Diagnóstico guiado</button>
    </nav>
  </header>

  <div class="numeros">
    <div class="vidro num"><b id="notaCasa">–</b><span>nota da casa /100</span></div>
    <div class="vidro num"><b id="vencidas">–</b><span>tarefas vencidas</span></div>
    <div class="vidro num"><b id="nunca">–</b><span>nunca registradas</span></div>
    <div class="vidro num"><b id="logo">–</b><span>vencem em até 14 dias</span></div>
  </div>

  <section id="aba-planta">
    <div class="grade">
      <div class="vidro">
        <h2>Planta da casa <small style="color:#b8a888">(clique num cômodo)</small></h2>
        <div class="planta" id="planta"></div>
        <h2 style="margin-top:20px">Mais urgentes</h2>
        <ul class="urg" id="urgentes"></ul>
      </div>
      <div class="vidro">
        <h2 id="tituloChecklist">Checklist</h2>
        <div id="checklist"></div>
        <p style="color:#b8a888;font-size:13px">Marcar uma tarefa registra “feita hoje” (na referência da demo) e recalcula a nota via <code>POST /api/avaliar</code>. Nada sai desta máquina.</p>
      </div>
    </div>
  </section>

  <section id="aba-diag" hidden>
    <div class="vidro" style="margin-top:22px">
      <h2>Diagnóstico guiado de reparos simples</h2>
      <div style="display:flex;gap:10px;flex-wrap:wrap">
        <select id="sintoma"></select>
        <button class="acao" id="btnDiag">Diagnosticar</button>
      </div>
      <div id="resultadoDiag"></div>
    </div>
  </section>

  <div class="alerta"><strong>Limite do faça-você-mesmo:</strong> eletricidade (quadro, fiação, tomadas), gás (registro, mangueira, aquecedor) e estrutura (trincas largas, laje, telhado) são sempre de profissional habilitado. Cheiro de gás é emergência: saia e ligue 193.</div>
  <footer>ARA 178 roda só em 127.0.0.1:1780 · sem rede externa · sem telemetria · dados de demonstração fictícios</footer>
</div>
<script>
let estado=null, entrada=null, comodoSel="cozinha";
const rotulo={em_dia:"em dia",vence_logo:"vence logo",vencida:"vencida",nunca_feita:"nunca feita"};
async function carregar(){
  const r=await fetch("/api/demo"); const d=await r.json();
  estado=d.avaliacao; entrada=d.entrada; desenhar();
  const sel=document.getElementById("sintoma");
  sel.innerHTML=d.sintomas.map(s=>'<option value="'+s.id+'">'+s.titulo+'</option>').join("");
}
function desenhar(){
  document.getElementById("notaCasa").textContent=estado.nota_casa;
  document.getElementById("vencidas").textContent=estado.vencidas;
  document.getElementById("nunca").textContent=estado.nunca_feitas;
  document.getElementById("logo").textContent=estado.vencem_logo;
  document.getElementById("planta").innerHTML=estado.comodos.map(c=>{
    const pend=c.tarefas.filter(t=>t.situacao==="vencida"||t.situacao==="nunca_feita").length;
    return '<div class="comodo '+c.comodo+(c.comodo===comodoSel?" sel":"")+'" data-comodo="'+c.comodo+'">'+
      '<h3>'+c.nome+'</h3><div class="nota">'+c.nota+'</div>'+
      '<small>'+(pend?pend+" pendência(s)":"tudo em dia")+'</small></div>';
  }).join("");
  document.querySelectorAll(".comodo").forEach(el=>el.onclick=()=>{comodoSel=el.dataset.comodo;desenhar();});
  document.getElementById("urgentes").innerHTML=estado.proximas.map(p=>"<li>"+p+"</li>").join("")||"<li>Nada urgente. Casa em dia!</li>";
  const c=estado.comodos.find(x=>x.comodo===comodoSel);
  document.getElementById("tituloChecklist").textContent="Checklist · "+c.nome+" (nota "+c.nota+")";
  document.getElementById("checklist").innerHTML=c.tarefas.map(t=>
    '<label class="tarefa"><input type="checkbox" data-tarefa="'+t.id+'" '+(t.situacao==="em_dia"?"checked":"")+'>'+
    '<span style="flex:1">'+t.descricao+' <span class="sit '+t.situacao+'">· '+rotulo[t.situacao]+
    (t.vence_em?" · vence "+t.vence_em:"")+'</span><div class="d">'+t.dica+'</div></span>'+
    '<span class="selo'+(t.nivel==="profissional"?" prof":"")+'">'+t.nivel+'</span></label>').join("");
  document.querySelectorAll("#checklist input").forEach(chk=>chk.onchange=async()=>{
    const ce=entrada.comodos.find(x=>x.comodo===comodoSel);
    ce.feitas=ce.feitas||{};
    if(chk.checked) ce.feitas[chk.dataset.tarefa]=entrada.referencia;
    else delete ce.feitas[chk.dataset.tarefa];
    const r=await fetch("/api/avaliar",{method:"POST",headers:{"content-type":"application/json"},body:JSON.stringify(entrada)});
    estado=await r.json(); desenhar();
  });
}
document.querySelectorAll(".pill").forEach(p=>p.onclick=()=>{
  document.querySelectorAll(".pill").forEach(x=>x.classList.remove("ativa"));
  p.classList.add("ativa");
  document.getElementById("aba-planta").hidden=p.dataset.aba!=="planta";
  document.getElementById("aba-diag").hidden=p.dataset.aba!=="diag";
});
document.getElementById("btnDiag").onclick=async()=>{
  const s=document.getElementById("sintoma").value;
  const r=await fetch("/api/diagnosticar",{method:"POST",headers:{"content-type":"application/json"},body:JSON.stringify({sintoma:s})});
  const d=await r.json();
  document.getElementById("resultadoDiag").innerHTML=
    '<h3 style="margin:18px 0 4px">'+d.titulo+' <span class="selo'+(d.voce_pode_fazer?"":" prof")+'">'+
    (d.voce_pode_fazer?"você pode fazer":"profissional")+'</span> <span class="selo">gravidade '+d.gravidade+'</span></h3>'+
    '<ol>'+d.passos.map(p=>"<li>"+p+"</li>").join("")+'</ol>'+
    '<p><strong>Chame profissional quando:</strong> '+d.chame_profissional_quando+'</p>';
};
carregar();
</script>
</body>
</html>
`
}
