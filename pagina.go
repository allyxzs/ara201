package main

// PaginaHTML: preto com verde-lima neon, pílulas de canal à esquerda,
// medidores circulares grandes à direita, cartões arredondados de vidro.
func PaginaHTML() string {
	return `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 201 · Mensagens Claras</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,sans-serif;background:#030504;color:#eef7ea;
background-image:radial-gradient(700px 420px at 85% -10%,rgba(180,255,60,.20),transparent 60%),radial-gradient(600px 500px at -10% 110%,rgba(40,220,140,.14),transparent 60%)}
header{display:flex;justify-content:space-between;align-items:center;padding:22px 34px}
.logo{display:flex;gap:14px;align-items:center}.bolha{width:46px;height:46px;border-radius:16px;background:linear-gradient(135deg,#d4ff4f,#2ee66b);display:grid;place-items:center;color:#06130a;font-weight:900;font-size:20px;box-shadow:0 0 34px rgba(180,255,60,.45)}
h1{font-size:22px;margin:0}h1 small{display:block;color:#93a894;font-weight:500;font-size:13px;margin-top:2px}
.selo{border:1px solid rgba(212,255,79,.4);color:#d4ff4f;border-radius:999px;padding:7px 14px;font-size:12px}
main{display:grid;grid-template-columns:190px 1fr 380px;gap:20px;padding:6px 34px 34px;max-width:1380px;margin:auto}
@media(max-width:980px){main{grid-template-columns:1fr}}
nav{display:flex;flex-direction:column;gap:10px}nav span{color:#7d8f7e;font-size:11px;letter-spacing:.14em;text-transform:uppercase;margin:4px 6px}
.pilula{border:1px solid rgba(255,255,255,.10);background:rgba(255,255,255,.04);backdrop-filter:blur(14px);color:#dfeadb;border-radius:999px;padding:12px 18px;text-align:left;cursor:pointer;font-size:15px}
.pilula.ativa{background:linear-gradient(90deg,#d4ff4f,#8dff57);color:#071407;font-weight:800;box-shadow:0 8px 30px rgba(160,255,60,.35)}
.cartao{background:rgba(255,255,255,.045);border:1px solid rgba(255,255,255,.09);border-radius:28px;padding:24px;backdrop-filter:blur(18px)}
label{font-size:12px;letter-spacing:.12em;text-transform:uppercase;color:#93a894}
textarea,input,select{width:100%;margin:8px 0 16px;background:rgba(0,0,0,.45);border:1px solid rgba(255,255,255,.12);border-radius:16px;color:#fff;padding:14px;font-size:16px}
textarea{min-height:150px;resize:vertical}button.acao{width:100%;border:0;border-radius:999px;padding:16px;font-size:16px;font-weight:900;background:linear-gradient(90deg,#d4ff4f,#2ee66b);color:#06130a;cursor:pointer}
.medidores{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;text-align:center}
.medidor{width:104px;height:104px;margin:auto;border-radius:50%;display:grid;place-items:center;background:conic-gradient(#d4ff4f calc(var(--v)*1%),rgba(255,255,255,.08) 0)}
.medidor b{width:80px;height:80px;border-radius:50%;background:#070b08;display:grid;place-items:center;font-size:30px}
.medidores p{color:#93a894;margin:8px 0 0;font-size:13px}
#veredito{font-size:24px;font-weight:800;margin:20px 0 6px}.revisada{background:rgba(212,255,79,.10);border:1px solid rgba(212,255,79,.35);border-radius:18px;padding:16px;line-height:1.55}
ul{line-height:1.7;color:#cfe0cb;padding-left:20px}footer{color:#6f8271;text-align:center;padding:0 20px 28px;font-size:13px}
</style></head><body>
<header><div class="logo"><div class="bolha">201</div><h1>Mensagens Claras<small>diretas e gentis, em qualquer canal</small></h1></div><span class="selo">local · privado · 127.0.0.1:2010</span></header>
<main>
<nav id="canais"><span>Canal</span></nav>
<section class="cartao">
<label>Para quem</label><input id="destinatario" value="Marina">
<label>Objetivo</label><select id="objetivo"><option>pedido</option><option>aviso</option><option>cobranca</option><option>agradecimento</option></select>
<label>Sua mensagem</label><textarea id="texto">você nunca manda aquele negócio, quero agora qualquer hora</textarea>
<button class="acao" id="analisar">Analisar e revisar</button>
</section>
<section class="cartao">
<div class="medidores">
<div><div class="medidor" id="m-clareza" style="--v:0"><b>–</b></div><p>Clareza</p></div>
<div><div class="medidor" id="m-gentileza" style="--v:0"><b>–</b></div><p>Gentileza</p></div>
<div><div class="medidor" id="m-direcao" style="--v:0"><b>–</b></div><p>Direção</p></div>
</div>
<div id="veredito">Toque em analisar</div>
<div class="revisada" id="revisada">A versão revisada aparece aqui.</div>
<ul id="sugestoes"></ul>
</section>
</main>
<footer>Nada sai da sua máquina. Senhas e tokens colados na mensagem são mascarados na saída.</footer>
<script>
let canal="whatsapp";
const canais=["whatsapp","telegram","slack","sms","email","teams"];
const nav=document.getElementById("canais");
canais.forEach(c=>{const b=document.createElement("button");b.className="pilula"+(c===canal?" ativa":"");b.textContent=c;
b.onclick=()=>{canal=c;document.querySelectorAll(".pilula").forEach(p=>p.classList.toggle("ativa",p.textContent===c))};nav.appendChild(b)});
function medidor(id,v){const el=document.getElementById(id);el.style.setProperty("--v",v);el.querySelector("b").textContent=v}
async function analisar(){
 const r=await fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({
  canal,objetivo:document.getElementById("objetivo").value,
  destinatario:document.getElementById("destinatario").value,
  texto:document.getElementById("texto").value})});
 const d=await r.json();
 medidor("m-clareza",d.clareza);medidor("m-gentileza",d.gentileza);medidor("m-direcao",d.direcao);
 document.getElementById("veredito").textContent=d.veredito;
 document.getElementById("revisada").textContent=d.revisada||"—";
 document.getElementById("sugestoes").innerHTML=d.sugestoes.map(s=>"<li>"+s+"</li>").join("");
}
document.getElementById("analisar").onclick=analisar;analisar();
</script></body></html>`
}
