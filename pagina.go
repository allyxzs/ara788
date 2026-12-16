package main

import "strings"

// PaginaHTML: a teia — aranha GraphQL no centro, campos como nós presos
// nos fios radiais; achados viram nós vermelhos/âmbar.
func PaginaHTML() string {
	return strings.NewReplacer("__SCHEMA__", escapar(SchemaDemo), "__QUERY__", escapar(QueryDemo)).Replace(pagina)
}

func escapar(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

const pagina = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 788 · GraphQL Studio — a teia</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;font-family:Georgia,serif;color:#f3ead8;background:#191423}
  .cena{position:relative;height:430px;overflow:hidden;background:radial-gradient(circle at 50% 46%,#2c2145 0,#191423 68%)}
  .teia{position:absolute;left:50%;top:46%;width:640px;height:640px;transform:translate(-50%,-50%);border-radius:50%;
        background:repeating-radial-gradient(circle,transparent 0 52px,rgba(216,200,240,.35) 52px 54px)}
  .fios{position:absolute;left:50%;top:46%;width:640px;height:640px;transform:translate(-50%,-50%)}
  .aranha{position:absolute;left:50%;top:46%;transform:translate(-50%,-50%);text-align:center;z-index:3}
  .aranha .corpo{width:92px;height:92px;margin:0 auto;border-radius:50%;background:radial-gradient(circle at 38% 32%,#4a3670,#241839 70%);
                 border:3px solid #e8b33d;display:flex;align-items:center;justify-content:center;font-size:30px;color:#e8b33d;font-family:ui-monospace,monospace}
  .aranha p{margin:8px 0 0;font-size:13px;letter-spacing:.2em;color:#b8a8d0}
  .no{position:absolute;z-index:2;transform:translate(-50%,-50%);text-align:center}
  .no i{display:block;width:16px;height:16px;margin:0 auto;border-radius:50%;background:#e8b33d;border:3px solid #f3ead8}
  .no span{font-family:ui-monospace,monospace;font-size:13px;background:rgba(25,20,35,.85);padding:1px 7px;border-radius:8px}
  .letreiro{position:absolute;left:30px;top:26px;max-width:400px;z-index:4}
  .letreiro h1{margin:0;font-size:32px}.letreiro small{display:block;font-size:13px;letter-spacing:.26em;color:#e8b33d}
  .letreiro p{font-style:italic;color:#d8c8f0}
  .placa{position:absolute;right:30px;bottom:24px;z-index:4;background:#241839;border:2px solid #e8b33d;border-radius:8px;
         padding:10px 16px;font-family:ui-monospace,monospace;transform:rotate(1.2deg)}
  .placa b{font-size:26px;color:#e8b33d}
  main{max-width:980px;margin:0 auto;padding:28px 22px 56px}
  .veredito{font-size:18px;font-style:italic;border-left:6px solid #e8b33d;padding:10px 16px;background:#241839;border-radius:0 8px 8px 0}
  .achado{display:flex;gap:14px;background:#241839;border:1px solid #4a3670;border-radius:8px;padding:12px 16px;margin:10px 0}
  .achado i{flex:0 0 auto;width:18px;height:18px;border-radius:50%;margin-top:3px}
  .erro i{background:#e4572e}.alerta i{background:#e8b33d}.info i{background:#8f7fc0}
  .achado code{color:#e8b33d}
  .duas{display:grid;grid-template-columns:1fr 1fr;gap:16px}
  @media(max-width:760px){.duas{grid-template-columns:1fr}}
  label{font-size:14px;letter-spacing:.12em;color:#b8a8d0}
  textarea{width:100%;height:260px;margin-top:6px;background:#100c1a;color:#d8f0d0;border:1px solid #4a3670;border-radius:8px;
           font-family:ui-monospace,monospace;font-size:13px;padding:12px}
  button{font-family:inherit;font-size:16px;cursor:pointer;background:#e8b33d;color:#241839;border:none;border-radius:6px;padding:11px 22px;margin-top:14px;font-weight:bold}
  footer{text-align:center;font-style:italic;color:#b8a8d0;padding:0 20px 32px}
</style>
</head>
<body>
<section class="cena" aria-label="Teia de aranha com a aranha GraphQL no centro e campos presos nos fios">
  <div class="teia"></div>
  <svg class="fios" viewBox="0 0 640 640" aria-hidden="true">
    <g stroke="rgba(216,200,240,.5)" stroke-width="1.5">
      <line x1="320" y1="320" x2="320" y2="10"/><line x1="320" y1="320" x2="590" y2="165"/>
      <line x1="320" y1="320" x2="590" y2="475"/><line x1="320" y1="320" x2="320" y2="630"/>
      <line x1="320" y1="320" x2="50" y2="475"/><line x1="320" y1="320" x2="50" y2="165"/>
      <line x1="320" y1="320" x2="540" y2="60"/><line x1="320" y1="320" x2="100" y2="580"/>
    </g>
  </svg>
  <div class="no" style="left:50%;top:9%"><i></i><span>pedidos</span></div>
  <div class="no" style="left:76%;top:24%"><i></i><span>cliente</span></div>
  <div class="no" style="left:79%;top:72%"><i></i><span>itens</span></div>
  <div class="no" style="left:50%;top:90%"><i></i><span>total</span></div>
  <div class="no" style="left:21%;top:72%"><i></i><span>nome</span></div>
  <div class="no" style="left:23%;top:24%"><i></i><span>pedido</span></div>
  <div class="aranha"><div class="corpo">{ }</div><p>GRAPHQL</p></div>
  <div class="letreiro"><h1><small>ARA 788</small>GraphQL Studio</h1>
  <p>Cada campo é um nó na teia. A aranha valida a query contra o schema, pesa o custo de cada fio e fareja o N+1 escondido nas listas.</p></div>
  <div class="placa">custo <b id="custo">…</b> · profundidade <b id="prof">…</b></div>
</section>
<main>
  <p class="veredito" id="veredito">a aranha está inspecionando a teia da demo…</p>
  <div id="achados"></div>
  <h2>Teça a sua query</h2>
  <div class="duas">
    <div><label for="schema">SCHEMA (SDL)</label><textarea id="schema" spellcheck="false">__SCHEMA__</textarea></div>
    <div><label for="query">QUERY</label><textarea id="query" spellcheck="false">__QUERY__</textarea></div>
  </div>
  <button id="analisar" type="button">Pesar a teia</button>
  <span id="aviso" role="status"></span>
</main>
<footer>ARA 788 roda só em 127.0.0.1:7880 — schema e query não saem da sua máquina.</footer>
<script>
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
function render(r){
  $('custo').textContent=r.custo; $('prof').textContent=r.profundidade;
  $('veredito').textContent=r.veredito+' ('+r.campos+' campos)';
  $('achados').innerHTML=r.achados.length?r.achados.map(a=>
    '<div class="achado '+a.severidade+'"><i></i><div><code>'+esc(a.regra)+'</code> <b>'+esc(a.caminho)+'</b><br>'+esc(a.mensagem)+'</div></div>').join('')
    :'<div class="achado info"><i></i><div>Nenhum achado — teia limpa.</div></div>';
}
fetch('/api/demo').then(r=>r.json()).then(d=>render(d.relatorio)).catch(()=>{$('veredito').textContent='API local fora do ar.'});
$('analisar').addEventListener('click',()=>{
  fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({schema:$('schema').value,query:$('query').value})})
    .then(r=>r.json()).then(r=>{$('aviso').textContent='teia pesada: custo '+r.custo+'.';render(r);window.scrollTo({top:430,behavior:'smooth'})})
    .catch(()=>{$('aviso').textContent='Falha ao chamar a API local.'});
});
</script>
</body>
</html>
`
