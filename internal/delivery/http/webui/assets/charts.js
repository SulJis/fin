(() => {
  const instances = new WeakMap();
  const euro = new Intl.NumberFormat("en", {
    style: "currency",
    currency: "EUR",
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
  const euroAxis = new Intl.NumberFormat("en", {
    style: "currency",
    currency: "EUR",
    maximumFractionDigits: 0,
  });
  const date = new Intl.DateTimeFormat("en", {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  });

  const initializePositionChart = (root) => {
    if (instances.has(root) || typeof window.d3 === "undefined") return;

    const dataElement = document.getElementById(root.dataset.chartData);
    if (!dataElement) return;

    const periods = JSON.parse(dataElement.textContent);
    const svg = d3.select(root).select("svg");
    const tooltip = root.querySelector("[data-chart-tooltip]");
    const live = root.querySelector("[data-chart-live]");
    const title = svg.select("title");
    const description = svg.select("desc");
    const panel = root.closest(".chart-panel");
    const buttons = [...panel.querySelectorAll("[data-chart-period]")];
    const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
    const bisect = d3.bisector((point) => point.date).center;
    const margins = { top: 18, right: 18, bottom: 34, left: 56 };
    let activePeriod = buttons.find((button) => button.getAttribute("aria-pressed") === "true")?.dataset.chartPeriod || "1m";
    let points = [];
    let x;
    let y;
    let selectedIndex = -1;
    let inspectionVisible = false;

    const groups = {
      grid: svg.append("g").attr("class", "chart-grid"),
      xAxis: svg.append("g").attr("class", "chart-axis chart-axis--x"),
      yAxis: svg.append("g").attr("class", "chart-axis chart-axis--y"),
      plot: svg.append("g").attr("class", "chart-plot"),
      inspection: svg.append("g").attr("class", "chart-inspection").attr("hidden", true),
    };
    const areaPath = groups.plot.append("path").attr("class", "chart-area");
    const linePath = groups.plot.append("path").attr("class", "chart-line");
    const milestoneGroup = groups.plot.append("g").attr("class", "chart-milestones");
    const crosshair = groups.inspection.append("line").attr("class", "chart-crosshair");
    const focusPoint = groups.inspection.append("circle").attr("class", "chart-focus-point").attr("r", 5);
    const overlay = svg.append("rect").attr("class", "chart-overlay").attr("fill", "transparent");

    const readPoints = () => periods[activePeriod].points.map((point) => ({
      ...point,
      date: new Date(point.date),
    }));

    const hideInspection = () => {
      inspectionVisible = false;
      selectedIndex = -1;
      groups.inspection.attr("hidden", true);
      tooltip.hidden = true;
    };

    const showInspection = (index) => {
      if (!points.length) return;
      selectedIndex = Math.max(0, Math.min(points.length - 1, index));
      inspectionVisible = true;
      const point = points[selectedIndex];
      const px = x(point.date);
      const py = y(point.value);
      const width = x.range()[1] + margins.right;
      const tooltipWidth = 154;
      const left = Math.max(4, Math.min(width - tooltipWidth - 4, px - tooltipWidth / 2));
      const top = Math.max(4, py - 58);

      crosshair.attr("x1", px).attr("x2", px);
      focusPoint.attr("cx", px).attr("cy", py);
      groups.inspection.attr("hidden", null);
      tooltip.innerHTML = `<strong>${euro.format(point.value / 100)}</strong><span>${date.format(point.date)}</span>`;
      tooltip.style.left = `${left}px`;
      tooltip.style.top = `${top}px`;
      tooltip.hidden = false;
      live.textContent = `${date.format(point.date)}, ${euro.format(point.value / 100)}`;
    };

    const render = (animate = false) => {
      const width = Math.max(root.clientWidth, 620);
      const height = Math.max(root.clientHeight, 304);
      const innerWidth = width - margins.left - margins.right;
      const innerHeight = height - margins.top - margins.bottom;
      points = readPoints();

      x = d3.scaleUtc()
        .domain(d3.extent(points, (point) => point.date))
        .range([margins.left, margins.left + innerWidth]);

      const [minimum, maximum] = d3.extent(points, (point) => point.value);
      const padding = Math.max((maximum - minimum) * 0.08, 25_000);
      y = d3.scaleLinear()
        .domain([minimum - padding, maximum + padding])
        .nice(4)
        .range([margins.top + innerHeight, margins.top]);

      const xAxis = d3.axisBottom(x)
        .ticks(width < 760 ? 4 : 5)
        .tickFormat(d3.utcFormat("%-d %b"))
        .tickSizeOuter(0);
      const yAxis = d3.axisLeft(y)
        .ticks(5)
        .tickFormat((value) => euroAxis.format(value / 100))
        .tickSizeOuter(0);
      const grid = d3.axisLeft(y).ticks(5).tickSize(-innerWidth).tickFormat("").tickSizeOuter(0);

      svg.attr("viewBox", `0 0 ${width} ${height}`);
      groups.xAxis.attr("transform", `translate(0,${margins.top + innerHeight})`).call(xAxis);
      groups.yAxis.attr("transform", `translate(${margins.left},0)`).call(yAxis);
      groups.grid.attr("transform", `translate(${margins.left},0)`).call(grid);

      const area = d3.area()
        .x((point) => x(point.date))
        .y0(margins.top + innerHeight)
        .y1((point) => y(point.value))
        .curve(d3.curveLinear);
      const line = d3.line()
        .x((point) => x(point.date))
        .y((point) => y(point.value))
        .curve(d3.curveLinear);
      const duration = animate && !reducedMotion.matches ? 180 : 0;

      areaPath.interrupt();
      linePath.interrupt();
      if (duration > 0) {
        areaPath.datum(points).transition().duration(duration).attr("d", area);
        linePath.datum(points).transition().duration(duration).attr("d", line);
      } else {
        areaPath.datum(points).attr("d", area);
        linePath.datum(points).attr("d", line);
      }
      milestoneGroup.selectAll("circle")
        .data(points.filter((point) => point.milestone), (point) => point.date.toISOString())
        .join("circle")
        .attr("class", (point) => `chart-point${point.direction === "negative" ? " chart-point--negative" : ""}`)
        .attr("r", 4)
        .attr("cx", (point) => x(point.date))
        .attr("cy", (point) => y(point.value));

      crosshair.attr("y1", margins.top).attr("y2", margins.top + innerHeight);
      overlay
        .attr("x", margins.left)
        .attr("y", margins.top)
        .attr("width", innerWidth)
        .attr("height", innerHeight);

      title.text(periods[activePeriod].title);
      description.text(periods[activePeriod].description);
      if (inspectionVisible && selectedIndex >= 0) showInspection(selectedIndex);
    };

    const setPeriod = (period) => {
      if (!periods[period]) return;
      activePeriod = period;
      buttons.forEach((button) => button.setAttribute("aria-pressed", String(button.dataset.chartPeriod === period)));
      inspectionVisible = selectedIndex >= 0;
      render(true);
      if (inspectionVisible) showInspection(points.length - 1);
    };

    const onPointerMove = (event) => {
      const [pointerX] = d3.pointer(event, svg.node());
      showInspection(bisect(points, x.invert(pointerX)));
    };
    const onKeyDown = (event) => {
      if (!["ArrowLeft", "ArrowRight", "Home", "End", "Escape"].includes(event.key)) return;
      event.preventDefault();
      if (event.key === "Escape") return hideInspection();
      if (event.key === "Home") return showInspection(0);
      if (event.key === "End") return showInspection(points.length - 1);
      const start = selectedIndex < 0 ? points.length - 1 : selectedIndex;
      showInspection(start + (event.key === "ArrowLeft" ? -1 : 1));
    };
    const onFocus = () => {
      if (selectedIndex < 0) showInspection(points.length - 1);
    };
    const onBlur = () => hideInspection();

    overlay.on("pointermove", onPointerMove).on("pointerleave", hideInspection);
    svg.on("focus", onFocus).on("blur", onBlur).on("keydown", onKeyDown);
    const buttonHandlers = new Map();
    buttons.forEach((button) => {
      const handler = () => setPeriod(button.dataset.chartPeriod);
      buttonHandlers.set(button, handler);
      button.addEventListener("click", handler);
    });

    const observer = new ResizeObserver(() => render(false));
    observer.observe(root);
    render(false);

    instances.set(root, {
      dispose() {
        observer.disconnect();
        buttonHandlers.forEach((handler, button) => button.removeEventListener("click", handler));
        svg.on("focus", null).on("blur", null).on("keydown", null);
        overlay.on("pointermove", null).on("pointerleave", null);
      },
    });
  };

  const chartsWithin = (root) => [
    ...(root.matches?.("[data-fin-position-chart]") ? [root] : []),
    ...(root.querySelectorAll?.("[data-fin-position-chart]") || []),
  ];

  const initialize = (root = document) => {
    chartsWithin(root).forEach(initializePositionChart);
  };

  const dispose = (root = document) => {
    chartsWithin(root).forEach((chart) => {
      instances.get(chart)?.dispose();
      instances.delete(chart);
    });
  };

  window.FinCharts = { initialize, dispose };
  document.addEventListener("DOMContentLoaded", () => initialize(document));
  document.addEventListener("htmx:beforeCleanupElement", (event) => dispose(event.target));
  document.addEventListener("htmx:afterSwap", (event) => initialize(event.detail.target));
})();
