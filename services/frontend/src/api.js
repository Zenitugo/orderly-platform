// All network and storage access lives here, so pages never call fetch directly.
// Each call uses the real API when it exists and falls back to this browser otherwise.
export const SEED = [
  ["Standard widget", "Components", "WG-0001", 12], ["Steel bracket", "Hardware", "BR-0042", 8],
  ["Control board", "Electronics", "CB-0310", 45], ["Cable bundle", "Electronics", "CA-0107", 15],
  ["Aluminium panel", "Hardware", "AP-0220", 30], ["Rubber gasket", "Components", "RG-0033", 3],
  ["Sensor module", "Electronics", "SM-0504", 22], ["Mounting kit", "Hardware", "MK-0071", 18],
  ["LED strip", "Electronics", "LS-0612", 14], ["Power adapter", "Electronics", "PA-0150", 20],
].map(([name, category, ref, price]) => ({ id: ref.toLowerCase(), name, category, ref, price }));

const read = (k, d) => { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch { return d; } };
const write = (k, v) => { try { localStorage.setItem(k, JSON.stringify(v)); } catch { /* storage unavailable */ } };
const json = { "Content-Type": "application/json" };

export const money = n => "$" + Number(n).toFixed(2);
export async function getProducts() {
  try { const r = await fetch("/api/products"); if (r.ok) return { items: await r.json(), live: true }; } catch { /* use fallback */ }
  return { items: [...SEED, ...read("products", [])], live: false };
}

export async function addProduct(p) {
  try { const r = await fetch("/api/products", { method: "POST", headers: json, body: JSON.stringify(p) }); if (r.ok) return { live: true }; } catch { /* use fallback */ }
  write("products", [...read("products", []), { ...p, id: Date.now().toString(36) }]);
  return { live: false };
}

export async function createOrder(body) {
  const r = await fetch("/api/orders", { method: "POST", headers: json, body: JSON.stringify(body) });
  const d = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(d.error || "The order could not be placed. Try again.");
  return d.order_id;
}

export async function recentOrders() {
  const r = await fetch("/api/orders");

  if (!r.ok) {
    throw new Error("Failed to retrieve recent orders");
  }

  const orders = await r.json();

  return orders.map(o => ({
    id: o.order_id,
    item: o.item,
    qty: o.quantity,
    customer: o.customer_id,
    status: o.status,
    failure_reason: o.failure_reason,
    at: new Date(o.created_at).getTime()
  }));
}

export async function getOrder(id) {
  const r = await fetch("/api/orders/" + encodeURIComponent(id));
  const d = await r.json().catch(() => ({}));

  if (!r.ok) {
    throw new Error(d.message || d.error || "Failed to retrieve order");
  }

  return {
    id: d.order_id,
    item: d.item,
    qty: d.quantity,
    customer: d.customer_id,
    status: d.status,
    failure_reason: d.failure_reason,
    at: new Date(d.created_at).getTime()
  };
}
export const saveOrder = o => write("orders", [o, ...recentOrders()].slice(0, 15));
export const findOrder = id => recentOrders().find(o => o.id === id) || { id, item: "Order", qty: "", customer: "", at: Date.now() };

// Real status when GET /api/orders/{id} returns 200; otherwise a labelled simulation.
export async function getStatus(o) {
  const r = await fetch("/api/orders/" + encodeURIComponent(o.id));
  const d = await r.json().catch(() => ({}));

  if (!r.ok) {
    throw new Error(d.message || d.error || "Failed to retrieve order status");
  }

  return {
    status: d.status,
    reason: d.failure_reason,
    sim: false
  };
}