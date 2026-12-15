package main

// UI-objeto: mesa de assinatura — papel de contrato sobre mesa de
// madeira, caneta-tinteiro, tinteiro, lacre de cera e linhas de
// assinatura. Sem CDN, sem fonte externa.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 513 — Contratos Comerciais · Mesa de assinatura</title>
<style>
*{box-sizing:border-box}
body{margin:0;padding:36px 14px 60px;font-family:Georgia,'Times New Roman',serif;color:#2b2118;
background-color:#5a3a22;
background-image:repeating-linear-gradient(90deg,#5a3a22 0 118px,#4c3019 118px 122px),
repeating-linear-gradient(0deg,rgba(0,0,0,.06) 0 3px,transparent 3px 26px)}
.mesa{max-width:920px;margin:0 auto;position:relative}
.papel{background:#fdf8ec;border-radius:3px;box-shadow:0 24px 50px rgba(20,10,2,.55),0 4px 10px rgba(20,10,2,.4);
padding:44px 54px 150px;position:relative;transform:rotate(-.4deg)}
.papel:before{content:"";position:absolute;inset:14px;border:1px solid #c9b48a;pointer-events:none}
.cabecalho{text-align:center;border-bottom:3px double #8a6d3b;padding-bottom:14px;margin-bottom:18px}
.cabecalho .selo{letter-spacing:4px;font-size:12px;color:#8a6d3b;text-transform:uppercase}
h1{margin:6px 0 2px;font-size:34px;letter-spacing:2px;font-variant:small-caps}
.sub{margin:0;font-style:italic;color:#7a6a55}
h2{font-size:17px;letter-spacing:1px;font-variant:small-caps;border-bottom:1px solid #c9b48a;padding-bottom:4px;margin:26px 0 10px}
p.artigo{margin:8px 0;line-height:1.55;text-align:justify}
p.artigo b{font-variant:small-caps}
table{width:100%;border-collapse:collapse;margin:8px 0}
th{text-align:left;font-variant:small-caps;letter-spacing:1px;border-bottom:2px solid #2b2118;padding:6px 8px;font-size:14px}
td{padding:7px 8px;border-bottom:1px dotted #c9b48a;vertical-align:top;font-size:15px}
td .contraparte{color:#7a6a55;font-size:13px;font-style:italic}
td .aviso{color:#7a6a55;font-size:13px}
.situacao{font-weight:bold;white-space:nowrap}
.vigente{color:#2e6b46}.breve{color:#b07d2b}.vencido{color:#9e2b25}.encerrado{color:#8a7a5c}
.resumo{display:flex;gap:14px;flex-wrap:wrap;margin:14px 0}
.cartao{flex:1 1 160px;border:1px solid #c9b48a;background:#f7efdb;padding:10px 14px;border-radius:3px;text-align:center}
.cartao .numero{font-size:24px;font-weight:bold;display:block}
.cartao .rotulo{font-size:12px;letter-spacing:1px;text-transform:uppercase;color:#7a6a55}
ul.alertas{margin:6px 0;padding-left:20px;line-height:1.6}
.ressalva{border:2px dashed #9e2b25;background:#fdf3ec;padding:12px 16px;border-radius:4px;margin-top:24px;line-height:1.5}
form{display:flex;gap:10px;flex-wrap:wrap;align-items:end;margin-top:12px}
label{font-size:13px;display:flex;flex-direction:column;gap:4px;letter-spacing:1px;text-transform:uppercase;color:#7a6a55}
input{font-family:inherit;font-size:16px;padding:7px 9px;border:1px solid #c9b48a;border-radius:3px;background:#fffdf4;color:#2b2118}
button{font-family:inherit;font-size:15px;letter-spacing:1px;cursor:pointer;padding:9px 18px;border-radius:3px;
background:#8a6d3b;color:#fdf8ec;border:1px solid #6e5627;box-shadow:0 3px 6px rgba(20,10,2,.35)}
button:active{transform:translateY(1px)}
.assinaturas{display:flex;gap:48px;margin-top:64px;flex-wrap:wrap}
.assinatura{flex:1 1 220px;text-align:center}
.assinatura .rubrica{font-family:'Segoe Script','Brush Script MT',cursive;font-size:30px;color:#1d2f5e;transform:rotate(-3deg);height:42px}
.assinatura .linha{border-top:1px solid #2b2118;padding-top:6px;font-size:13px;letter-spacing:1px;text-transform:uppercase;color:#7a6a55}
.lacre{position:absolute;right:64px;bottom:44px;width:92px;height:92px;border-radius:50%;
background:radial-gradient(circle at 38% 34%,#c65a4e,#9e2b25 62%,#7c1f1a);
box-shadow:0 6px 14px rgba(20,10,2,.45),inset 0 0 0 6px rgba(253,248,236,.14);
display:flex;align-items:center;justify-content:center;color:#fdf8ec;font-size:26px;letter-spacing:2px;transform:rotate(-8deg)}
.lacre:before{content:"";position:absolute;inset:11px;border:2px solid rgba(253,248,236,.45);border-radius:50%}
.caneta{position:absolute;right:-16px;top:120px;width:230px;transform:rotate(38deg);filter:drop-shadow(6px 10px 8px rgba(20,10,2,.5));pointer-events:none}
.tinteiro{position:absolute;left:-26px;bottom:70px;width:74px;height:64px;background:#26303c;border-radius:8px 8px 12px 12px;
box-shadow:0 10px 18px rgba(20,10,2,.5),inset 0 8px 0 #39485a;pointer-events:none}
.tinteiro:before{content:"";position:absolute;left:22px;top:-12px;width:30px;height:16px;background:#1d2f5e;border-radius:50%;border:3px solid #b08a3c}
@media(max-width:640px){.papel{padding:30px 22px 170px}.caneta{display:none}.tinteiro{left:6px}}
</style></head><body>
<div class="mesa">
<svg class="caneta" viewBox="0 0 230 34" aria-hidden="true">
<rect x="52" y="10" width="150" height="14" rx="7" fill="#26303c"/>
<rect x="52" y="10" width="18" height="14" fill="#b08a3c"/>
<rect x="196" y="10" width="8" height="14" fill="#b08a3c"/>
<path d="M52 10 L14 17 L52 24 Z" fill="#d9b45c"/>
<path d="M52 14 L22 17 L52 20 Z" fill="#b08a3c"/>
<circle cx="30" cy="17" r="2.4" fill="#26303c"/>
</svg>
<div class="tinteiro" aria-hidden="true"></div>
<main class="papel">
<div class="cabecalho">
<div class="selo">Família ARA 5xx · local e privado</div>
<h1>Contratos Comerciais</h1>
<p class="sub">ARA 513 · minutas, cláusulas e prazos de contratos de negócio</p>
</div>

<p class="artigo"><b>Art. 1º — Do objeto.</b> Esta mesa organiza a carteira de contratos da
empresa: quem é a contraparte, quanto custa por mês, quando vence, até quando dá para avisar
que não quer renovar e quais cláusulas-chave foram registradas.</p>
<p class="artigo"><b>Art. 2º — Dos prazos.</b> Contrato que vence em até 30 dias entra em
“vence em breve”; vencido sai do valor mensal ativo, mas continua na lista para não ser
esquecido. A data-limite do aviso é o vencimento menos os dias de aviso prévio registrados.</p>

<h2>Carteira em exame</h2>
<div class="resumo" id="resumo"></div>
<table><thead><tr><th>Contrato</th><th>Vencimento</th><th>Situação</th><th>Valor/mês</th><th>Cláusulas</th></tr></thead>
<tbody id="linhas"><tr><td colspan="5">Carregando a demo…</td></tr></tbody></table>

<h2>Alertas lavrados</h2>
<ul class="alertas" id="alertas"></ul>

<h2>Examinar em outra data</h2>
<form id="form-data">
<label>Data de referência <input type="date" id="referencia" value="2026-12-15"></label>
<button type="submit">Reexaminar a carteira da demo</button>
</form>

<div class="ressalva"><b>Ressalva:</b> o ARA 513 não é assessoria jurídica nem gera minuta
válida; apenas organiza prazos e registros dos contratos que você cadastra. Para redigir,
revisar ou rescindir um contrato, procure um advogado.</div>

<div class="assinaturas">
<div class="assinatura"><div class="rubrica">Oficina Aurora</div><div class="linha">Contratante (fictícia)</div></div>
<div class="assinatura"><div class="rubrica">ARA 513</div><div class="linha">Mesa de assinatura · 127.0.0.1:5130</div></div>
</div>
<div class="lacre" aria-hidden="true">513</div>
</main>
</div>
<script>
var carteiraDemo = null;
function reais(v){return v.toLocaleString("pt-BR",{style:"currency",currency:"BRL"});}
function classe(s){return s==="vence em breve"?"breve":s;}
function mostrar(r){
  document.getElementById("resumo").innerHTML =
    [["Contratos",r.total],["Vigentes",r.vigentes],["Vencem em breve",r.vencemEmBreve],
     ["Vencidos",r.vencidos],["Valor mensal ativo",reais(r.valorMensalAtivo)],
     ["Cláusulas registradas",r.clausulasRegistradas]]
    .map(function(x){return '<div class="cartao"><span class="numero">'+x[1]+'</span><span class="rotulo">'+x[0]+"</span></div>";}).join("");
  document.getElementById("linhas").innerHTML = r.contratos.map(function(c){
    return "<tr><td>"+c.titulo+'<br><span class="contraparte">'+c.contraparte+" · "+c.tipo+"</span>"+
      '<br><span class="aviso">'+c.aviso+"</span></td><td>"+c.vencimento+"<br>("+
      (c.diasParaVencer>=0?"em "+c.diasParaVencer+" dias":"há "+(-c.diasParaVencer)+" dias")+
      ')</td><td class="situacao '+classe(c.situacao)+'">'+c.situacao+"</td><td>"+reais(c.valorMensal)+
      "</td><td>"+c.titulosClausulas.join("; ")+"</td></tr>";
  }).join("");
  document.getElementById("alertas").innerHTML =
    r.alertas.length ? r.alertas.map(function(a){return "<li>"+a+"</li>";}).join("") : "<li>Nenhum alerta nesta data.</li>";
}
fetch("/api/demo").then(function(x){return x.json();}).then(mostrar);
fetch("/api/carteira-demo").then(function(x){return x.json();}).then(function(c){carteiraDemo=c;});
document.getElementById("form-data").addEventListener("submit",function(ev){
  ev.preventDefault();
  if(!carteiraDemo){return;}
  fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},
    body:JSON.stringify({carteira:carteiraDemo,referencia:document.getElementById("referencia").value})})
    .then(function(x){return x.json();}).then(mostrar);
});
</script>
</body></html>
`
