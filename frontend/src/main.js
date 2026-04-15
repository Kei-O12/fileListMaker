import "./style.css";

const appRoot = document.querySelector("#app");

appRoot.innerHTML = `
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
`;

const inputDir = document.querySelector("#inputDir");
const outputDir = document.querySelector("#outputDir");
const browseInput = document.querySelector("#browseInput");
const browseOutput = document.querySelector("#browseOutput");
const submitButton = document.querySelector("#submit");
const resultMessage = document.querySelector("#resultMessage");
const formatInputs = Array.from(document.querySelectorAll("input[name='format']"));

let busy = false;

function backend() {
  return window.go?.main?.App;
}

function selectedFormat() {
  return formatInputs.find((input) => input.checked)?.value ?? "csv";
}

function setResult(kind, message) {
  resultMessage.textContent = message;
  resultMessage.dataset.kind = kind;
}

function updateSubmitState() {
  const ready = inputDir.value.trim() !== "" && outputDir.value.trim() !== "" && !busy;
  submitButton.disabled = !ready;
}

async function browseFolder(target, title) {
  const api = backend();
  if (!api) {
    setResult("error", "Wails バックエンドへ接続できません。");
    return;
  }

  try {
    const chosen = await api.BrowseFolder({
      title,
      defaultPath: target.value.trim(),
    });
    if (chosen) {
      target.value = chosen;
      setResult("info", `${title}を選択しました。`);
      updateSubmitState();
    }
  } catch (error) {
    setResult("error", error?.message ?? String(error));
  }
}

async function createList() {
  const api = backend();
  if (!api) {
    setResult("error", "Wails バックエンドへ接続できません。");
    return;
  }

  busy = true;
  updateSubmitState();
  setResult("info", "リストを作成しています...");

  try {
    const response = await api.CreateList({
      inputDir: inputDir.value.trim(),
      outputDir: outputDir.value.trim(),
      format: selectedFormat(),
    });

    if (response.cancelled) {
      setResult("info", response.message);
      return;
    }

    setResult(
      "success",
      `${response.message} 出力先: ${response.outputPath}`
    );
  } catch (error) {
    setResult("error", error?.message ?? String(error));
  } finally {
    busy = false;
    updateSubmitState();
  }
}

inputDir.addEventListener("input", updateSubmitState);
outputDir.addEventListener("input", updateSubmitState);
formatInputs.forEach((input) => {
  input.addEventListener("change", () => {
    setResult("info", `出力形式: ${selectedFormat()}`);
  });
});

browseInput.addEventListener("click", () => browseFolder(inputDir, "入力元フォルダを選択"));
browseOutput.addEventListener("click", () => browseFolder(outputDir, "出力先フォルダを選択"));
submitButton.addEventListener("click", createList);

updateSubmitState();
