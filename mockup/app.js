// Mockup only: shared shell, icons and small interactions. No data is saved.
(() => {
  const P = {
    home: "M3 11 12 4l9 7M5 10v10h14V10",
    box: "M21 8 12 3 3 8v8l9 5 9-5ZM3 8l9 5 9-5M12 13v8",
    upload: "M12 15V4m0 0L8 8m4-4 4 4M4 15v5h16v-5",
    download: "M12 4v11m0 0-4-4m4 4 4-4M4 16v4h16v-4",
    check: "m4 12 5 5L20 6",
    shield: "M12 3 5 6v6c0 4 3 7 7 9 4-2 7-5 7-9V6ZM9 12l2 2 4-4",
    tag: "M4 4h7l9 9-7 7-9-9ZM8.5 8.5h.01",
    file: "M6 3h8l4 4v14H6ZM14 3v5h4M9 13h6M9 17h6",
    link: "M10 14a4 4 0 0 0 6 0l3-3a4 4 0 0 0-6-6l-1 1m2 4a4 4 0 0 0-6 0l-3 3a4 4 0 0 0 6 6l1-1",
    send: "M21 3 10 14M21 3l-7 18-4-7-7-4Z",
    chart: "M4 20V4M4 20h16M8 16v-4m5 4V8m5 8v-6",
    card: "M3 6h18v12H3ZM3 10h18",
    gear: "M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6ZM12 2v3m0 14v3M2 12h3m14 0h3M5 5l2 2m10 10 2 2M19 5l-2 2M7 17l-2 2",
    menu: "M4 6h16M4 12h16M4 18h16",
    store: "M4 10v10h16V10M3 10l2-6h14l2 6ZM9 20v-6h6v6",
    alert: "M12 4 2 20h20ZM12 10v4m0 3h.01",
    x: "M6 6l12 12M18 6 6 18",
    info: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Zm0 8v5m0-8h.01",
    clock: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Zm0 4v5l3 2",
    plus: "M12 5v14M5 12h14",
    spark: "M12 3l2 6 6 2-6 2-2 6-2-6-6-2 6-2ZM19 3v4m-2-2h4",
    image: "M4 5h16v14H4ZM4 16l5-5 4 4 3-3 4 4M15 9h.01",
    globe: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18",
    bell: "M6 16V10a6 6 0 0 1 12 0v6l2 2H4ZM10 21h4",
  };
  const icon = (n) => `<svg class="ic" viewBox="0 0 24 24" aria-hidden="true"><path d="${P[n] || P.info}"/></svg>`;

  const NAV = [
    ["", [["dashboard", "Tổng quan", "home"]]],
    ["Đăng bán", [["products", "Sản phẩm", "box"], ["import", "Nhập từ Excel", "upload"], ["check", "Kiểm lỗi", "shield", 7], ["pricing", "Tính giá", "tag"], ["export", "Xuất file", "download"], ["documents", "Giấy tờ", "file", 2]]],
    ["Đăng qua API", [["channels", "Kết nối gian hàng", "link"], ["publish", "Trạng thái đăng", "send"]]],
    ["Quản lý", [["reports", "Lãi theo SKU", "chart"], ["plans", "Gói cước", "card"], ["settings", "Cài đặt", "gear"]]],
  ];

  const lang = window.I18N?.lang || "vi";
  const langSwitch = `<div class="lang" role="group" aria-label="Ngôn ngữ / Language">${["vi", "en"].map((l) => `<button type="button" data-lang="${l}" aria-pressed="${l === lang}" lang="${l}" aria-label="${l === "vi" ? "Tiếng Việt" : "English"}">${l.toUpperCase()}</button>`).join("")}</div>`;
  document.querySelector("[data-lang-slot]")?.insertAdjacentHTML("beforeend", langSwitch);
  document.addEventListener("click", (e) => { const b = e.target.closest("[data-lang]"); if (b) window.I18N.set(b.dataset.lang); });

  const page = document.body.dataset.page;
  const main = document.querySelector("main");
  if (page && main) {
    const nav = NAV.map(([g, items]) =>
      (g ? `<div class="group">${g}</div>` : "") +
      items.map(([id, label, ic, n]) =>
        `<a class="item" href="${id}.html"${id === page || (page === "product-edit" && id === "products") ? ' aria-current="page"' : ""}>${icon(ic)}<span>${label}</span>${n ? `<span class="count">${n}<span class="sr"> mục cần xử lý</span></span>` : ""}</a>`
      ).join("")).join("");
    main.id = "main"; main.className = "main"; main.tabIndex = -1;
    main.insertAdjacentHTML("beforebegin",
      `<a class="skip" href="#main">Bỏ qua menu</a>
       <aside class="side" id="side"><a class="brand" href="index.html"><b>D</b>DSeller</a><nav aria-label="Menu chính">${nav}</nav></aside>
       <header class="top">
         <button class="btn ghost icon menu-btn" aria-label="Mở menu" aria-expanded="false" aria-controls="side">${icon("menu")}</button>
         <span class="shop">${icon("store")}<span>Mộc Beauty</span></span>
         <span class="badge info hide-sm">Bản mockup, dữ liệu minh họa</span>
         <div class="right">
           <button type="button" class="btn sm" data-open="dlg-assist" aria-label="Trợ lý DSeller">${icon("spark")}<span class="lbl">Trợ lý</span></button>
           ${langSwitch}
           <a class="btn ghost icon" href="check.html" aria-label="Thông báo: 7 lỗi cần sửa">${icon("bell")}</a>
           <a class="avatar" href="settings.html" aria-label="Tài khoản của Lan Anh">LA</a>
         </div>
       </header>`);
  }

  document.querySelectorAll("[data-i]").forEach((el) => (el.outerHTML = icon(el.dataset.i)));

  // Label cells so tables can stack as cards on phones.
  document.querySelectorAll("table.cards").forEach((t) => {
    const heads = [...t.querySelectorAll("thead th")].map((th) => (th.querySelector(".sr, input") ? "" : th.textContent.trim()));
    t.querySelectorAll("tbody tr").forEach((tr) => [...tr.cells].forEach((td, i) => (td.dataset.label = heads[i] || "")));
  });

  const live = document.createElement("div");
  live.className = "toast"; live.setAttribute("role", "status");
  document.body.append(live);
  let timer;
  const toast = (m, undo) => {
    live.textContent = m;
    if (undo) {
      const b = document.createElement("button"); b.type = "button"; b.textContent = "Hoàn tác";
      b.onclick = () => { undo(); live.textContent = ""; };
      live.append(b);
    }
    clearTimeout(timer); timer = setTimeout(() => (live.textContent = ""), undo ? 8000 : 4000);
  };

  const side = document.getElementById("side");
  const menuBtn = document.querySelector(".menu-btn");
  const setMenu = (open) => {
    if (!side) return;
    side.classList.toggle("open", open);
    menuBtn.setAttribute("aria-expanded", open);
    document.querySelector(".scrim")?.remove();
    if (open) {
      const s = document.createElement("div"); s.className = "scrim"; s.onclick = () => setMenu(false);
      document.body.append(s); side.querySelector("a.item").focus();
    }
  };
  menuBtn?.addEventListener("click", () => setMenu(!side.classList.contains("open")));
  addEventListener("keydown", (e) => { if (e.key === "Escape" && side?.classList.contains("open")) { setMenu(false); menuBtn.focus(); } });

  const syncBulk = (table) => {
    const bar = document.querySelector(`[data-bulk="${table.id}"]`);
    if (!bar) return;
    const boxes = [...table.querySelectorAll("tbody input[type=checkbox]")].filter((b) => !b.closest("tr").hidden);
    const n = boxes.filter((b) => b.checked).length;
    bar.hidden = n === 0;
    bar.querySelector("[data-count]").textContent = n;
    table.closest(".card").querySelectorAll("[data-selectall]").forEach((all) => { all.checked = n > 0 && n === boxes.length; all.indeterminate = n > 0 && n < boxes.length; });
  };

  document.addEventListener("click", (e) => {
    const t = e.target.closest("[data-open],[data-close],[data-toast],[data-swap],[data-chip],[role=tab],[data-remove]");
    if (!t) return;
    const d = t.dataset;
    if (d.open) document.getElementById(d.open).showModal();
    if (d.close !== undefined) t.closest("dialog").close();
    if (d.toast) toast(d.toast);
    if (d.swap) {
      goStep(d.swap.split(":")[1]);
    }
    if (d.remove !== undefined) {
      const row = t.closest("tr, li");
      row.hidden = true;
      toast("Đã xóa dòng", () => { row.hidden = false; });
    }
    if (d.chip !== undefined) {
      t.parentElement.querySelectorAll("[data-chip]").forEach((c) => c.setAttribute("aria-pressed", c === t));
      applyFilter(t.parentElement.dataset.for);
    }
    if (t.getAttribute("role") === "tab") { selectTab(t); history.replaceState(null, "", "#" + t.getAttribute("aria-controls")); }
  });

  const selectTab = (tab) => {
    tab.parentElement.querySelectorAll("[role=tab]").forEach((b) => {
      const on = b === tab;
      b.setAttribute("aria-selected", on); b.tabIndex = on ? 0 : -1;
      document.getElementById(b.getAttribute("aria-controls")).hidden = !on;
    });
  };
  document.querySelectorAll("[role=tablist]").forEach((list) => {
    const tabs = [...list.querySelectorAll("[role=tab]")];
    selectTab(tabs.find((t) => "#" + t.getAttribute("aria-controls") === location.hash) || tabs[0]);
    list.addEventListener("keydown", (e) => {
      const i = tabs.indexOf(document.activeElement);
      const step = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
      if (!step || i < 0) return;
      const next = tabs[(i + step + tabs.length) % tabs.length];
      next.focus(); selectTab(next); history.replaceState(null, "", "#" + next.getAttribute("aria-controls")); e.preventDefault();
    });
  });

  const showStep = (id) => {
    document.querySelectorAll("[data-step]").forEach((x) => (x.hidden = x.id !== id));
    const el = document.getElementById(id);
    el.tabIndex = -1; el.focus();
  };
  const goStep = (id) => { history.pushState(null, "", "#" + id); showStep(id); };
  const steps = [...document.querySelectorAll("[data-step]")];
  if (steps.length) {
    const fromUrl = () => showStep(steps.find((x) => "#" + x.id === location.hash)?.id || steps[0].id);
    addEventListener("popstate", fromUrl);
    if (location.hash) fromUrl();
  }

  const applyFilter = (id) => {
    const table = document.getElementById(id);
    const q = (document.querySelector(`[data-filter="${id}"]`)?.value || "").trim().toLowerCase();
    const chip = document.querySelector(`[data-for="${id}"] [aria-pressed="true"]`)?.dataset.chip || "";
    let shown = 0;
    table.querySelectorAll("tbody tr").forEach((tr) => {
      const ok = tr.textContent.toLowerCase().includes(q) && (!chip || (tr.dataset.tags || "").split(" ").includes(chip));
      tr.hidden = !ok;
      if (ok) shown++; else tr.querySelectorAll("input[type=checkbox]").forEach((b) => (b.checked = false));
    });
    const empty = document.querySelector(`[data-empty="${id}"]`);
    if (empty) empty.hidden = shown > 0;
    syncBulk(table);
  };
  document.addEventListener("input", (e) => { if (e.target.dataset.filter) applyFilter(e.target.dataset.filter); });
  document.addEventListener("change", (e) => {
    const table = e.target.closest(".card")?.querySelector("table[id]");
    if (e.target.matches("[data-selectall]")) {
      table.querySelectorAll("tbody tr:not([hidden]) input[type=checkbox]").forEach((b) => (b.checked = e.target.checked));
    }
    if (table && e.target.type === "checkbox") syncBulk(table);
  });

  // Forms: inline errors plus a linked summary.
  const message = (f) => {
    if (f.validity.valueMissing) return "Vui lòng điền trường này.";
    if (f.validity.typeMismatch) return "Email chưa đúng định dạng, ví dụ ten@shop.vn.";
    if (f.validity.tooShort) return `Cần ít nhất ${f.minLength} ký tự.`;
    if (f.validity.rangeUnderflow) return `Giá trị nhỏ nhất là ${f.min}.`;
    return "Giá trị chưa hợp lệ.";
  };
  const showError = (f) => {
    const box = f.closest(".field");
    if (!box) return;
    box.querySelector(".err")?.remove();
    const bad = !f.checkValidity();
    f.setAttribute("aria-invalid", bad);
    if (bad) {
      box.insertAdjacentHTML("beforeend", `<span class="err" id="${f.id}-err">${message(f)}</span>`);
      f.setAttribute("aria-describedby", f.id + "-err");
    } else f.removeAttribute("aria-describedby");
  };
  document.querySelectorAll("form[data-validate]").forEach((form) => {
    form.noValidate = true;
    form.addEventListener("focusout", (e) => { if (e.target.matches("input,select,textarea") && e.target.value) showError(e.target); });
    form.addEventListener("input", (e) => { if (e.target.getAttribute("aria-invalid") === "true") showError(e.target); });
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      form.querySelector(".summary")?.remove();
      document.title = document.title.replace(/^Lỗi: /, "");
      const fields = [...form.querySelectorAll("input,select,textarea")].filter((f) => f.willValidate);
      fields.forEach(showError);
      const bad = fields.filter((f) => !f.checkValidity());
      if (!bad.length) {
        form.closest("dialog")?.close();
        if (form.dataset.next) location.href = form.dataset.next; else toast(form.dataset.done || "Đã lưu");
        return;
      }
      document.title = "Lỗi: " + document.title;
      form.insertAdjacentHTML("afterbegin", `<div class="note-box bad summary" role="alert" tabindex="-1"><div><b>Còn ${bad.length} trường cần sửa</b>${bad.map((f) => `<div><a href="#${f.id}">${f.labels[0]?.textContent || f.id}: ${message(f)}</a></div>`).join("")}</div></div>`);
      const s = form.querySelector(".summary");
      s.addEventListener("click", (ev) => {
        const a = ev.target.closest("a");
        if (!a) return;
        ev.preventDefault();
        const f = document.getElementById(a.hash.slice(1));
        const panel = f.closest("[role=tabpanel]");
        if (panel) selectTab(document.querySelector(`[aria-controls="${panel.id}"]`));
        f.focus();
      });
      s.focus();
    });
  });

  // Sortable columns: <th data-sort><button>…</button></th>
  document.querySelectorAll("th[data-sort] button").forEach((b) => b.addEventListener("click", () => {
    const th = b.closest("th"), table = th.closest("table"), i = th.cellIndex;
    const dir = th.getAttribute("aria-sort") === "ascending" ? -1 : 1;
    table.querySelectorAll("th[aria-sort]").forEach((x) => x.removeAttribute("aria-sort"));
    th.setAttribute("aria-sort", dir === 1 ? "ascending" : "descending");
    const key = (tr) => {
      const text = tr.cells[i].textContent.trim();
      return th.dataset.sort === "num" ? Number(text.replace("−", "-").replace(/[^\d-]/g, "") || 0) : text;
    };
    const rows = [...table.tBodies[0].rows].sort((a, z) => {
      const x = key(a), y = key(z);
      return dir * (typeof x === "number" ? x - y : x.localeCompare(y, "vi"));
    });
    table.tBodies[0].append(...rows);
  }));

  document.querySelectorAll("[data-apply-all]").forEach((btn) => btn.addEventListener("click", () => {
    let n = 0;
    document.querySelectorAll("[data-bulk-value]").forEach((src) => {
      if (src.value === "") return;
      document.querySelectorAll(`[data-col="${src.dataset.bulkValue}"]`).forEach((x) => (x.value = src.value));
      n++;
    });
    if (n) document.querySelector("[data-apply-all]").dispatchEvent(new Event("input", { bubbles: true }));
    toast(n ? "Đã áp dụng cho tất cả phân loại" : "Nhập ít nhất một giá trị để áp dụng");
  }));

  const dirty = document.querySelector("[data-dirty]");
  if (dirty) {
    const form = dirty.closest("form");
    form.addEventListener("input", () => (dirty.hidden = false));
    form.addEventListener("submit", () => { if (form.checkValidity()) dirty.hidden = true; });
  }

  // Column mapping: status per row, and required fields block the next step.
  const maps = [...document.querySelectorAll("select[data-map]")];
  const syncMaps = () => maps.forEach((s) => {
    const cell = s.closest("tr").querySelector("[data-map-state]");
    const [cls, ic, text] = !s.value ? ["warn", "alert", "Cần chọn"] : s.value === "skip" ? ["", "x", "Bỏ qua"] : ["ok", "check", "Đã ghép"];
    cell.innerHTML = `<span class="badge ${cls}">${icon(ic)}${text}</span>`;
  });
  maps.forEach((s) => s.addEventListener("change", () => { s.removeAttribute("aria-invalid"); syncMaps(); }));
  syncMaps();
  document.querySelector("[data-map-next]")?.addEventListener("click", (e) => {
    const missing = maps.filter((s) => !s.value);
    const err = document.getElementById("map-err");
    err.hidden = !missing.length;
    missing.forEach((s) => s.setAttribute("aria-invalid", "true"));
    if (missing.length) { missing[0].focus(); return; }
    goStep(e.currentTarget.dataset.mapNext.split(":")[1]);
  });

  // Phones hide table headers, so offer sorting as a select.
  document.querySelectorAll("table.cards").forEach((table) => {
    const heads = [...table.querySelectorAll("th[data-sort]")];
    if (!heads.length) return;
    const wrap = document.createElement("label");
    wrap.className = "sort-sm field";
    wrap.innerHTML = `<span>Sắp xếp theo</span><select><option value="">Mặc định</option>${heads.map((h, i) => `<option value="${i}">${h.textContent.trim()}</option>`).join("")}</select>`;
    wrap.querySelector("select").addEventListener("change", (e) => { if (e.target.value !== "") heads[e.target.value].querySelector("button").click(); });
    table.closest(".table-wrap").before(wrap);
  });

  // Smart assistant: answers are computed from the shop data; nothing changes without approval.
  if (page && window.DS) {
    const loss = () => DS.skus.filter((k) => DS.profit(k.s, k.cost, DS.fees.s) < 0);
    const ANSWERS = {
      block: () => `<p>Có 4 lỗi chặn đăng trên 2 sản phẩm. Sửa Serum trước vì lỗi đó chặn cả hai sàn.</p><a class="btn primary" href="product-edit.html#channel">Sửa Serum Vitamin C</a>`,
      loss: () => `<p>SKU đang lỗ trên Shopee:</p>${loss().map((k) => `<div class="kv"><span>${k.id}</span><span>${Math.round(DS.profit(k.s, k.cost, DS.fees.s)).toLocaleString("vi-VN")}₫</span></div><a class="btn primary" href="pricing.html?sku=${k.id}">Xem giá đề xuất</a>`).join("")}`,
      docs: () => `<p>Phiếu công bố Toner hoa cúc còn 12 ngày. Giấy ủy quyền thương hiệu còn 27 ngày.</p><a class="btn primary" href="documents.html">Mở giấy tờ</a>`,
    };
    document.body.insertAdjacentHTML("beforeend", `<dialog id="dlg-assist" aria-labelledby="as-h"><div>
      <h2 id="as-h">Trợ lý DSeller</h2>
      <p class="sub">Chọn câu hỏi. Trợ lý chỉ gợi ý, bạn là người quyết định.</p>
      <div class="chips"><button type="button" class="chip" data-ask="block" aria-pressed="false">Vì sao sản phẩm bị chặn?</button><button type="button" class="chip" data-ask="loss" aria-pressed="false">SKU nào đang lỗ?</button><button type="button" class="chip" data-ask="docs" aria-pressed="false">Giấy tờ nào sắp hết hạn?</button></div>
      <div class="stack" id="as-a" aria-live="polite"></div>
      <footer><button type="button" class="btn" data-close>Đóng</button></footer>
    </div></dialog>`);
    document.getElementById("dlg-assist").addEventListener("click", (e) => {
      const q = e.target.closest("[data-ask]");
      if (!q) return;
      q.parentElement.querySelectorAll("[data-ask]").forEach((c) => c.setAttribute("aria-pressed", c === q));
      document.getElementById("as-a").innerHTML = ANSWERS[q.dataset.ask]();
    });
  }

  window.mock = { toast };
})();
