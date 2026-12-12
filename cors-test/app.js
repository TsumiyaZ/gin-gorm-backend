/* ============================================================
   CORS Playground — ยิง request ข้าม origin ไปที่ go-api (Gin)
   เปิดหน้านี้ผ่าน http://localhost:3000 (ห้ามใช้ file://)
   ============================================================ */

const STORAGE_KEY = "cors-playground/settings/v1";

const els = {
  apiBase: document.getElementById("apiBase"),
  credentials: document.getElementById("credentials"),
  timeout: document.getElementById("timeout"),
  originBadge: document.getElementById("originBadge"),
  originCompare: document.getElementById("originCompare"),
  fileWarning: document.getElementById("fileWarning"),
  tests: document.getElementById("tests"),
  log: document.getElementById("log"),
  logCount: document.getElementById("logCount"),
  btnRunAll: document.getElementById("btnRunAll"),
  btnClear: document.getElementById("btnClear"),
};

/* ---------------- test cases ---------------- */

const TESTS = [
  {
    id: "ping",
    title: "GET /ping",
    badge: "Simple",
    tone: "simple",
    desc: "คำขอแบบ simple request — ไม่มี preflight ควรได้ 200 และอ่าน JSON ได้",
    build: () => ({ method: "GET", path: "/ping" }),
  },
  {
    id: "user-by-email",
    title: "GET /users/email/:email",
    badge: "Simple",
    tone: "simple",
    desc: "ทดสอบ path parameter พร้อม encodeURIComponent — ใส่ email ที่มีอยู่ในฐานข้อมูล",
    fields: [
      { name: "email", label: "email", type: "email", placeholder: "user@example.com" },
    ],
    build: (v) => ({
      method: "GET",
      path: `/users/email/${encodeURIComponent(v.email || "")}`,
    }),
  },
  {
    id: "login",
    title: "POST /auth/login",
    badge: "Preflight",
    tone: "preflight",
    desc: "Content-Type: application/json ทำให้ browser ส่ง OPTIONS preflight ก่อน แล้วจึงส่ง POST จริง",
    fields: [
      { name: "email", label: "email", type: "email", placeholder: "user@example.com" },
      { name: "password", label: "password", type: "password", placeholder: "••••••" },
    ],
    build: (v) => ({
      method: "POST",
      path: "/auth/login",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: v.email || "", password: v.password || "" }),
    }),
  },
  {
    id: "custom-header",
    title: "GET /ping + X-Debug",
    badge: "Preflight",
    tone: "preflight",
    desc: "header ที่ไม่อยู่ใน Allow-Headers จะทำให้ preflight ล้มเหลว (ค่าเริ่มต้นของ server ไม่มี X-Debug)",
    build: () => ({
      method: "GET",
      path: "/ping",
      headers: { "X-Debug": "cors-playground" },
    }),
  },
  {
    id: "manual-options",
    title: "OPTIONS /auth/login",
    badge: "Manual preflight",
    tone: "options",
    desc: "ยิง OPTIONS เองเพื่อดู Access-Control-Allow-* ที่ server ตอบกลับ",
    build: () => ({
      method: "OPTIONS",
      path: "/auth/login",
      headers: {
        "Access-Control-Request-Method": "POST",
        "Access-Control-Request-Headers": "content-type",
      },
    }),
  },
  {
    id: "credentials",
    title: "GET /ping (credentials: include)",
    badge: "Expect blocked",
    tone: "danger",
    desc: 'เมื่อ server ใช้ AllowOrigins: "*" ร่วมกับ AllowCredentials: false เบราว์เซอร์จะบล็อก response นี้',
    build: () => ({ method: "GET", path: "/ping", credentials: "include" }),
  },
  {
    id: "no-cors",
    title: "GET /ping (mode: no-cors)",
    badge: "Opaque",
    tone: "warn",
    desc: "no-cors ได้ response แบบ opaque — status 0 อ่าน header/body ไม่ได้ แต่ request ยังวิ่งไปถึง server",
    build: () => ({ method: "GET", path: "/ping", mode: "no-cors" }),
  },
];

/* ---------------- settings ---------------- */

function readSettings() {
  return {
    base: els.apiBase.value.trim().replace(/\/+$/, ""),
    credentials: els.credentials.value,
    timeout: Math.max(1000, Number(els.timeout.value) || 8000),
  };
}

function loadSettings() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return;
    const saved = JSON.parse(raw);
    if (saved.base) els.apiBase.value = saved.base;
    if (saved.credentials) els.credentials.value = saved.credentials;
    if (saved.timeout) els.timeout.value = saved.timeout;
  } catch {
    /* ignore corrupted storage */
  }
}

function saveSettings() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(readSettings()));
  } catch {
    /* storage may be unavailable */
  }
}

function updateOriginInfo() {
  const pageOrigin = location.origin;
  els.originBadge.textContent = `origin: ${pageOrigin === "null" ? "null" : pageOrigin}`;

  const base = readSettings().base;
  let apiOrigin = null;
  try {
    apiOrigin = new URL(base).origin;
  } catch {
    apiOrigin = null;
  }

  if (!apiOrigin) {
    els.originCompare.textContent = "API base URL ไม่ถูกต้อง";
    return;
  }

  const crossOrigin = apiOrigin !== pageOrigin;
  els.originCompare.textContent =
    `page: ${pageOrigin} → api: ${apiOrigin} · ` +
    (crossOrigin ? "cross-origin ✅ (CORS จะถูกบังคับใช้)" : "same-origin ⚠️ (ไม่มี CORS)");
}

function checkFileProtocol() {
  if (location.protocol === "file:") {
    els.fileWarning.hidden = false;
  }
}

/* ---------------- rendering ---------------- */

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text != null) node.textContent = text;
  return node;
}

function renderTests() {
  els.tests.innerHTML = "";

  for (const test of TESTS) {
    const card = el("article", "test-card");
    card.dataset.testId = test.id;

    const head = el("div", "test-head");
    head.append(el("h3", null, test.title), el("span", `badge badge-${test.tone}`, test.badge));
    card.appendChild(head);

    card.appendChild(el("p", "test-desc", test.desc));

    if (test.fields && test.fields.length) {
      const fields = el("div", "fields");
      for (const field of test.fields) {
        const label = el("label", "field");
        label.appendChild(el("span", null, field.label));
        const input = el("input");
        input.type = field.type;
        input.placeholder = field.placeholder || "";
        input.autocomplete = "off";
        input.spellcheck = false;
        input.dataset.field = field.name;
        label.appendChild(input);
        fields.appendChild(label);
      }
      card.appendChild(fields);
    }

    const actions = el("div", "test-actions");
    const runButton = el("button", "btn primary", "Run test");
    runButton.type = "button";
    runButton.addEventListener("click", () => runTest(test, card, runButton));
    actions.appendChild(runButton);
    card.appendChild(actions);

    els.tests.appendChild(card);
  }
}

function readFieldValues(card) {
  const values = {};
  for (const input of card.querySelectorAll("input[data-field]")) {
    values[input.dataset.field] = input.value;
  }
  return values;
}

/* ---------------- result log ---------------- */

function createResultShell(test, spec, url, settings) {
  const article = el("article", "result pending");
  article.dataset.testId = test.id;

  const head = el("div", "result-head");
  head.append(
    el("span", "dot"),
    el("h3", "result-title", test.title),
    el("span", "result-status", "pending…"),
    el("span", "result-time", "")
  );

  const meta = el(
    "div",
    "result-meta",
    `${spec.method || "GET"} ${url} · mode=${spec.mode || "cors"} · credentials=${
      spec.credentials || settings.credentials
    }`
  );

  const body = el("div", "result-body");
  body.appendChild(el("p", "microcopy", "กำลังรอ response…"));

  article.append(head, meta, body);
  return article;
}

function appendResult(article) {
  const empty = els.log.querySelector(".empty");
  if (empty) empty.remove();
  els.log.prepend(article);
  els.logCount.textContent = String(els.log.querySelectorAll(".result").length);
}

function prettyBody(text) {
  if (!text) return "";
  const trimmed = text.trim();
  if (!trimmed) return "";
  try {
    return JSON.stringify(JSON.parse(trimmed), null, 2);
  } catch {
    return trimmed.length > 6000 ? `${trimmed.slice(0, 6000)}\n… (ตัดข้อความ)` : trimmed;
  }
}

function buildHint(outcome, spec) {
  if (outcome.kind === "timeout") {
    return "หมดเวลา (timeout) — ตรวจว่า API รันอยู่จริงและ base URL ถูกต้อง";
  }

  if (outcome.kind === "error") {
    const lines = [
      `เกิดข้อผิดพลาด: ${outcome.name}: ${outcome.message}`,
      "",
      "สาเหตุที่พบบ่อยที่สุด:",
      "• API ไม่ได้รัน หรือ base URL ไม่ถูกต้อง",
      "• Origin ของหน้านี้ไม่ได้รับอนุญาต (AllowOrigins)",
      "• Preflight (OPTIONS) ล้มเหลว เพราะ AllowMethods / AllowHeaders ไม่ครบ",
      '• ใช้ credentials: include แต่ server ตั้ง AllowCredentials: false หรือ AllowOrigins: "*"',
      "",
      "เปิด DevTools → Network / Console เพื่อดู error จริงจากเบราว์เซอร์",
    ];

    if (spec.credentials === "include") {
      lines.push(
        "",
        'หมายเหตุ: เมื่อ credentials เป็น include, Access-Control-Allow-Origin ต้องเป็น origin จริง (ระบุตรง ๆ) ไม่ใช่ "*"'
      );
    }

    return lines.join("\n");
  }

  if (outcome.type === "opaque") {
    return "ได้ opaque response (type=opaque) — status เป็น 0 และอ่าน header/body ไม่ได้ ตามสเปกของ mode: no-cors (แต่ request ถูกส่งไปถึง server แล้ว)";
  }

  if (outcome.status >= 400) {
    return `CORS ผ่าน — เบราว์เซอร์อนุญาตให้อ่าน response ได้ แต่ API ตอบ HTTP ${outcome.status} (${outcome.statusText || "error"}) · ตรวจสอบ body และ credentials ที่ส่งไป`;
  }

  return "CORS ผ่าน — เบราว์เซอร์อนุญาตให้ JavaScript อ่าน response จาก origin นี้ได้";
}

function fillResult(article, spec, settings, outcome) {
  article.classList.remove("pending", "ok", "warn", "danger");

  let tone;
  let statusText;

  if (outcome.kind === "ok" && outcome.type === "opaque") {
    tone = "warn";
    statusText = `OPAQUE · ${outcome.ms} ms`;
  } else if (outcome.kind === "ok" && outcome.status >= 400) {
    tone = "warn";
    statusText = `CORS OK · HTTP ${outcome.status} · ${outcome.ms} ms`;
  } else if (outcome.kind === "ok") {
    tone = "ok";
    statusText = `${outcome.status} ${outcome.statusText || "OK"} · ${outcome.ms} ms`;
  } else if (outcome.kind === "timeout") {
    tone = "danger";
    statusText = `TIMEOUT · ${outcome.ms} ms`;
  } else {
    tone = "danger";
    statusText = `BLOCKED · ${outcome.ms} ms`;
  }

  article.classList.add(tone);
  article.querySelector(".result-status").textContent = statusText;
  article.querySelector(".result-time").textContent = new Date().toLocaleTimeString();

  const body = article.querySelector(".result-body");
  body.innerHTML = "";

  const grid = el("div", "result-grid");

  /* headers */
  const headersBlock = el("div", "result-block");
  headersBlock.appendChild(el("h4", null, "Response headers"));

  if (outcome.kind === "ok" && outcome.headers.length) {
    const table = el("table", "header-table");
    for (const [name, value] of outcome.headers) {
      const row = el("tr");
      row.append(el("th", null, name), el("td", null, value));
      table.appendChild(row);
    }
    headersBlock.appendChild(table);
    headersBlock.appendChild(
      el("p", "microcopy", "เบราว์เซอร์จะแสดงเฉพาะ safelisted header + header ที่อยู่ใน Expose-Headers เท่านั้น")
    );
  } else {
    headersBlock.appendChild(el("p", "microcopy", "ไม่มี header ที่อ่านได้"));
  }

  /* body */
  const bodyBlock = el("div", "result-block");
  bodyBlock.appendChild(el("h4", null, "Response body"));
  const pre = el("pre");
  if (outcome.kind === "ok") {
    const pretty = prettyBody(outcome.body);
    pre.textContent = pretty || "(ว่าง)";
  } else {
    pre.textContent = `${outcome.name}: ${outcome.message}`;
  }
  bodyBlock.appendChild(pre);

  grid.append(headersBlock, bodyBlock);
  body.appendChild(grid);

  /* hint */
  body.appendChild(el("div", `hint hint-${tone}`, buildHint(outcome, spec)));
}

/* ---------------- running tests ---------------- */

async function runTest(test, card, button) {
  const settings = readSettings();
  const values = readFieldValues(card);
  const spec = test.build(values, settings);

  if (!settings.base) {
    alert("กรุณากรอก API base URL ก่อน");
    return;
  }

  const url = settings.base + spec.path;
  const method = spec.method || "GET";

  button.disabled = true;
  button.textContent = "Running…";

  const article = createResultShell(test, { ...spec, method }, url, settings);
  appendResult(article);

  const started = performance.now();
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), settings.timeout);

  let outcome;

  try {
    const response = await fetch(url, {
      method,
      headers: spec.headers,
      body: spec.body,
      mode: spec.mode || "cors",
      credentials: spec.credentials || settings.credentials,
      cache: "no-store",
      signal: controller.signal,
    });

    const ms = Math.round(performance.now() - started);
    let bodyText = "";
    try {
      bodyText = await response.text();
    } catch {
      bodyText = "";
    }

    outcome = {
      kind: "ok",
      status: response.status,
      statusText: response.statusText,
      type: response.type,
      headers: [...response.headers.entries()],
      body: bodyText,
      ms,
    };
  } catch (error) {
    const ms = Math.round(performance.now() - started);
    outcome = {
      kind: error.name === "AbortError" ? "timeout" : "error",
      name: error.name,
      message: error.message,
      ms,
    };
  } finally {
    clearTimeout(timer);
    button.disabled = false;
    button.textContent = "Run test";
  }

  fillResult(article, spec, settings, outcome);
}

async function runAll() {
  els.btnRunAll.disabled = true;
  const originalLabel = els.btnRunAll.textContent;

  for (const test of TESTS) {
    const card = els.tests.querySelector(`[data-test-id="${test.id}"]`);
    if (!card) continue;
    const button = card.querySelector(".btn.primary");
    els.btnRunAll.textContent = `Running ${test.id}…`;
    await runTest(test, card, button);
    await new Promise((resolve) => setTimeout(resolve, 120));
  }

  els.btnRunAll.disabled = false;
  els.btnRunAll.textContent = originalLabel;
}

function clearLog() {
  els.log.innerHTML = "";
  const empty = el("div", "empty", "ยังไม่มีผลลัพธ์ — กด “Run test” เพื่อเริ่มทดสอบ");
  els.log.appendChild(empty);
  els.logCount.textContent = "0";
}

/* ---------------- bootstrap ---------------- */

function init() {
  loadSettings();

  checkFileProtocol();
  updateOriginInfo();
  renderTests();

  els.apiBase.addEventListener("input", () => {
    updateOriginInfo();
    saveSettings();
  });
  els.credentials.addEventListener("change", saveSettings);
  els.timeout.addEventListener("change", saveSettings);

  els.btnRunAll.addEventListener("click", runAll);
  els.btnClear.addEventListener("click", clearLog);
}

init();
