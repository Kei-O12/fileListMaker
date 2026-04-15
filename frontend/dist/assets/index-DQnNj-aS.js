(function(){const e=document.createElement("link").relList;if(e&&e.supports&&e.supports("modulepreload"))return;for(const s of document.querySelectorAll('link[rel="modulepreload"]'))n(s);new MutationObserver(s=>{for(const r of s)if(r.type==="childList")for(const u of r.addedNodes)u.tagName==="LINK"&&u.rel==="modulepreload"&&n(u)}).observe(document,{childList:!0,subtree:!0});function o(s){const r={};return s.integrity&&(r.integrity=s.integrity),s.referrerPolicy&&(r.referrerPolicy=s.referrerPolicy),s.crossOrigin==="use-credentials"?r.credentials="include":s.crossOrigin==="anonymous"?r.credentials="omit":r.credentials="same-origin",r}function n(s){if(s.ep)return;s.ep=!0;const r=o(s);fetch(s.href,r)}})();const h=document.querySelector("#app");h.innerHTML=`
  <main class="shell">
    <section class="panel">
      <header class="panel__header">
        <h1>File List Maker</h1>
        <p class="lead">指定フォルダ直下を名前順で list.md または list.csv に出力します。</p>
      </header>

      <div class="form">
        <label class="field">
          <span class="field__label">入力元フォルダ</span>
          <div class="path-input">
            <input id="inputDir" type="text" placeholder="C:\\Users\\Example\\Input" autocomplete="off" />
            <button id="browseInput" type="button" class="secondary">参照</button>
          </div>
        </label>

        <label class="field">
          <span class="field__label">出力先フォルダ</span>
          <div class="path-input">
            <input id="outputDir" type="text" placeholder="C:\\Users\\Example\\Output" autocomplete="off" />
            <button id="browseOutput" type="button" class="secondary">参照</button>
          </div>
        </label>

        <fieldset class="field">
          <legend class="field__label">出力形式</legend>
          <div class="format-picker" role="radiogroup" aria-label="出力形式">
            <label class="choice">
              <input type="radio" name="format" value="csv" checked />
              <span>CSV</span>
            </label>
            <label class="choice">
              <input type="radio" name="format" value="md" />
              <span>Markdown</span>
            </label>
          </div>
        </fieldset>

        <div class="actions">
          <button id="submit" type="button" class="primary" disabled>リストを作成</button>
        </div>
      </div>

      <section class="result" aria-live="polite">
        <p class="result__title">実行結果</p>
        <p id="resultMessage" class="result__message">入力元フォルダと出力先フォルダを指定してください。</p>
      </section>
    </section>
  </main>
`;const l=document.querySelector("#inputDir"),c=document.querySelector("#outputDir"),g=document.querySelector("#browseInput"),L=document.querySelector("#browseOutput"),f=document.querySelector("#submit"),p=document.querySelector("#resultMessage"),m=Array.from(document.querySelectorAll("input[name='format']"));let d=!1;function b(){var t,e;return(e=(t=window.go)==null?void 0:t.main)==null?void 0:e.App}function y(){var t;return((t=m.find(e=>e.checked))==null?void 0:t.value)??"csv"}function a(t,e){p.textContent=e,p.dataset.kind=t}function i(){const t=l.value.trim()!==""&&c.value.trim()!==""&&!d;f.disabled=!t}async function v(t,e){const o=b();if(!o){a("error","Wails バックエンドへ接続できません。");return}try{const n=await o.BrowseFolder({title:e,defaultPath:t.value.trim()});n&&(t.value=n,a("info",`${e}を選択しました。`),i())}catch(n){a("error",(n==null?void 0:n.message)??String(n))}}async function w(){const t=b();if(!t){a("error","Wails バックエンドへ接続できません。");return}d=!0,i(),a("info","リストを作成しています...");try{const e=await t.CreateList({inputDir:l.value.trim(),outputDir:c.value.trim(),format:y()});if(e.cancelled){a("info",e.message);return}a("success",`${e.message} 出力先: ${e.outputPath}`)}catch(e){a("error",(e==null?void 0:e.message)??String(e))}finally{d=!1,i()}}l.addEventListener("input",i);c.addEventListener("input",i);m.forEach(t=>{t.addEventListener("change",()=>{a("info",`出力形式: ${y()}`)})});g.addEventListener("click",()=>v(l,"入力元フォルダを選択"));L.addEventListener("click",()=>v(c,"出力先フォルダを選択"));f.addEventListener("click",w);i();
