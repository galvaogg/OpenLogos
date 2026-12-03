"use strict";

const svg = document.querySelector("#board-view");
const content = document.querySelector("#board-content");
const board = JSON.parse(document.querySelector("#board-data").textContent);
const nodes = new Map(board.nodes.map(node => [node.id, node]));
const xml = "http://www.w3.org/2000/svg";

function element(name, attrs, parent, value) {
  const el = document.createElementNS(xml, name);
  for (const [key, attr] of Object.entries(attrs)) el.setAttribute(key, attr);
  if (value !== undefined) el.textContent = value;
  parent.append(el);
  return el;
}

const center = n => ({x: n.x + n.width / 2, y: n.y + n.height / 2});

function edgePoint(from, to) {
  const start = center(from);
  const end = center(to);
  const dx = end.x - start.x;
  const dy = end.y - start.y;
  const rx = Math.abs(dx) / (from.width / 2);
  const ry = Math.abs(dy) / (from.height / 2);
  let length = Math.max(rx, ry);
  if (from.shape === "ellipse") length = Math.hypot(rx, ry);
  if (from.shape === "diamond") length = rx + ry;
  return length ? {x: start.x + dx / length, y: start.y + dy / length} : start;
}

const bounds = board.nodes.flatMap(n => [{x: n.x, y: n.y}, {x: n.x + n.width, y: n.y + n.height}]);
for (const edge of board.edges ?? []) {
  const from = nodes.get(edge.from);
  const to = nodes.get(edge.to);
  const points = edge.points ?? [edgePoint(from, to), edgePoint(to, from)];
  bounds.push(...points);
  element("polyline", {
    points: points.map(p => `${p.x},${p.y}`).join(" "),
    class: "edge", "marker-end": "url(#arrow-end)",
  }, content);
  if (edge.label) {
    const start = points[Math.floor((points.length - 1) / 2)];
    const end = points[Math.floor((points.length + 1) / 2)];
    element("text", {x: (start.x + end.x) / 2, y: (start.y + end.y) / 2 - 8, class: "edge-label"}, content, edge.label);
  }
}

for (const node of board.nodes) {
  const {x, y, width, height, shape} = node;
  const cx = x + width / 2;
  const cy = y + height / 2;
  const attrs = {class: `node-shape node-${shape}`};
  let insetX = 0;
  let insetY = 0;
  if (shape === "ellipse") {
    element("ellipse", {...attrs, cx, cy, rx: width / 2, ry: height / 2}, content);
    insetX = width * 0.12;
    insetY = height * 0.1;
  } else if (shape === "diamond") {
    element("polygon", {...attrs, points: `${cx},${y} ${x + width},${cy} ${cx},${y + height} ${x},${cy}`}, content);
    insetX = width * 0.17;
    insetY = height * 0.16;
  } else if (shape !== "text") {
    element("rect", {...attrs, x, y, width, height, rx: Math.min(12, height / 4)}, content);
  }
  const box = element("foreignObject", {x: x + insetX, y: y + insetY, width: width - 2 * insetX, height: height - 2 * insetY}, content);
  const text = document.createElement("div");
  text.className = "node-copy";
  const title = document.createElement("strong");
  title.textContent = node.label;
  text.append(title);
  if (node.detail) {
    const detail = document.createElement("span");
    detail.textContent = node.detail;
    text.append(detail);
  }
  box.append(text);
}

const left = Math.min(...bounds.map(p => p.x));
const right = Math.max(...bounds.map(p => p.x));
const top = Math.min(...bounds.map(p => p.y));
const bottom = Math.max(...bounds.map(p => p.y));
let baseZoom = 1;
let zoom = 1;
let x = 0;
let y = 0;

function draw() {
  content.setAttribute("transform", `translate(${x} ${y}) scale(${zoom})`);
}

function fit() {
  const {width, height} = svg.getBoundingClientRect();
  baseZoom = Math.min(width / (right - left + 48), height / (bottom - top + 48), 2);
  zoom = baseZoom;
  x = (width - (left + right) * zoom) / 2;
  y = (height - (top + bottom) * zoom) / 2;
  draw();
}

function zoomAt(factor, anchor) {
  const next = Math.max(baseZoom / 4, Math.min(Math.max(4, baseZoom * 16), zoom * factor));
  x = anchor.x - (anchor.x - x) * next / zoom;
  y = anchor.y - (anchor.y - y) * next / zoom;
  zoom = next;
  draw();
}

function viewportCenter() {
  const {width, height} = svg.getBoundingClientRect();
  return {x: width / 2, y: height / 2};
}

function pointerPoint(event) {
  const rect = svg.getBoundingClientRect();
  return {x: event.clientX - rect.left, y: event.clientY - rect.top};
}

const pointers = new Map();
const midpoint = (a, b) => ({x: (a.x + b.x) / 2, y: (a.y + b.y) / 2});
const distance = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);

svg.addEventListener("pointerdown", event => {
  if (event.button !== 0 || pointers.size >= 2) return;
  svg.setPointerCapture(event.pointerId);
  pointers.set(event.pointerId, pointerPoint(event));
});
svg.addEventListener("pointermove", event => {
  if (!pointers.has(event.pointerId)) return;
  const before = [...pointers.values()];
  pointers.set(event.pointerId, pointerPoint(event));
  const after = [...pointers.values()];
  if (before.length === 2) {
    const span = distance(...before);
    const origin = midpoint(...before);
    if (span > 0) zoomAt(distance(...after) / span, origin);
    const current = midpoint(...after);
    x += current.x - origin.x;
    y += current.y - origin.y;
  } else {
    x += after[0].x - before[0].x;
    y += after[0].y - before[0].y;
  }
  draw();
});
for (const type of ["pointerup", "pointercancel", "lostpointercapture"]) {
  svg.addEventListener(type, event => pointers.delete(event.pointerId));
}

svg.addEventListener("wheel", event => {
  event.preventDefault();
  const steps = event.deltaMode === 0 ? event.deltaY / 150 : Math.sign(event.deltaY);
  zoomAt(Math.exp(-Math.max(-2, Math.min(2, steps)) / 4), pointerPoint(event));
}, {passive: false});
svg.addEventListener("keydown", event => {
  switch (event.key) {
    case "ArrowUp": y += 40; break;
    case "ArrowDown": y -= 40; break;
    case "ArrowLeft": x += 40; break;
    case "ArrowRight": x -= 40; break;
    case "+":
    case "=": zoomAt(1.25, viewportCenter()); break;
    case "-": zoomAt(0.8, viewportCenter()); break;
    case "0":
    case "Home": fit(); break;
    default: return;
  }
  event.preventDefault();
  draw();
});

document.querySelector("#zoom-in").addEventListener("click", () => zoomAt(1.25, viewportCenter()));
document.querySelector("#zoom-out").addEventListener("click", () => zoomAt(0.8, viewportCenter()));
document.querySelector("#zoom-reset").addEventListener("click", fit);
new ResizeObserver(fit).observe(svg);
fit();
