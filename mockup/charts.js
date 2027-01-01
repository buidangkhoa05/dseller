// Small HTML charts. Every mark has a text value beside it; the tooltip only adds detail.
(() => {
  const STATUS = [["ready", "Sẵn sàng"], ["warning", "Có cảnh báo"], ["blocked", "Bị chặn"], ["draft", "Nháp"]];
  const vnd = (n) => (n < 0 ? "−" : "") + Math.round(Math.abs(n)).toLocaleString("vi-VN") + "₫";

  const stack = (parts, label) =>
    `<div class="bar" role="img" aria-label="${label}">${parts.filter((p) => p.value > 0).map((p) => `<span style="flex:${p.value} 1 0;background:var(${p.color})" data-tip="${p.name}: ${p.text ?? p.value}"></span>`).join("")}</div>
     <ul class="legend">${parts.map((p) => `<li><i style="background:var(${p.color})"></i><span>${p.name}</span><b>${p.text ?? p.value}</b></li>`).join("")}</ul>`;

  const readiness = (ch, name) => {
    const r = DS.readiness[ch];
    return stack(STATUS.map(([k, n]) => ({ name: n, value: r[k], color: "--chart-" + k })), name);
  };

  // Profit per SKU around a zero line: losses go left, profit goes right.
  const profitBars = (ch) => {
    const rows = DS.skus.map((k) => ({ ...k, v: DS.profit(k[ch], k.cost, DS.fees[ch]) })).sort((a, b) => a.v - b.v);
    const min = Math.min(0, ...rows.map((r) => r.v)), max = Math.max(0, ...rows.map((r) => r.v));
    const zero = (-min / (max - min)) * 100;
    return `<div class="hbars">${rows.map((r) => {
      const w = (Math.abs(r.v) / (max - min)) * 100, neg = r.v < 0;
      return `<a class="hbar" href="pricing.html?sku=${r.id}" data-tip="${r.name} · ${vnd(r[ch])}"><span>${r.id}</span><span class="track"><s style="left:${zero}%"></s><i class="${neg ? "neg" : ""}" style="left:${neg ? zero - w : zero}%;width:${w}%;background:var(${neg ? "--chart-loss" : "--chart-profit"})"></i></span><span class="val">${vnd(r.v)}</span></a>`;
    }).join("")}</div>`;
  };

  window.Charts = { stack, readiness, profitBars, vnd };

  document.querySelectorAll("[data-chart=readiness]").forEach((el) => (el.innerHTML = readiness(el.dataset.ch, el.dataset.name)));
  document.querySelectorAll("[data-chart=profit]").forEach((el) => (el.innerHTML = profitBars(el.dataset.ch)));

  let tip;
  const hide = () => { tip?.remove(); tip = null; };
  const show = (el) => {
    hide();
    tip = document.createElement("div"); tip.className = "tip"; tip.textContent = el.dataset.tip;
    document.body.append(tip);
    const r = el.getBoundingClientRect();
    tip.style.left = Math.max(8, Math.min(r.left + r.width / 2 - tip.offsetWidth / 2, innerWidth - tip.offsetWidth - 8)) + "px";
    tip.style.top = Math.max(8, r.top - tip.offsetHeight - 6) + "px";
  };
  ["pointerover", "focusin"].forEach((ev) => document.addEventListener(ev, (e) => { const el = e.target.closest("[data-tip]"); el ? show(el) : hide(); }));
  addEventListener("scroll", hide, true);
})();
