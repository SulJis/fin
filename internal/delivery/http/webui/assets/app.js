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
  if (event.target.matches("[data-currency-preset]")) syncCurrencyPreset(event.target);
  if (event.target.matches("[data-transaction-form] [name='type']")) syncTransactionForm(event.target.closest("form"));
  if (event.target.matches("[data-account-select]")) syncAccountCurrency(event.target.closest("form"));
  if (event.target.matches("[data-occurred-input]")) syncTimezone(event.target.closest("form"));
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

const overviewPagers = new WeakSet();

const initializeOverviewPagers = (root) => {
  root.querySelectorAll?.("[data-overview-pager]").forEach((pager) => {
    if (overviewPagers.has(pager)) return;

    const name = pager.dataset.overviewPager;
    const list = document.querySelector(`[data-overview-pager-list="${name}"]`);
    const range = pager.querySelector("[data-overview-pager-range]");
    const buttons = [...pager.querySelectorAll("[data-overview-pager-direction]")];
    if (!list || !range || buttons.length === 0) return;

    let page = 1;
    const render = () => {
      list.querySelectorAll("[data-overview-page]").forEach((item) => {
        item.hidden = Number(item.dataset.overviewPage) !== page;
      });
      range.textContent = page === 1 ? pager.dataset.overviewPageOne : pager.dataset.overviewPageTwo;
      buttons.forEach((button) => {
        button.disabled = button.dataset.overviewPagerDirection === "prev" ? page === 1 : page === 2;
      });
    };

    buttons.forEach((button) => button.addEventListener("click", () => {
      page = button.dataset.overviewPagerDirection === "next" ? 2 : 1;
      render();
    }));
    overviewPagers.add(pager);
  });
};

const initialize = (root) => {
  root.querySelectorAll?.("[data-currency-preset]").forEach(syncCurrencyPreset);
  root.querySelectorAll?.("[data-transaction-form]").forEach(syncTransactionForm);
  localizeTimes(root);
  groupTransactionDays(root);
  initializeOverviewPagers(root);
};

const drawer = () => document.querySelector("#form-drawer");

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
  if (!(event.target instanceof Element) || event.button !== 0) return;
  const row = event.target.closest("[data-row-link]");
  if (!row || event.target.closest("a, button, input, select, textarea, label")) return;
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
  const standaloneForm = /^\/transactions\/(?:new|[^/]+\/edit)$/.test(currentPath);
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
  if (event.target.matches("[data-transaction-form]")) syncTimezone(event.target);
  if (event.target.matches("[data-overview-demo-form]")) {
    event.preventDefault();
    event.target.closest("dialog")?.close();
  }
});
