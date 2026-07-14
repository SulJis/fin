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

const initialize = (root) => {
  root.querySelectorAll?.("[data-currency-preset]").forEach(syncCurrencyPreset);
  root.querySelectorAll?.("[data-transaction-form]").forEach(syncTransactionForm);
  localizeTimes(root);
};

const drawer = () => document.querySelector("#form-drawer");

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

document.addEventListener("htmx:afterSwap", (event) => {
  initialize(event.detail.target);
  if (event.detail.target?.id !== "form-drawer-content") return;
  const element = drawer();
  if (element && !element.open) element.showModal();
});

document.addEventListener("DOMContentLoaded", () => initialize(document));

document.addEventListener("submit", (event) => {
  if (event.target.matches("[data-transaction-form]")) syncTimezone(event.target);
});
