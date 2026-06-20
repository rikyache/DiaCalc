const state = {
  products: [],
  dishes: [],
  settings: null,
  mealItems: [],
  lastMeal: null,
  importProducts: [],
};

const fmt = (value, digits = 1) => value == null ? "-" : Number(value).toFixed(digits);
const fmtDateTime = value => new Date(value).toLocaleString("ru-RU", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

async function api(path, options = {}) {
  const res = await fetch(path, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Ошибка запроса");
  return data;
}

function formData(form) {
  const raw = Object.fromEntries(new FormData(form).entries());
  for (const key of ["carbsPer100g", "proteinPer100g", "fatPer100g", "kcalPer100g", "totalWeightG", "carbRatioGPerUnit", "insulinSensitivityMmolPerUnit", "targetGlucoseMmolL", "doseRoundingStep", "carbsPerBreadUnit", "proteinFatUnitsPerInsulinUnit"]) {
    if (key in raw) raw[key] = raw[key] === "" ? null : Number(raw[key]);
  }
  for (const key of ["proteinPer100g", "fatPer100g"]) {
    if (key in raw && raw[key] === null) raw[key] = 0;
  }
  if ("enableBreadUnits" in form.elements) raw.enableBreadUnits = form.elements.enableBreadUnits.checked;
  if ("enableProteinFatUnits" in form.elements) raw.enableProteinFatUnits = form.elements.enableProteinFatUnits.checked;
  if ("subtractNegativeCorrectionAuto" in form.elements) raw.subtractNegativeCorrectionAuto = form.elements.subtractNegativeCorrectionAuto.checked;
  if (raw.kcalPer100g === null) raw.kcalPer100g = null;
  return raw;
}

function setTab(id) {
  document.querySelectorAll(".tab").forEach(x => x.classList.toggle("active", x.id === id));
  document.querySelectorAll(".nav").forEach(x => x.classList.toggle("active", x.dataset.tab === id));
}

async function loadAll() {
  state.products = await api("/api/products");
  state.dishes = await api("/api/dishes");
  state.settings = await api("/api/settings");
  renderProducts();
  renderDishes();
  renderSources();
  renderSettings();
  renderMeal();
  await renderHistory();
}

function renderSources() {
  const select = document.getElementById("sourceSelect");
  const options = [
    ...state.products.map(p => ({ type: "product", value: p.id, label: `Продукт: ${p.name}${p.brand ? " / " + p.brand : ""}`, item: p })),
    ...state.dishes.map(d => ({ type: "dish", value: d.id, label: `Блюдо: ${d.name}`, item: d })),
  ];
  select.innerHTML = options.map(o => `<option value="${o.type}:${o.value}">${o.label}</option>`).join("");
}

function renderProducts() {
  const tbody = document.getElementById("productsTable");
  tbody.innerHTML = state.products.map(p => `
    <tr>
      <td><strong>${escapeHtml(p.name)}</strong><br><small>${escapeHtml(p.brand || "")}</small></td>
      <td>${escapeHtml(p.category || "")}</td>
      <td>${fmt(p.carbsPer100g)}</td>
      <td>${fmt(p.proteinPer100g)}</td>
      <td>${fmt(p.fatPer100g)}</td>
      <td class="actions">
        <button class="secondary" onclick="editProduct('${p.id}')">Правка</button>
        <button class="danger" onclick="deleteProduct('${p.id}')">Удалить</button>
      </td>
    </tr>`).join("");
}

function normalizeImportedProduct(raw) {
  const numberValue = (...keys) => {
    for (const key of keys) {
      if (raw[key] !== undefined && raw[key] !== null && raw[key] !== "") return Number(raw[key]);
    }
    return null;
  };
  const kcal = numberValue("kcalPer100g", "kcal_per_100g", "kcal");
  return {
    name: String(raw.name ?? raw.title ?? "").trim(),
    brand: String(raw.brand ?? raw.manufacturer ?? "").trim(),
    category: String(raw.category ?? "").trim(),
    carbsPer100g: numberValue("carbsPer100g", "carbs_per_100g", "carbs") ?? -1,
    proteinPer100g: numberValue("proteinPer100g", "protein_per_100g", "protein") ?? 0,
    fatPer100g: numberValue("fatPer100g", "fat_per_100g", "fat") ?? 0,
    kcalPer100g: kcal,
    notes: String(raw.notes ?? "").trim(),
  };
}

function productKey(product) {
  return `${String(product.name || "").trim().toLowerCase()}|${String(product.brand || "").trim().toLowerCase()}`;
}

function renderImportPreview(products) {
  const preview = document.getElementById("importPreview");
  const existing = new Set(state.products.map(productKey));
  let valid = 0;
  let duplicates = 0;
  let invalid = 0;
  for (const product of products) {
    if (!product.name || product.carbsPer100g < 0 || product.proteinPer100g < 0 || product.fatPer100g < 0 || Number.isNaN(product.carbsPer100g)) {
      invalid++;
      continue;
    }
    valid++;
    if (existing.has(productKey(product))) duplicates++;
  }
  preview.textContent = `Найдено: ${products.length}. Валидных: ${valid}. Дублей: ${duplicates}. Ошибок: ${invalid}.`;
}

function renderDishes() {
  const tbody = document.getElementById("dishesTable");
  tbody.innerHTML = state.dishes.map(d => `
    <tr>
      <td><strong>${escapeHtml(d.name)}</strong></td>
      <td>${escapeHtml(d.category || "")}</td>
      <td>${fmt(d.carbsPer100g)}</td>
      <td>${fmt(d.proteinPer100g)}</td>
      <td>${fmt(d.fatPer100g)}</td>
      <td class="actions">
        <button class="secondary" onclick="editDish('${d.id}')">Правка</button>
        <button class="danger" onclick="deleteDish('${d.id}')">Удалить</button>
      </td>
    </tr>`).join("");
}

function renderSettings() {
  const form = document.getElementById("settingsForm");
  for (const [key, value] of Object.entries(state.settings)) {
    if (!form.elements[key]) continue;
    if (form.elements[key].type === "checkbox") form.elements[key].checked = Boolean(value);
    else form.elements[key].value = value;
  }
}

function renderMeal() {
  const tbody = document.getElementById("mealItems");
  tbody.innerHTML = state.mealItems.map((item, index) => `
    <tr>
      <td>${escapeHtml(item.nameSnapshot)}</td>
      <td><input type="number" min="1" step="1" value="${item.weightG}" onchange="updateMealWeight(${index}, this.value)"></td>
      <td>${fmt(item.carbsPer100gSnapshot * item.weightG / 100)}</td>
      <td>${fmt(item.proteinPer100gSnapshot * item.weightG / 100)}</td>
      <td>${fmt(item.fatPer100gSnapshot * item.weightG / 100)}</td>
      <td class="actions"><button class="danger" onclick="removeMealItem(${index})">Удалить</button></td>
    </tr>`).join("");
  renderTotals(state.lastMeal);
}

function renderTotals(meal) {
  const box = document.getElementById("totals");
  if (!meal) {
    box.innerHTML = `<div class="metric"><span>Нет расчета</span><strong>0</strong></div>`;
    return;
  }
  box.innerHTML = `
    <div class="metric"><span>Углеводы</span><strong>${fmt(meal.totalCarbsG)} г</strong></div>
    <div class="metric"><span>Белки / жиры</span><strong>${fmt(meal.totalProteinG)} / ${fmt(meal.totalFatG)} г</strong></div>
    <div class="metric"><span>Хлебные единицы</span><strong>${fmt(meal.breadUnits)}</strong></div>
    <div class="metric"><span>Белково-жировые единицы</span><strong>${fmt(meal.proteinFatUnits)}</strong></div>
    <div class="metric"><span>Инсулин на еду</span><strong>${fmt(meal.insulinFoodUnits, 2)} ед.</strong></div>
    <div class="metric"><span>Инсулин на БЖЕ</span><strong>${fmt(meal.insulinProteinFatUnits, 2)} ед.</strong></div>
    <div class="metric"><span>Коррекция</span><strong>${fmt(meal.insulinCorrectionUnits, 2)} ед.</strong></div>
    <div class="metric"><span>Итого</span><strong>${fmt(meal.insulinTotalUnits, 2)} ед.</strong></div>`;
}

async function renderHistory() {
  const meals = await api("/api/meals?limit=50");
  const list = document.getElementById("historyList");
  list.innerHTML = meals.map(m => `
    <article class="history-card">
      <h3>${fmtDateTime(m.eatenAt)}</h3>
      <p>У: ${fmt(m.totalCarbsG)} г, Б: ${fmt(m.totalProteinG)} г, Ж: ${fmt(m.totalFatG)} г, БЖЕ: ${fmt(m.proteinFatUnits)}, инсулин: ${fmt(m.insulinTotalUnits, 2)} ед.</p>
      <ul>${m.items.map(i => `<li>${escapeHtml(i.nameSnapshot)} - ${fmt(i.weightG, 0)} г</li>`).join("")}</ul>
      <div class="row">
        <button class="secondary" onclick="repeatMeal('${m.id}')">Повторить</button>
        <button class="danger" onclick="deleteMeal('${m.id}')">Удалить</button>
      </div>
    </article>`).join("");
  window._historyMeals = meals;
}

function selectedSource() {
  const value = document.getElementById("sourceSelect").value;
  const [type, id] = value.split(":");
  const item = type === "product" ? state.products.find(p => p.id === id) : state.dishes.find(d => d.id === id);
  return { type, item };
}

async function recalculate() {
  const glucoseRaw = document.getElementById("glucose").value;
  const req = {
    items: state.mealItems,
    glucoseBeforeMmolL: glucoseRaw === "" ? null : Number(glucoseRaw),
    notes: document.getElementById("mealNotes").value,
  };
  state.lastMeal = await api("/api/calculate", { method: "POST", body: JSON.stringify(req) });
  renderMeal();
}

async function saveCurrentMeal() {
  await recalculate();
  const req = {
    items: state.mealItems,
    glucoseBeforeMmolL: document.getElementById("glucose").value === "" ? null : Number(document.getElementById("glucose").value),
    notes: document.getElementById("mealNotes").value,
  };
  await api("/api/meals", { method: "POST", body: JSON.stringify(req) });
  state.mealItems = [];
  state.lastMeal = null;
  renderMeal();
  await renderHistory();
  showMessage("Прием сохранен");
}

function addSelectedItem() {
  const { type, item } = selectedSource();
  if (!item) return;
  const weight = Number(document.getElementById("itemWeight").value || 100);
  const existing = state.mealItems.find(x => x.sourceType === type && x.sourceId === item.id);
  if (existing) {
    existing.weightG += weight;
    state.lastMeal = null;
    renderMeal();
    return;
  }
  state.mealItems.push({
    sourceType: type,
    sourceId: item.id,
    nameSnapshot: item.name,
    weightG: weight,
    carbsPer100gSnapshot: item.carbsPer100g,
    proteinPer100gSnapshot: item.proteinPer100g,
    fatPer100gSnapshot: item.fatPer100g,
    kcalPer100gSnapshot: item.kcalPer100g,
  });
  state.lastMeal = null;
  renderMeal();
}

window.updateMealWeight = (index, value) => {
  state.mealItems[index].weightG = Number(value);
  state.lastMeal = null;
  renderMeal();
};
window.removeMealItem = index => {
  state.mealItems.splice(index, 1);
  state.lastMeal = null;
  renderMeal();
};
window.editProduct = id => fillForm("productForm", state.products.find(p => p.id === id));
window.editDish = id => fillForm("dishForm", state.dishes.find(d => d.id === id));
window.deleteProduct = async id => { await api(`/api/products?id=${encodeURIComponent(id)}`, { method: "DELETE" }); await loadAll(); };
window.deleteDish = async id => { await api(`/api/dishes?id=${encodeURIComponent(id)}`, { method: "DELETE" }); await loadAll(); };
window.deleteMeal = async id => {
  if (!confirm("Удалить прием из истории?")) return;
  await api(`/api/meals?id=${encodeURIComponent(id)}`, { method: "DELETE" });
  await renderHistory();
};
window.repeatMeal = id => {
  const meal = window._historyMeals.find(x => x.id === id);
  state.mealItems = meal.items.map(i => ({ ...i, id: "", mealId: "" }));
  state.lastMeal = null;
  setTab("calculator");
  renderMeal();
};

function fillForm(formId, data) {
  const form = document.getElementById(formId);
  for (const [key, value] of Object.entries(data)) {
    if (form.elements[key]) form.elements[key].value = value ?? "";
  }
}

function showMessage(text, error = false) {
  const message = document.getElementById("calcMessage");
  message.textContent = text;
  message.classList.toggle("error", error);
}

function escapeHtml(value) {
  return String(value ?? "").replace(/[&<>"']/g, ch => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;" }[ch]));
}

document.querySelectorAll(".nav").forEach(btn => btn.addEventListener("click", () => setTab(btn.dataset.tab)));
document.getElementById("addItem").addEventListener("click", addSelectedItem);
document.getElementById("calculateMeal").addEventListener("click", () => recalculate().catch(e => showMessage(e.message, true)));
document.getElementById("saveMeal").addEventListener("click", () => saveCurrentMeal().catch(e => showMessage(e.message, true)));
document.getElementById("reloadProducts").addEventListener("click", async () => {
  state.products = await api(`/api/products?q=${encodeURIComponent(document.getElementById("productSearch").value)}`);
  renderProducts();
});
document.getElementById("productSearch").addEventListener("input", async e => {
  state.products = await api(`/api/products?q=${encodeURIComponent(e.target.value)}`);
  renderProducts();
});
document.getElementById("productForm").addEventListener("submit", async e => {
  e.preventDefault();
  await api("/api/products", { method: "POST", body: JSON.stringify(formData(e.target)) });
  e.target.reset();
  await loadAll();
});
document.getElementById("productImportFile").addEventListener("change", async e => {
  const file = e.target.files[0];
  if (!file) return;
  let raw;
  try {
    raw = JSON.parse(await file.text());
  } catch {
    document.getElementById("importPreview").textContent = "Не удалось прочитать JSON-файл.";
    state.importProducts = [];
    return;
  }
  const rows = Array.isArray(raw) ? raw : Array.isArray(raw.products) ? raw.products : [];
  if (rows.length === 0) {
    document.getElementById("importPreview").textContent = "В файле не найден массив продуктов.";
    state.importProducts = [];
    return;
  }
  state.importProducts = rows.map(normalizeImportedProduct);
  renderImportPreview(state.importProducts);
});
document.getElementById("importProducts").addEventListener("click", async () => {
  if (state.importProducts.length === 0) {
    document.getElementById("importPreview").textContent = "Сначала выберите JSON-файл с продуктами.";
    return;
  }
  const result = await api("/api/import/products", {
    method: "POST",
    body: JSON.stringify({
      products: state.importProducts,
      duplicateMode: document.getElementById("productImportMode").value,
    }),
  });
  document.getElementById("importPreview").textContent = `Импорт завершен. Добавлено/обновлено: ${result.imported}. Пропущено: ${result.skipped}. Ошибок: ${result.invalid}.`;
  state.importProducts = [];
  document.getElementById("productImportFile").value = "";
  await loadAll();
});
document.getElementById("dishForm").addEventListener("submit", async e => {
  e.preventDefault();
  await api("/api/dishes", { method: "POST", body: JSON.stringify({ ...formData(e.target), mode: "manual" }) });
  e.target.reset();
  await loadAll();
});
document.getElementById("settingsForm").addEventListener("submit", async e => {
  e.preventDefault();
  state.settings = await api("/api/settings", { method: "POST", body: JSON.stringify(formData(e.target)) });
  renderSettings();
});

loadAll().catch(e => showMessage(e.message, true));
