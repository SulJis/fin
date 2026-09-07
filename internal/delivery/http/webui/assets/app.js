document.addEventListener("htmx:beforeSwap", (event) => {
  if (![409, 422].includes(event.detail.xhr.status)) return;

  event.detail.shouldSwap = true;
  event.detail.isError = false;
});

const syncCurrencyPreset = (select) => {
  const fields = select.closest("form")?.querySelector("[data-custom-currency]");
  if (!fields) return;
  fields.hidden = select.value !== "custom" && select.value !== "";
  fields.querySelectorAll("input").forEach((input) => {
    input.disabled = fields.hidden;
    if (!fields.hidden && ["code", "name"].includes(input.name)) input.required = true;
  });
};

document.addEventListener("change", (event) => {
	if (event.target.matches("[data-investment-type]")) syncInvestmentForm(event.target.closest("form"));
  if (event.target.matches("[data-currency-preset]")) syncCurrencyPreset(event.target);
  if (event.target.matches("[data-transaction-form] [name='type']")) syncTransactionForm(event.target.closest("form"));
  if (event.target.matches("[data-account-select]")) syncAccountCurrency(event.target.closest("form"));
  if (event.target.matches("[data-occurred-input]")) syncTimezone(event.target.closest("form"));
  if (event.target.matches("[data-transfer-form] select, [data-transfer-form] [data-occurred-input]")) {
    const form = event.target.closest("form");
    syncTransferForm(form, event.target.name);
    if (["source_account_id", "destination_account_id", "occurred_at"].includes(event.target.name)) loadRateSuggestion(form);
  }
});

document.addEventListener("input", (event) => {
  if (!event.target.matches("[data-transfer-form] [name='source_amount'], [data-transfer-form] [name='destination_amount'], [data-transfer-form] [name='exchange_rate'], [data-transfer-form] [name='commission_amount']")) return;
  delete event.target.dataset.derived;
  syncTransferForm(event.target.closest("form"), event.target.name);
});

const localDateTimeValue = (date) => {
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60_000);
  return local.toISOString().slice(0, 16);
};

const syncAccountCurrency = (form) => {
  const select = form?.querySelector("[data-account-select]");
  const label = form?.querySelector("[data-account-currency]");
  if (!select || !label) return;
  label.textContent = select.options[select.selectedIndex]?.dataset.currency || "—";
};

const syncTimezone = (form) => {
  const offset = form?.querySelector("[data-timezone-offset]");
  const occurred = form?.querySelector("[data-occurred-input]");
  if (!offset || !occurred?.value) return;
  const localDate = new Date(occurred.value);
  if (!Number.isNaN(localDate.getTime())) offset.value = String(localDate.getTimezoneOffset());
};

const syncTransactionForm = (form) => {
  if (!form) return;
  const type = form.querySelector("[name='type']:checked")?.value;
  const category = form.querySelector("[data-category-select]");
  if (category && type) {
    Array.from(category.options).forEach((option) => {
      const matches = !option.dataset.categoryType || option.dataset.categoryType === type;
      option.hidden = !matches;
      option.disabled = !matches;
    });
    if (category.selectedOptions[0]?.disabled) category.value = "";
  }
  syncAccountCurrency(form);

  const occurred = form.querySelector("[data-occurred-input]");
  if (occurred && !occurred.hasAttribute("data-preserve-local") && occurred.dataset.occurredUtc) {
    occurred.value = localDateTimeValue(new Date(occurred.dataset.occurredUtc));
  }
  syncTimezone(form);
  const zone = form.querySelector("[data-timezone-label]");
  if (zone) zone.textContent = Intl.DateTimeFormat().resolvedOptions().timeZone || "Local time";
};

const selectedCurrency = (form, name) => {
  const select = form?.querySelector(`[name='${name}']`);
  return select?.selectedOptions[0]?.dataset.currency || "";
};

const moneyValue = (form, name) => {
  const value = Number(form?.querySelector(`[name='${name}']`)?.value);
  return Number.isFinite(value) && value > 0 ? value : 0;
};

const derivedTransferValue = (input, value) => {
  const numeric = Number(value);
  if (!input || !Number.isFinite(numeric) || numeric <= 0) return;
  input.value = String(value);
  input.dataset.derived = "true";
};

const decimalRate = (value) => value.toFixed(12).replace(/0+$/, "").replace(/\.$/, "");

const syncInvestmentForm = (form) => {
  const type = form?.querySelector("[data-investment-type]")?.value;
  if (!type) return;
  form.querySelectorAll("[data-investment-fields]").forEach((section) => {
    const active = section.dataset.investmentFields === type;
    section.hidden = !active;
    section.querySelectorAll("input, select").forEach((field) => {
      field.disabled = !active;
    });
  });
};

const syncTransferForm = (form, changedName = "") => {
  if (!form) return;
  const sourceCurrency = selectedCurrency(form, "source_account_id");
  const destinationCurrency = selectedCurrency(form, "destination_account_id");
  const sourceCurrencyLabel = form.querySelector("[data-source-currency]");
  const destinationCurrencyLabel = form.querySelector("[data-destination-currency]");
  if (sourceCurrencyLabel) sourceCurrencyLabel.textContent = sourceCurrency || "—";
  if (destinationCurrencyLabel) destinationCurrencyLabel.textContent = destinationCurrency || "—";

  const rateRegion = form.querySelector("[data-exchange-rate-field]");
  const rateInput = form.querySelector("[name='exchange_rate']");
  const sourceInput = form.querySelector("[name='source_amount']");
  const destinationInput = form.querySelector("[name='destination_amount']");
  const valueHelp = form.querySelector("[data-transfer-value-help]");
  const sameCurrency = Boolean(sourceCurrency && sourceCurrency === destinationCurrency);
  if (rateRegion) rateRegion.hidden = sameCurrency || !sourceCurrency || !destinationCurrency;
  if (rateInput) {
    rateInput.disabled = sameCurrency;
    rateInput.required = false;
    if (sameCurrency) rateInput.value = "";
  }
  if (destinationInput) {
    destinationInput.readOnly = sameCurrency;
    if (sameCurrency && sourceInput?.value) {
      destinationInput.value = sourceInput.value;
      destinationInput.dataset.derived = "true";
    }
  }
  if (sourceInput) sourceInput.required = sameCurrency;
  const direction = form.querySelector("[data-rate-direction]");
  if (direction) direction.textContent = sourceCurrency && destinationCurrency ? `1 ${sourceCurrency} = … ${destinationCurrency}` : "";

  if (!sameCurrency && sourceCurrency && destinationCurrency) {
    const fields = [sourceInput, destinationInput, rateInput];
    const derived = fields.find((field) => field?.dataset.derived === "true");
    if (derived && changedName && derived.name !== changedName) derived.value = "";
    const source = moneyValue(form, "source_amount");
    const destination = moneyValue(form, "destination_amount");
    const rate = moneyValue(form, "exchange_rate");
    const present = [source, destination, rate].filter(Boolean).length;
    if (present === 2) {
      if (!source && destination && rate) derivedTransferValue(sourceInput, (destination / rate).toFixed(2));
      if (!destination && source && rate) derivedTransferValue(destinationInput, (Math.round((source * rate + Number.EPSILON) * 100) / 100).toFixed(2));
      if (!rate && source && destination) derivedTransferValue(rateInput, decimalRate(destination / source));
    }
    const completed = ["source_amount", "destination_amount", "exchange_rate"].filter((name) => moneyValue(form, name)).length;
    sourceInput?.setCustomValidity(completed < 2 ? "Enter any two of amount sent, amount received, and exchange rate." : "");
    if (valueHelp) {
      const calculated = fields.find((field) => field?.dataset.derived === "true" && field.value);
      const labels = { source_amount: "Amount sent", destination_amount: "Amount received", exchange_rate: "Exchange rate" };
      valueHelp.textContent = calculated ? `${labels[calculated.name]} was calculated from the other two values.` : "Enter any two values; Fin calculates the third.";
    }
  } else {
    sourceInput?.setCustomValidity("");
    if (valueHelp) valueHelp.textContent = sameCurrency ? "The received amount matches the sent amount." : "Enter any two values; Fin calculates the third.";
  }

  const sourceAmount = moneyValue(form, "source_amount");
  const feeSide = form.querySelector("[data-commission-side]")?.value || "";
  const feeCurrency = feeSide === "destination" ? destinationCurrency : feeSide === "source" ? sourceCurrency : "";
  const feeCurrencyLabel = form.querySelector("[data-commission-currency]");
  if (feeCurrencyLabel) feeCurrencyLabel.textContent = feeCurrency || "—";
  const feeFields = form.querySelector("[data-commission-fields]");
  if (feeFields) feeFields.hidden = !feeSide;
  for (const field of feeFields?.querySelectorAll("input, select") || []) {
    field.disabled = !feeSide;
    field.required = Boolean(feeSide);
  }
  const fee = moneyValue(form, "commission_amount");
  const summary = form.querySelector("[data-transfer-summary]");
  if (summary && sourceAmount && destinationCurrency) {
    const sourceDebit = sourceAmount + (feeSide === "source" ? fee : 0);
    const destinationNet = moneyValue(form, "destination_amount") - (feeSide === "destination" ? fee : 0);
    summary.textContent = `${sourceCurrency} debit ${sourceDebit.toFixed(2)} · ${destinationCurrency} net credit ${Math.max(destinationNet, 0).toFixed(2)}`;
  }
  syncTimezone(form);
};

const loadRateSuggestion = async (form) => {
  const region = form?.querySelector("[data-rate-suggestion]");
  if (!region || region.closest("[hidden]")) return;
  const source = form.querySelector("[name='source_account_id']")?.value;
  const destination = form.querySelector("[name='destination_account_id']")?.value;
  if (!source || !destination || source === destination) {
    region.replaceChildren();
    return;
  }
  const params = new URLSearchParams({ source_account_id: source, destination_account_id: destination });
  const occurred = form.querySelector("[name='occurred_at']")?.value;
  if (occurred) params.set("occurred_at", occurred);
  const timezoneOffset = form.querySelector("[name='timezone_offset_minutes']")?.value;
  if (timezoneOffset) params.set("timezone_offset_minutes", timezoneOffset);
  const response = await fetch(`/transfers/rate-suggestion?${params}`, { headers: { "HX-Request": "true" } });
  region.innerHTML = response.ok ? await response.text() : "";
};

document.addEventListener("click", (event) => {
  const apply = event.target.closest("[data-rate-apply]");
  if (!apply) return;
  const form = apply.closest("form");
  const rate = form?.querySelector("[name='exchange_rate']");
  if (!rate) return;
  rate.value = apply.dataset.rateApply;
  delete rate.dataset.derived;
  syncTransferForm(form, "exchange_rate");
  rate.focus();
});

const localizeTimes = (root) => {
  root.querySelectorAll?.("[data-local-time]").forEach((element) => {
    const date = new Date(element.dateTime);
    if (Number.isNaN(date.getTime())) return;
    element.textContent = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" }).format(date);
    element.title = `${element.dateTime} (stored UTC)`;
  });
};

const groupTransactionDays = (root) => {
  root.querySelectorAll?.("[data-transaction-ledger]").forEach((table) => {
    const rows = [...table.querySelectorAll("[data-transaction-row]")];
    const groups = [];
    const weekdayFormatter = new Intl.DateTimeFormat(undefined, { weekday: "short" });
    const dayFormatter = new Intl.DateTimeFormat(undefined, { day: "2-digit" });
    const monthFormatter = new Intl.DateTimeFormat(undefined, { month: "short" });
    const yearFormatter = new Intl.DateTimeFormat(undefined, { year: "numeric" });
    let current;

    table.querySelectorAll("[data-transaction-date-cell]").forEach((cell) => cell.remove());

    rows.forEach((row) => {
      const date = new Date(row.dataset.transactionOccurred);
      if (Number.isNaN(date.getTime())) return;
      const key = [date.getFullYear(), date.getMonth() + 1, date.getDate()]
        .map((part) => String(part).padStart(2, "0"))
        .join("-");
      if (!current || current.key !== key) {
        current = { key, date, rows: [] };
        groups.push(current);
      }
      current.rows.push(row);
    });

    const heading = table.tHead;
    if (!heading || groups.length === 0) return;
    table.replaceChildren(heading, ...groups.map((group) => {
      const body = document.createElement("tbody");
      body.dataset.transactionDayGroup = "";
      const cell = document.createElement("th");
      cell.className = "transaction-date-cell";
      cell.scope = "rowgroup";
      cell.rowSpan = group.rows.length;
      cell.dataset.transactionDateCell = "";
      const day = document.createElement("time");
      day.dateTime = group.key;
      day.dataset.transactionDay = "";
      const weekday = document.createElement("span");
      weekday.className = "transaction-date-weekday";
      weekday.textContent = weekdayFormatter.format(group.date);
      const primary = document.createElement("span");
      primary.className = "transaction-date-primary";
      primary.textContent = `${dayFormatter.format(group.date)} ${monthFormatter.format(group.date)}`;
      const year = document.createElement("span");
      year.className = "transaction-date-year";
      year.textContent = yearFormatter.format(group.date);
      day.append(weekday, primary, year);
      cell.append(day);
      group.rows[0].prepend(cell);
      body.append(...group.rows);
      return body;
    }));
  });
};

const initialize = (root) => {
  root.querySelectorAll?.("[data-currency-preset]").forEach(syncCurrencyPreset);
  root.querySelectorAll?.("[data-transaction-form]").forEach(syncTransactionForm);
	root.querySelectorAll?.("[data-transfer-form]").forEach((form) => {
    syncTransferForm(form);
    loadRateSuggestion(form);
	});
	root.querySelectorAll?.("[data-investment-form]").forEach(syncInvestmentForm);
  localizeTimes(root);
  groupTransactionDays(root);
};

const drawer = () => document.querySelector("#form-drawer");

const shortcutDialog = () => document.querySelector("#shortcut-dialog");
let navigationChord = "";
let navigationChordTimer;

const isEditableTarget = (target) => target instanceof Element && Boolean(target.closest("input, select, textarea, [contenteditable='true']"));

document.addEventListener("keydown", (event) => {
  const form = event.target instanceof Element ? event.target.closest("[data-transaction-form], [data-transfer-form]") : null;
  if (form && event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
    event.preventDefault();
    form.requestSubmit();
    return;
  }
  if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey || isEditableTarget(event.target)) return;

  const key = event.key.toLowerCase();
  if (navigationChord === "g") {
    window.clearTimeout(navigationChordTimer);
    navigationChord = "";
    if (key === "a" || key === "t") {
      event.preventDefault();
      window.location.assign(key === "a" ? "/accounts" : "/transactions");
    }
    return;
  }
  if (key === "g") {
    navigationChord = "g";
    navigationChordTimer = window.setTimeout(() => { navigationChord = ""; }, 1200);
    return;
  }
  if (key === "?") {
    event.preventDefault();
    const dialog = shortcutDialog();
    if (dialog && !dialog.open) dialog.showModal();
    return;
  }
  if (key !== "n") return;

  event.preventDefault();
  const trigger = document.querySelector('a[href="/transactions/new"][data-drawer-open]');
  if (trigger) trigger.click();
  else window.location.assign("/transactions/new");
});

document.addEventListener("click", (event) => {
  const trigger = event.target.closest("[data-drawer-open]");
  if (!trigger) return;
  const title = document.querySelector("#form-drawer-title");
  if (title) title.textContent = trigger.dataset.drawerTitle || "Form";
});

document.addEventListener("click", (event) => {
  if (!event.target.closest("[data-drawer-close]")) return;
  const element = drawer();
  if (!element?.open) return;
  event.preventDefault();
  element.close();
});

document.addEventListener("click", (event) => {
  if (event.target === drawer()) drawer().close();
});

document.addEventListener("click", (event) => {
  if (event.target.closest("[data-shortcut-close]")) shortcutDialog()?.close();
  if (event.target === shortcutDialog()) shortcutDialog().close();
});

document.addEventListener("click", (event) => {
  if (!(event.target instanceof Element) || event.button !== 0) return;
  const row = event.target.closest("[data-row-link]");
  if (!row || event.target.closest("a, button, input, select, textarea, label, [data-transaction-date-cell]")) return;
  row.querySelector(".row-link")?.click();
});

document.addEventListener("click", (event) => {
  const trigger = event.target.closest("[data-overview-dialog-open]");
  if (trigger) {
    const dialog = document.getElementById(trigger.dataset.overviewDialogOpen);
    if (!dialog) return;
    dialog.showModal();
    const focusTarget = trigger.dataset.overviewDialogFocus;
    if (focusTarget) requestAnimationFrame(() => dialog.querySelector(focusTarget)?.focus());
    return;
  }

  const close = event.target.closest("[data-overview-dialog-close]");
  if (close) close.closest("dialog")?.close();
});

document.addEventListener("click", (event) => {
  if (event.target.matches("dialog.overview-dialog")) event.target.close();
});

document.addEventListener("htmx:afterSwap", (event) => {
  initialize(event.detail.target);
  if (event.detail.target?.id !== "form-drawer-content") return;
  const element = drawer();
  if (element && !element.open) element.showModal();
});

document.addEventListener("transactionChanged", () => {
  const currentPath = window.location.pathname;
  const standaloneForm = /^\/(?:transactions|transfers)\/(?:new|[^/]+\/edit)$/.test(currentPath);
  const destination = standaloneForm ? "/transactions" : `${currentPath}${window.location.search}`;
  const element = drawer();
  if (element?.open) element.close();

  htmx.ajax("GET", destination, {
    target: ".app-content",
    select: ".app-content",
    swap: "outerHTML",
    headers: { "HX-Request": "false" },
    push: standaloneForm ? destination : false,
  });
});

document.addEventListener("DOMContentLoaded", () => initialize(document));

document.addEventListener("submit", (event) => {
  if (event.target.matches("[data-transaction-form], [data-transfer-form]")) syncTimezone(event.target);
});
