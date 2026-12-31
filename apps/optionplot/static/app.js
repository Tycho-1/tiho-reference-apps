const tabs = document.querySelectorAll("[data-tab]");
const panels = document.querySelectorAll("[data-panel]");
const form = document.getElementById("controls");
const statusEl = document.getElementById("status");
const go = document.getElementById("go");

const fields = ["st", "k", "r", "sigma", "t"];
let timer = 0;
let clipSeq = 0;
let requestSeq = 0;

fields.forEach((id) => {
  const input = document.getElementById(id);
  input.addEventListener("input", () => {
    paintReadout(id);
    clearTimeout(timer);
    timer = setTimeout(compute, 140);
  });
});

form.addEventListener("submit", (event) => {
  event.preventDefault();
  clearTimeout(timer);
  compute();
});

tabs.forEach((btn) => {
  btn.addEventListener("click", () => selectTab(btn.dataset.tab));
});

fields.forEach(paintReadout);
compute();

function selectTab(id) {
  tabs.forEach((btn) => {
    btn.setAttribute("aria-selected", btn.dataset.tab === id ? "true" : "false");
  });
  panels.forEach((panel) => {
    panel.hidden = panel.dataset.panel !== id;
  });
}

function paintReadout(id) {
  const out = document.getElementById(id + "-out");
  if (!out) return;
  const v = Number(document.getElementById(id).value);
  if (!Number.isFinite(v)) {
    out.textContent = "";
    return;
  }
  if (id === "r" || id === "sigma") {
    out.textContent = v.toFixed(2) + " (" + Math.round(v * 100) + "%)";
    return;
  }
  if (id === "t") {
    out.textContent = trimNum(v) + (v === 1 ? " year" : " years");
    return;
  }
  out.textContent = trimNum(v);
}

function trimNum(v) {
  return String(Math.round(v * 100) / 100);
}

function readParams() {
  const params = {};
  for (const id of fields) {
    params[id] = Number(document.getElementById(id).value);
  }
  return params;
}

async function compute() {
  const params = readParams();
  const seq = ++requestSeq;
  go.disabled = true;
  setStatus("Working…");
  try {
    const res = await fetch("/api/quote", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(params),
    });
    const data = await res.json();
    if (seq !== requestSeq) return;
    if (!res.ok) {
      throw new Error(data.error || "Could not calculate");
    }
    render(data);
    setStatus("Ready");
  } catch (err) {
    if (seq !== requestSeq) return;
    setStatus(err.message || "Could not calculate", true);
  } finally {
    if (seq === requestSeq) go.disabled = false;
  }
}

function setStatus(text, isError) {
  statusEl.textContent = text;
  statusEl.classList.toggle("error", Boolean(isError));
}

function render(data) {
  document.getElementById("px-call").textContent = money(data.call);
  document.getElementById("px-put").textContent = money(data.put);
  document.getElementById("px-c").textContent = money(data.call);
  document.getElementById("px-p").textContent = money(data.put);
  document.getElementById("px-kd").textContent = money(data.discountedK);
  document.getElementById("px-s").textContent = money(data.st);
  document.getElementById("px-csum").textContent = money(data.callPlusK);
  document.getElementById("px-psum").textContent = money(data.putPlusStock);
  const yearWord = data.t === 1 ? "year" : "years";
  document.getElementById("px-used").textContent =
    "S = " + money(data.st) +
    "  ·  K = " + money(data.k) +
    "  ·  r = " + data.r.toFixed(2) +
    "  ·  σ = " + data.sigma.toFixed(2) +
    "  ·  T = " + trimNum(data.t) + " " + yearWord;

  const gap = Math.abs(data.callPlusK - data.putPlusStock);
  const match = document.getElementById("px-match");
  match.classList.toggle("bad", gap >= 1e-6);
  match.textContent = gap < 1e-6
    ? "The two sides are equal, so put-call parity holds."
    : "The two sides differ by " + gap.toExponential(2) + ".";

  drawAll("charts-profit", data.profit);
  drawAll("charts-sens1", data.sensitivitySpotStrike);
  drawAll("charts-sens2", data.sensitivityVolRateTime);
  drawAll("charts-greeks1", data.greeksI);
  drawAll("charts-greeks2", data.greeksII);
}

function money(v) {
  return Number(v).toFixed(6);
}

function drawAll(id, curves) {
  const host = document.getElementById(id);
  host.replaceChildren();
  for (const curve of curves) {
    const card = document.createElement("div");
    card.className = "card chart";
    card.append(lineChart(curve));
    host.append(card);
  }
}

function lineChart(curve) {
  const W = 560;
  const H = 330;
  const m = { t: 36, r: 16, b: 48, l: 62 };
  const iw = W - m.l - m.r;
  const ih = H - m.t - m.b;
  const xAxis = axis(curve.x, 4);
  const yAxis = axis(curve.y, 4);
  const xSpan = xAxis.end - xAxis.start || 1;
  const ySpan = yAxis.end - yAxis.start || 1;
  const xScale = (x) => m.l + ((x - xAxis.start) / xSpan) * iw;
  const yScale = (y) => m.t + ((yAxis.end - y) / ySpan) * ih;

  const svg = svgEl("svg");
  svg.setAttribute("viewBox", `0 0 ${W} ${H}`);
  svg.setAttribute("role", "img");
  svg.setAttribute("aria-label", curve.title + " against " + curve.xlab);
  svg.setAttribute("font-family", "Inter, ui-sans-serif, system-ui, sans-serif");
  svg.setAttribute("font-size", "12");

  const clipId = "clip" + (++clipSeq);
  const defs = svgEl("defs");
  const clip = svgEl("clipPath");
  clip.setAttribute("id", clipId);
  const clipRect = svgEl("rect");
  clipRect.setAttribute("x", m.l);
  clipRect.setAttribute("y", m.t);
  clipRect.setAttribute("width", iw);
  clipRect.setAttribute("height", ih);
  clip.append(clipRect);
  defs.append(clip);
  svg.append(defs);

  for (const tick of xAxis.ticks) {
    svg.append(gridLine(xScale(tick), m.t, xScale(tick), m.t + ih));
  }
  for (const tick of yAxis.ticks) {
    svg.append(gridLine(m.l, yScale(tick), m.l + iw, yScale(tick)));
  }

  const frame = svgEl("rect");
  frame.setAttribute("x", m.l);
  frame.setAttribute("y", m.t);
  frame.setAttribute("width", iw);
  frame.setAttribute("height", ih);
  frame.setAttribute("fill", "none");
  frame.setAttribute("stroke", "#222");
  svg.append(frame);

  if (yAxis.start <= 0 && yAxis.end >= 0) {
    const zero = svgEl("line");
    zero.setAttribute("x1", m.l);
    zero.setAttribute("x2", m.l + iw);
    zero.setAttribute("y1", yScale(0));
    zero.setAttribute("y2", yScale(0));
    zero.setAttribute("stroke", "#1f4e79");
    zero.setAttribute("stroke-width", "1.25");
    svg.append(zero);
  }

  if (curve.marker >= xAxis.start && curve.marker <= xAxis.end) {
    const mark = svgEl("line");
    const mx = xScale(curve.marker);
    mark.setAttribute("x1", mx);
    mark.setAttribute("x2", mx);
    mark.setAttribute("y1", m.t);
    mark.setAttribute("y2", m.t + ih);
    mark.setAttribute("stroke", "#6b6256");
    mark.setAttribute("stroke-dasharray", "4 3");
    svg.append(mark);
    const tag = svgEl("text");
    tag.setAttribute("x", mx + 4);
    tag.setAttribute("y", m.t + 12);
    tag.setAttribute("fill", "#6b6256");
    tag.textContent = curve.markerLabel;
    svg.append(tag);
  }

  const series = svgEl("polyline");
  series.setAttribute("fill", "none");
  series.setAttribute("stroke", "#c4311a");
  series.setAttribute("stroke-width", "1.75");
  series.setAttribute("stroke-linejoin", "round");
  series.setAttribute("clip-path", "url(#" + clipId + ")");
  series.setAttribute("points", curve.x.map((x, i) => xScale(x).toFixed(2) + "," + yScale(curve.y[i]).toFixed(2)).join(" "));
  svg.append(series);

  const title = svgEl("text");
  title.setAttribute("x", m.l + iw / 2);
  title.setAttribute("y", 20);
  title.setAttribute("text-anchor", "middle");
  title.setAttribute("font-size", "14");
  title.setAttribute("font-weight", "600");
  title.textContent = curve.title;
  svg.append(title);

  for (const tick of yAxis.ticks) {
    const label = svgEl("text");
    label.setAttribute("x", m.l - 8);
    label.setAttribute("y", yScale(tick) + 4);
    label.setAttribute("text-anchor", "end");
    label.setAttribute("fill", "#333");
    label.textContent = formatTick(tick);
    svg.append(label);
  }
  for (const tick of xAxis.ticks) {
    const label = svgEl("text");
    label.setAttribute("x", xScale(tick));
    label.setAttribute("y", m.t + ih + 16);
    label.setAttribute("text-anchor", "middle");
    label.setAttribute("fill", "#333");
    label.textContent = formatTick(tick);
    svg.append(label);
  }

  const xlab = svgEl("text");
  xlab.setAttribute("x", m.l + iw / 2);
  xlab.setAttribute("y", H - 8);
  xlab.setAttribute("text-anchor", "middle");
  xlab.setAttribute("fill", "#333");
  xlab.textContent = curve.xlab;
  svg.append(xlab);

  return svg;
}

function gridLine(x1, y1, x2, y2) {
  const line = svgEl("line");
  line.setAttribute("x1", x1);
  line.setAttribute("y1", y1);
  line.setAttribute("x2", x2);
  line.setAttribute("y2", y2);
  line.setAttribute("stroke", "#ece7dc");
  return line;
}

function axis(values, count) {
  let min = Math.min(...values);
  let max = Math.max(...values);
  if (min > 0) min = 0;
  if (max < 0) max = 0;
  if (!(max - min > 1e-12)) {
    min -= 1;
    max += 1;
  }
  let step = niceStep(max - min, count);
  let start = Math.floor(min / step) * step;
  let end = Math.ceil(max / step) * step;
  if (!(end > start)) end = start + step;
  let n = Math.round((end - start) / step);
  if (n > 8) {
    step *= 2;
    start = Math.floor(min / step) * step;
    end = Math.ceil(max / step) * step;
    n = Math.round((end - start) / step);
  }
  const ticks = [];
  for (let i = 0; i <= n; i++) {
    const v = start + i * step;
    ticks.push(Math.abs(v) < step * 1e-6 ? 0 : v);
  }
  return { start, end, ticks };
}

function niceStep(span, count) {
  const raw = span / count;
  const pow = 10 ** Math.floor(Math.log10(raw));
  const err = raw / pow;
  const nice = err <= 1.5 ? 1 : err <= 3 ? 2 : err <= 7 ? 5 : 10;
  return nice * pow;
}

function formatTick(v) {
  const a = Math.abs(v);
  if (a !== 0 && (a >= 10000 || a < 0.001)) return v.toExponential(1);
  if (a >= 100) return v.toFixed(0);
  if (a >= 10) return v.toFixed(1);
  if (a >= 1) return v.toFixed(2);
  return v.toFixed(3);
}

function svgEl(name) {
  return document.createElementNS("http://www.w3.org/2000/svg", name);
}
