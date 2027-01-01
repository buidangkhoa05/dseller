// One illustrative dataset, so every screen and chart shows the same numbers.
window.DS = (() => {
  const fees = { s: { com: 12, pay: 5, tax: 1.5, fix: 3000 }, t: { com: 13, pay: 5, tax: 1.5, fix: 3000 } };
  const pack = 5000;
  const skus = [
    { id: "KCN-50", name: "Kem chống nắng SPF50+ 50ml", cost: 116000, s: 149000, t: 152000 },
    { id: "SRM-TX", name: "Sữa rửa mặt trà xanh 120ml", cost: 62000, s: 99000, t: 105000 },
    { id: "TN-HC200", name: "Toner hoa cúc 200ml", cost: 78000, s: 159000, t: 165000 },
    { id: "SR-VC15-30", name: "Serum Vitamin C 15% 30ml", cost: 72000, s: 189000, t: 195000 },
    { id: "SR-VC15-15", name: "Serum Vitamin C 15% 15ml", cost: 41000, s: 109000, t: 115000 },
  ];
  // 48 products per marketplace: ready + warning are exported, blocked + draft are skipped.
  const readiness = { s: { ready: 42, warning: 2, blocked: 1, draft: 3 }, t: { ready: 42, warning: 1, blocked: 2, draft: 3 } };
  const pct = (f) => f.com + f.pay + f.tax;
  const up = (n) => Math.ceil(n / 1000) * 1000;
  const profit = (price, cost, f, p = pack) => price * (1 - pct(f) / 100) - f.fix - cost - p;
  const breakeven = (cost, f, p = pack) => up((cost + p + f.fix) / (1 - pct(f) / 100));
  const minPrice = (cost, f, margin, p = pack) => {
    const left = 1 - (pct(f) + margin) / 100;
    return left > 0 ? up((cost + p + f.fix) / left) : null;
  };
  return { fees, pack, skus, readiness, pct, profit, breakeven, minPrice };
})();
