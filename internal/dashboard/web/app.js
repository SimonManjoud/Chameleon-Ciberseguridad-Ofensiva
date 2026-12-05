"use strict";

const $ = (id) => document.getElementById(id);
const numbers = new Intl.NumberFormat("es", { maximumFractionDigits: 2 });
const timeFormat = new Intl.DateTimeFormat("es", { timeStyle: "medium" });
const identities = ["anonymous", "userA", "userB", "forged"];
const pageSize = 7;
const phases = {
  setup: "Configurando",
  confirmation: "Por confirmar",
  cancelled: "Cancelado",
  discovery: "Descubriendo",
  preparing: "Preparando",
  running: "Escaneando",
  reporting: "Guardando reportes",
  finished: "Finalizado",
  partial: "Escaneo parcial",
  error: "Error de ejecución",
};
const reasons = {
  "request-budget": "Se alcanzó el límite de peticiones.",
  "time-budget": "Se alcanzó el tiempo máximo.",
  interrupted: "La auditoría se interrumpió.",
};
const breakers = {
  closed: ["Cerrado", "El cliente permite peticiones."],
  open: ["Abierto", "Peticiones bloqueadas temporalmente."],
  "half-open": ["Semiabierto", "Verificando si el servicio se recuperó."],
};
const labels = { critical: "Crítica", high: "Alta", medium: "Media", low: "Baja" };
const findingDetails = {
  "debug-json": ["Depuración expuesta", "La ruta de depuración expone datos sensibles sin autenticación."],
  "env-file": ["Configuración expuesta", "La API permite descargar un archivo con datos de configuración sensibles."],
  swagger: ["Especificación pública", "La especificación de la API es accesible sin autenticación."],
  headers: ["Falta una cabecera de seguridad", "La respuesta carece de X-Content-Type-Options."],
  cors: ["CORS permisivo", "La API permite solicitudes desde cualquier origen."],
  "alg-none": ["Validación de firma JWT insuficiente", "La API aceptó una identidad con un token sin firma."],
  "weak-secret": ["Clave de firma JWT débil", "La API aceptó una identidad con un token firmado con una clave débil."],
  "login-rate": ["Límite de intentos de acceso ausente", "Los intentos fallidos observados no activaron un bloqueo ni un límite."],
  bola: ["Acceso a un recurso de otra identidad", "Una cuenta recibió el mismo recurso que la cuenta propietaria."],
};

let scan = { endpoints: [], findings: [], finding_count: 0 };
let page = 0;
let receivedScan = false;
const cards = new Map();

function element(tag, className, content) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (content !== undefined) node.textContent = content;
  return node;
}

function setText(id, text) {
  const node = $(id);
  if (node.textContent !== String(text)) node.textContent = text;
}

function renderProgress() {
  const current = scan.executed + scan.resumed;
  const progress = $("progress");
  setText("target", scan.target || "Esperando objetivo");
  setText("module", scan.module ? `Módulo ${scan.module}` : "Módulo pendiente");
  setText("endpoints-count", numbers.format(scan.endpoints.length));
  setText("checks-count", numbers.format(scan.executed));
  setText("phase", phases[scan.phase]);
  $("phase").dataset.phase = scan.phase;
  progress.max = scan.planned || 1;
  progress.value = current;

  const notes = [];
  if (scan.planned) notes.push(`${numbers.format(current)} de ${numbers.format(scan.planned)} en el plan`);
  if (scan.resumed) notes.push(`${numbers.format(scan.resumed)} ya completados`);
  if (scan.failed) notes.push(`${numbers.format(scan.failed)} con error`);
  if (scan.phase === "setup") notes.push("Completa el asistente en la terminal.");
  if (scan.phase === "confirmation") notes.push("Confirma en la terminal para empezar.");
  if (scan.phase === "cancelled") notes.push("El asistente se cerró antes del escaneo.");
  if (scan.phase === "error") notes.push("Revisa la terminal para ver el error.");
  else if (reasons[scan.reason]) notes.push(reasons[scan.reason]);
  if (!notes.length) notes.push("Esperando el plan de ejecución.");
  setText("plan-note", notes.join(" · "));
}

function renderMetrics(metrics) {
  setText("latency", metrics.samples ? numbers.format(metrics.p95_ms) : "—");
  $("latency").title = `${metrics.samples} respuestas en la muestra`;
  setText("rate", metrics.breaker ? numbers.format(metrics.requests_per_second) : "—");
  $("rate").title = `${numbers.format(metrics.attempts)} intentos finalizados en total`;
  const breaker = $("breaker");
  const [label, note] = breakers[metrics.breaker] || ["En espera", "Esperando al cliente HTTP."];
  breaker.dataset.state = metrics.breaker || "waiting";
  breaker.lastElementChild.textContent = label;
  setText("breaker-note", note);
}

function statusBadge(cell) {
  if (!cell) {
    const badge = element("span", "http-status empty", "—");
    badge.title = "Sin actividad observada en esta ejecución";
    return badge;
  }
  const status = cell.status;
  const tone = { 2: "ok", 3: "redirect", 4: "denied", 5: "error" }[Math.floor(status / 100)] || "error";
  const badge = element("span", `http-status ${tone}`, status || "Error");
  badge.title = `${status ? `Última respuesta: HTTP ${status}` : "Último intento sin respuesta HTTP"} · ${cell.responses} respuestas · ${cell.errors} sin respuesta`;
  return badge;
}

function renderMatrix() {
  const query = $("endpoint-query").value.trim().toLowerCase();
  const matching = scan.endpoints.filter(({ method, path }) => `${method} ${path}`.toLowerCase().includes(query));
  const pages = Math.max(1, Math.ceil(matching.length / pageSize));
  page = Math.min(page, pages - 1);
  setText("matrix-total", query ? `${matching.length} de ${scan.endpoints.length}` : `${matching.length} ${matching.length === 1 ? "endpoint" : "endpoints"}`);
  $("pagination").hidden = pages === 1;
  $("previous-page").disabled = page === 0;
  $("next-page").disabled = page === pages - 1;
  setText("page", `${page + 1} / ${pages}`);

  const rows = matching.slice(page * pageSize, (page + 1) * pageSize).map(({ method, path, cells }) => {
    const row = element("tr");
    const endpoint = element("th");
    endpoint.scope = "row";
    const route = element("span", "endpoint");
    const verb = element("span", "method", method);
    verb.dataset.method = method;
    route.append(verb, element("span", "", path));
    endpoint.append(route);
    row.append(endpoint);
    for (const role of identities) {
      const cell = element("td");
      cell.append(statusBadge(cells[role]));
      row.append(cell);
    }
    return row;
  });

  if (!rows.length) {
    const message = scan.endpoints.length ? "Ningún endpoint coincide con la búsqueda." : "Los endpoints aparecen al terminar el descubrimiento.";
    const row = element("tr");
    const info = element("td", "empty-row", message);
    info.colSpan = 5;
    row.append(info);
    rows.push(row);
  }
  $("rows").replaceChildren(...rows);
}

function buildFinding(finding, animate) {
  const card = element("article", animate ? "finding-card finding-new" : "finding-card");
  card.dataset.severity = finding.severity;
  const [title, description] = findingDetails[finding.variant] || findingDetails[finding.check] || ["Hallazgo registrado", "Consulta el reporte de auditoría para ver el detalle."];
  const meta = element("div", "finding-meta");
  const time = element("time", "", timeFormat.format(new Date(finding.timestamp)));
  time.dateTime = finding.timestamp;
  meta.append(element("span", "severity-tag", labels[finding.severity] || finding.severity), element("span", "", finding.owasp));
  if (labels[finding.confidence]) meta.append(element("span", "", `Confianza ${labels[finding.confidence].toLowerCase()}`));
  meta.append(time);
  card.append(meta, element("h3", "", title), element("p", "", description), element("code", "", `${finding.method} ${finding.path}`));
  return card;
}

function renderFindings() {
  const severity = $("severity").value;
  const matching = scan.findings.filter((f) => severity === "all" || f.severity === severity);
  const limited = scan.finding_count > scan.findings.length;
  let count = `${numbers.format(scan.finding_count)} ${scan.finding_count === 1 ? "hallazgo" : "hallazgos"}`;
  if (severity !== "all" || limited) count = `${matching.length} visibles · ${count}`;
  setText("findings-count", numbers.format(scan.finding_count));
  setText("findings-total", count);
  const nodes = matching.reverse().map((f) => cards.get(f.id).node);
  if (!nodes.length) {
    const message = scan.finding_count ? "No hay hallazgos recientes de esta severidad." :
      scan.phase === "finished" ? "La auditoría terminó sin hallazgos." : "Los hallazgos aparecerán aquí cuando se registren.";
    nodes.push(element("p", "empty-findings", message));
  }
  $("findings-feed").replaceChildren(...nodes);
}

function syncFindings() {
  const incoming = new Set(scan.findings.map((f) => f.id));
  let changed = false;
  for (const id of cards.keys()) {
    if (!incoming.has(id)) {
      cards.delete(id);
      changed = true;
    }
  }
  for (const finding of scan.findings) {
    const current = cards.get(finding.id);
    const metadata = JSON.stringify(finding);
    if (current?.metadata !== metadata) {
      cards.set(finding.id, { metadata, node: buildFinding(finding, receivedScan && !current) });
      changed = true;
    }
  }
  return changed;
}

function setConnection(live) {
  const node = $("connection");
  node.dataset.state = live ? "live" : "waiting";
  node.lastElementChild.textContent = live ? "Conectado" : "Reconectando";
}

$("endpoint-query").addEventListener("input", () => { page = 0; renderMatrix(); });
$("previous-page").addEventListener("click", () => { page--; renderMatrix(); });
$("next-page").addEventListener("click", () => { page++; renderMatrix(); });
$("severity").addEventListener("change", renderFindings);

function updateNav() {
  const section = location.hash || "#resumen";
  document.querySelectorAll(".nav-link").forEach((link) => {
    if (link.hash === section) link.setAttribute("aria-current", "location");
    else link.removeAttribute("aria-current");
  });
}
window.addEventListener("hashchange", updateNav);
updateNav();
setText("local-address", location.host);

const stream = new EventSource("/events");
stream.addEventListener("open", () => setConnection(true));
stream.addEventListener("error", () => setConnection(false));
stream.addEventListener("scan", ({ data }) => {
  const lastPhase = scan.phase;
  scan = JSON.parse(data);
  renderProgress();
  renderMatrix();
  if (syncFindings() || scan.phase !== lastPhase) renderFindings();
  receivedScan = true;
});
stream.addEventListener("metrics", ({ data }) => renderMetrics(JSON.parse(data)));
