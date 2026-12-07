(() => {
  const doc = document.documentElement;
  const body = document.body;
  const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  document.querySelectorAll("[data-nav] a").forEach((link) => {
    const href = new URL(link.href, window.location.href).pathname;
    const path = window.location.pathname;
    if (href === "/" ? path === "/" : path === href || path.startsWith(href)) {
      link.setAttribute("aria-current", "page");
    }
  });

  const header = document.querySelector("[data-header]");
  const setHeader = () => {
    if (!header) return;
    header.classList.toggle("is-scrolled", window.scrollY > 18);
  };
  setHeader();
  window.addEventListener("scroll", setHeader, { passive: true });

  document.querySelectorAll("[data-year]").forEach((el) => {
    el.textContent = String(new Date().getFullYear());
  });

  const menu = document.querySelector("[data-menu]");
  const menuToggle = document.querySelector("[data-menu-toggle]");
  const main = document.querySelector("main");
  const footer = document.querySelector("footer");
  let menuOpen = false;

  const menuFocusables = () =>
    menu
      ? [...menu.querySelectorAll('a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])')]
      : [];

  const setMenu = (open, restoreFocus = true) => {
    if (!menu || !menuToggle) return;
    menuOpen = open;
    menuToggle.setAttribute("aria-expanded", String(open));
    menuToggle.setAttribute("aria-label", open ? "Close menu" : "Open menu");
    menu.setAttribute("aria-hidden", String(!open));
    menu.classList.toggle("is-open", open);
    body.classList.toggle("menu-open", open);
    if (open) {
      menu.removeAttribute("inert");
      main?.setAttribute("inert", "");
      footer?.setAttribute("inert", "");
      requestAnimationFrame(() => menuFocusables()[0]?.focus());
    } else {
      menu.setAttribute("inert", "");
      main?.removeAttribute("inert");
      footer?.removeAttribute("inert");
      if (restoreFocus) menuToggle.focus();
    }
  };

  if (menu && menuToggle) {
    menu.setAttribute("inert", "");
    menuToggle.addEventListener("click", () => setMenu(!menuOpen));
    menu.addEventListener("click", (event) => {
      if (event.target.closest("a")) setMenu(false, false);
    });
    document.addEventListener("keydown", (event) => {
      if (!menuOpen) return;
      if (event.key === "Escape") {
        event.preventDefault();
        setMenu(false);
        return;
      }
      if (event.key !== "Tab") return;
      const focusables = menuFocusables();
      if (!focusables.length) return;
      const first = focusables[0];
      const last = focusables[focusables.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    });
    window.addEventListener("resize", () => {
      if (menuOpen && window.innerWidth > 1000) setMenu(false, false);
    });
  }

  const reveals = [...document.querySelectorAll(".reveal")];
  if (reveals.length && "IntersectionObserver" in window && !reduceMotion) {
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (!entry.isIntersecting) return;
          entry.target.classList.add("is-visible");
          observer.unobserve(entry.target);
        });
      },
      { rootMargin: "0px 0px -8% 0px", threshold: 0.08 }
    );
    reveals.forEach((el) => observer.observe(el));
  } else {
    reveals.forEach((el) => el.classList.add("is-visible"));
  }

  document.querySelectorAll("[data-tabs]").forEach((group, groupIndex) => {
    const tabs = [...group.querySelectorAll('[role="tab"]')];
    const panels = [...group.querySelectorAll("[data-tab-panel]")];
    if (!tabs.length || !panels.length) return;

    const activate = (tab, focus = false) => {
      const value = tab.dataset.tab;
      tabs.forEach((item) => {
        const active = item === tab;
        item.setAttribute("aria-selected", String(active));
        item.tabIndex = active ? 0 : -1;
      });
      panels.forEach((panel) => {
        panel.hidden = panel.dataset.tabPanel !== value;
      });
      if (focus) tab.focus();
    };

    tabs.forEach((tab, tabIndex) => {
      const value = tab.dataset.tab;
      const panel = panels.find((item) => item.dataset.tabPanel === value) || panels[tabIndex];
      if (!panel) return;
      const id = `tabs-${groupIndex}-tab-${tabIndex}`;
      const panelId = `tabs-${groupIndex}-panel-${tabIndex}`;
      tab.id = id;
      tab.setAttribute("aria-controls", panelId);
      tab.type = "button";
      panel.id = panelId;
      panel.setAttribute("role", "tabpanel");
      panel.setAttribute("aria-labelledby", id);
      tab.addEventListener("click", () => activate(tab));
      tab.addEventListener("keydown", (event) => {
        const index = tabs.indexOf(tab);
        let next = null;
        if (event.key === "ArrowRight") next = tabs[(index + 1) % tabs.length];
        if (event.key === "ArrowLeft") next = tabs[(index - 1 + tabs.length) % tabs.length];
        if (event.key === "Home") next = tabs[0];
        if (event.key === "End") next = tabs[tabs.length - 1];
        if (!next) return;
        event.preventDefault();
        activate(next, true);
      });
    });

    const initial = tabs.find((tab) => tab.getAttribute("aria-selected") === "true") || tabs[0];
    activate(initial);
  });

  document.querySelectorAll("[data-copy]").forEach((button) => {
    const label = button.textContent;
    button.addEventListener("click", async () => {
      const scope = button.closest(".code-card, .terminal, .policy-card");
      const target = scope ? scope.querySelector("pre, code") : null;
      if (!target) return;
      const text = target.textContent;
      try {
        await navigator.clipboard.writeText(text);
      } catch {
        const area = document.createElement("textarea");
        area.value = text;
        area.setAttribute("readonly", "");
        area.style.position = "fixed";
        area.style.opacity = "0";
        document.body.append(area);
        area.select();
        document.execCommand("copy");
        area.remove();
      }
      button.textContent = "Copied";
      window.setTimeout(() => {
        button.textContent = label;
      }, 1500);
    });
  });

  const heroDemo = document.querySelector("[data-hero-demo]");
  if (heroDemo) {
    const viewTabs = [...heroDemo.querySelectorAll("[data-demo-view]")];
    const panels = [...heroDemo.querySelectorAll("[data-demo-panel]")];
    const policy = heroDemo.querySelector("[data-demo-policy]");
    const activateView = (view) => {
      viewTabs.forEach((tab) => {
        const active = tab.dataset.demoView === view;
        tab.setAttribute("aria-selected", String(active));
        tab.tabIndex = active ? 0 : -1;
      });
      panels.forEach((panel) => {
        panel.hidden = panel.dataset.demoPanel !== view;
      });
      if (policy) policy.hidden = view !== "customer";
    };
    viewTabs.forEach((tab, index) => {
      tab.type = "button";
      tab.addEventListener("click", () => activateView(tab.dataset.demoView));
      tab.addEventListener("keydown", (event) => {
        if (event.key !== "ArrowRight" && event.key !== "ArrowLeft") return;
        event.preventDefault();
        const nextIndex =
          event.key === "ArrowRight"
            ? (index + 1) % viewTabs.length
            : (index - 1 + viewTabs.length) % viewTabs.length;
        activateView(viewTabs[nextIndex].dataset.demoView);
        viewTabs[nextIndex].focus();
      });
    });
    activateView("provider");
  }

  const hashString = (input) => {
    let hash = 2166136261;
    for (let index = 0; index < input.length; index += 1) {
      hash ^= input.charCodeAt(index);
      hash = Math.imul(hash, 16777619);
    }
    return (hash >>> 0).toString(36).padStart(7, "0");
  };

  const tokenFor = (type, value) => `tok_${type}_d_${hashString(`${type}\u0000${value}`).slice(0, 7)}`;

  const detectors = [
    {
      type: "emirates_id",
      label: "Emirates ID",
      priority: 100,
      re: /\b784[ -]?\d{4}[ -]?\d{7}[ -]?\d\b/g,
    },
    {
      type: "iban",
      label: "IBAN",
      priority: 96,
      re: /\b[A-Z]{2}\d{2}(?:[ ]?[A-Z0-9]{4}){2,7}(?:[ ]?[A-Z0-9]{1,4})?\b/g,
    },
    {
      type: "email",
      label: "Email",
      priority: 92,
      re: /[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}/g,
    },
    {
      type: "credit_card",
      label: "Card",
      priority: 88,
      re: /\b(?:\d[ -]?){12,18}\d\b/g,
    },
    {
      type: "phone",
      label: "Phone",
      priority: 82,
      re: /\+\d{1,3}[\s\-]?\(?\d{1,4}\)?[\s\-]?\d{3,4}[\s\-]?\d{3,4}/g,
    },
    {
      type: "name",
      label: "Name",
      priority: 72,
      re: /\b(?:Customer|Contact|Name:)\s+([A-Z][a-z]+(?:\s+(?:Al\s+|Al-)?[A-Z][a-z]+){1,3})\b/g,
      group: 1,
    },
    {
      type: "name",
      label: "Arabic name",
      priority: 70,
      re: /(?:اسمي|أنا|انا|الاسم)\s+([\u0600-\u06FF]+(?:\s+[\u0600-\u06FF]+){0,2})/g,
      group: 1,
    },
  ];

  const detectValues = (text) => {
    const candidates = [];
    detectors.forEach((detector) => {
      detector.re.lastIndex = 0;
      let match;
      while ((match = detector.re.exec(text)) !== null) {
        let start = match.index;
        let value = match[0];
        if (detector.group) {
          const groupValue = match[detector.group];
          const offset = match[0].indexOf(groupValue);
          if (offset < 0) continue;
          start += offset;
          value = groupValue;
        }
        if (!value) continue;
        candidates.push({
          start,
          end: start + value.length,
          value,
          type: detector.type,
          label: detector.label,
          priority: detector.priority,
        });
      }
    });
    candidates.sort((a, b) => b.priority - a.priority || a.start - b.start);
    const accepted = [];
    candidates.forEach((candidate) => {
      const overlaps = accepted.some(
        (item) => candidate.start < item.end && item.start < candidate.end
      );
      if (!overlaps) accepted.push(candidate);
    });
    accepted.sort((a, b) => a.start - b.start);
    return accepted;
  };

  const playground = document.querySelector("[data-playground]");
  if (playground) {
    const input = playground.querySelector("[data-playground-input]");
    const output = playground.querySelector("[data-playground-output]");
    const count = playground.querySelector("[data-playground-count]");
    const types = playground.querySelector("[data-playground-types]");
    const samples = {
      ticket:
        "Customer Sara Al Mansoori (sara@example.ae, +971 50 123 4567) opened ticket #8842. Emirates ID 784-1985-1234567-3. IBAN AE07 0331 2345 6789 0123 456.",
      arabic:
        "اسمي نورة أحمد، رقم الهوية 784-1985-1234567-3. تواصلوا معي على +971 50 987 6543 أو noura@example.ae.",
      logs:
        "2026-11-28T09:42:11Z WARN payment failed user=sara@example.ae card=4111 1111 1111 1111 ip=10.12.4.8\n2026-11-28T09:42:12Z INFO support ticket opened customer=+971501234567 subject=cust_1042",
    };

    const render = () => {
      if (!input || !output) return;
      const text = input.value;
      const matches = detectValues(text);
      output.replaceChildren();
      if (!text.trim()) {
        output.textContent = "Nothing to redact yet.";
      } else if (!matches.length) {
        output.textContent = text;
      } else {
        let cursor = 0;
        matches.forEach((match) => {
          if (match.start > cursor) {
            output.append(document.createTextNode(text.slice(cursor, match.start)));
          }
          const token = document.createElement("span");
          token.className = "token";
          token.textContent = tokenFor(match.type, match.value);
          token.title = `${match.label} token`;
          output.append(token);
          cursor = match.end;
        });
        if (cursor < text.length) output.append(document.createTextNode(text.slice(cursor)));
      }
      if (count) count.textContent = String(matches.length);
      if (types) {
        if (!matches.length) {
          types.textContent = text.trim() ? "No sensitive values detected" : "Waiting for input";
        } else {
          const labels = [...new Set(matches.map((match) => match.label))];
          types.textContent = labels.join(" · ");
        }
      }
    };

    playground.querySelectorAll("[data-sample]").forEach((button) => {
      button.addEventListener("click", () => {
        const sample = samples[button.dataset.sample];
        if (!sample || !input) return;
        input.value = sample;
        render();
        input.focus();
      });
    });

    let timer;
    if (input) {
      input.addEventListener("input", () => {
        window.clearTimeout(timer);
        timer = window.setTimeout(render, 60);
      });
      if (!input.value.trim()) input.value = samples.ticket;
      render();
    }
  }

  const packExplorer = document.querySelector("[data-pack-explorer]");
  if (packExplorer) {
    const cards = [...packExplorer.querySelectorAll("[data-pack]")];
    const filters = [...packExplorer.querySelectorAll("[data-region-filter]")];
    const search = packExplorer.querySelector("[data-pack-search]");
    const empty = packExplorer.querySelector("[data-pack-empty]");
    const detail = {
      code: packExplorer.querySelector("[data-pack-code]"),
      name: packExplorer.querySelector("[data-pack-name]"),
      law: packExplorer.querySelector("[data-pack-law]"),
      timezone: packExplorer.querySelector("[data-pack-timezone]"),
      currency: packExplorer.querySelector("[data-pack-currency]"),
      types: packExplorer.querySelector("[data-pack-types]"),
    };
    let activeRegion = "all";

    const visibleCards = () => cards.filter((card) => !card.hidden);

    const selectCard = (card, updateHash = true) => {
      if (!card) return;
      cards.forEach((item) => item.setAttribute("aria-pressed", String(item === card)));
      const data = card.dataset;
      if (detail.code) detail.code.textContent = data.pack;
      if (detail.name) detail.name.textContent = data.name;
      if (detail.law) detail.law.textContent = data.law;
      if (detail.timezone) detail.timezone.textContent = data.timezone;
      if (detail.currency) detail.currency.textContent = data.currency;
      if (detail.types) {
        detail.types.replaceChildren();
        (data.types || "").split(",").forEach((type) => {
          if (!type.trim()) return;
          const chip = document.createElement("span");
          chip.textContent = type.trim();
          detail.types.append(chip);
        });
      }
      if (updateHash) {
        try {
          history.replaceState(null, "", `#${data.pack}`);
        } catch {
          window.location.hash = data.pack;
        }
      }
    };

    const applyFilters = () => {
      const query = (search?.value || "").trim().toLowerCase();
      cards.forEach((card) => {
        const data = card.dataset;
        const regionMatch = activeRegion === "all" || data.region === activeRegion;
        const haystack = `${data.pack} ${data.name} ${data.law} ${data.region}`.toLowerCase();
        const queryMatch = !query || haystack.includes(query);
        card.hidden = !(regionMatch && queryMatch);
      });
      const visible = visibleCards();
      if (empty) empty.hidden = visible.length > 0;
      packExplorer.classList.toggle("is-empty", visible.length === 0);
      const selected = cards.find((card) => card.getAttribute("aria-pressed") === "true");
      if (!selected || selected.hidden) {
        if (visible.length) selectCard(visible[0]);
      }
    };

    filters.forEach((button) => {
      button.type = "button";
      button.addEventListener("click", () => {
        activeRegion = button.dataset.regionFilter || "all";
        filters.forEach((item) => {
          item.setAttribute("aria-pressed", String(item === button));
        });
        applyFilters();
      });
    });

    if (search) {
      search.addEventListener("input", applyFilters);
    }

    cards.forEach((card) => {
      card.type = "button";
      card.addEventListener("click", () => selectCard(card));
    });

    const hash = window.location.hash.replace("#", "").toUpperCase();
    const initial = cards.find((card) => card.dataset.pack === hash) || visibleCards()[0] || cards[0];
    if (initial) selectCard(initial, false);
    applyFilters();
  }
})();

/* Live console tabs: manual activation, lazy iframes, poster fallback. */
(() => {
  const root = document.querySelector("[data-live]");
  if (!root) return;

  const tabs = Array.from(root.querySelectorAll("[data-live-tab]"));
  const panels = Array.from(root.querySelectorAll("[data-live-panel]"));
  const status = root.querySelector("[data-live-status]");
  if (!tabs.length || !panels.length) return;

  let activeTab = tabs.find((tab) => tab.getAttribute("aria-selected") === "true") || tabs[0];

  const setStatus = (message) => {
    if (status) status.textContent = message;
  };

  const panelFor = (tab) => document.getElementById(tab.getAttribute("aria-controls"));

  const syncUrl = (panel, iframe) => {
    const bar = panel.querySelector("[data-live-url]");
    if (!bar) return;
    try {
      const location = iframe.contentWindow.location;
      if (!location.pathname.endsWith("/live/console.html")) return;
      const view = (location.hash || "#overview").slice(1) || "overview";
      bar.textContent = `app.haven.local/${view}`;
    } catch {
      /* Cross-origin is not expected here. */
    }
  };

  const showTab = (tab, options = {}) => {
    activeTab = tab;
    tabs.forEach((item) => {
      const selected = item === tab;
      item.setAttribute("aria-selected", String(selected));
      item.tabIndex = selected ? 0 : -1;
    });
    panels.forEach((panel) => {
      panel.hidden = panel.id !== tab.getAttribute("aria-controls");
    });
    if (options.focus) tab.focus();
  };

  const failPanel = (tab, panel, iframe, viewport, launch) => {
    if (iframe.dataset.loaded === "true") return;
    iframe.dataset.loading = "false";
    iframe.hidden = true;
    viewport.classList.remove("is-loading", "is-live");
    panel.setAttribute("aria-busy", "false");
    if (launch) {
      launch.hidden = false;
      launch.textContent = "Retry interactive demo";
    }
    setStatus(`The ${tab.textContent.trim()} demo did not load. You can open it full screen instead.`);
  };

  const loadPanel = (tab) => {
    const panel = panelFor(tab);
    if (!panel) return;
    const iframe = panel.querySelector("iframe[data-src]");
    const viewport = panel.querySelector("[data-live-viewport]");
    const launch = panel.querySelector("[data-live-launch]");
    const loading = panel.querySelector(".live-loading");
    if (!iframe || !viewport) return;

    if (iframe.dataset.loaded === "true") {
      iframe.hidden = false;
      viewport.classList.add("is-live");
      viewport.classList.remove("is-loading");
      panel.setAttribute("aria-busy", "false");
      return;
    }
    if (iframe.dataset.loading === "true") return;

    iframe.dataset.loading = "true";
    iframe.hidden = true;
    viewport.classList.add("is-loading");
    viewport.classList.remove("is-live");
    panel.setAttribute("aria-busy", "true");
    if (loading) loading.hidden = false;
    if (launch) {
      launch.hidden = true;
      launch.textContent = "Launch interactive demo";
    }
    setStatus(`Loading the ${tab.textContent.trim()} demo.`);

    const timer = window.setTimeout(() => {
      failPanel(tab, panel, iframe, viewport, launch);
    }, 9000);

    iframe.onload = () => {
      window.clearTimeout(timer);
      let reachable = false;
      try {
        const location = iframe.contentWindow.location;
        reachable = location.pathname.endsWith("/live/console.html");
      } catch {
        reachable = false;
      }
      if (!reachable) {
        failPanel(tab, panel, iframe, viewport, launch);
        return;
      }
      iframe.dataset.loaded = "true";
      iframe.dataset.loading = "false";
      iframe.hidden = false;
      viewport.classList.remove("is-loading");
      viewport.classList.add("is-live");
      panel.setAttribute("aria-busy", "false");
      if (loading) loading.hidden = true;
      setStatus(`${tab.textContent.trim()} demo ready.`);
      syncUrl(panel, iframe);
      if (iframe.dataset.hashbound !== "true") {
        try {
          iframe.contentWindow.addEventListener("hashchange", () => syncUrl(panel, iframe));
          iframe.dataset.hashbound = "true";
        } catch {
          /* Ignore. */
        }
      }
    };

    iframe.onerror = () => {
      window.clearTimeout(timer);
      failPanel(tab, panel, iframe, viewport, launch);
    };

    let src = iframe.dataset.src;
    if (iframe.dataset.attempts) {
      const [path, hash] = src.split("#");
      src = `${path}${path.includes("?") ? "&" : "?"}live=${Date.now()}${hash ? `#${hash}` : ""}`;
    }
    iframe.dataset.attempts = String(Number(iframe.dataset.attempts || 0) + 1);
    iframe.src = src;
  };

  const activate = (tab, options = {}) => {
    showTab(tab, options);
    loadPanel(tab);
  };

  tabs.forEach((tab, index) => {
    tab.addEventListener("click", () => activate(tab));
    tab.addEventListener("keydown", (event) => {
      let next = null;
      if (event.key === "ArrowRight") next = tabs[(index + 1) % tabs.length];
      else if (event.key === "ArrowLeft") next = tabs[(index - 1 + tabs.length) % tabs.length];
      else if (event.key === "Home") next = tabs[0];
      else if (event.key === "End") next = tabs[tabs.length - 1];
      else if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        activate(tab);
        return;
      }
      if (next) {
        event.preventDefault();
        showTab(next, { focus: true });
      }
    });
  });

  root.querySelectorAll("[data-live-launch]").forEach((button) => {
    button.addEventListener("click", () => {
      const panel = button.closest("[data-live-panel]");
      const tab = tabs.find((item) => item.getAttribute("aria-controls") === panel.id);
      if (tab) activate(tab);
    });
  });

  showTab(activeTab);

  if ("IntersectionObserver" in window) {
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          loadPanel(activeTab);
          observer.disconnect();
        }
      },
      { rootMargin: "300px 0px" }
    );
    observer.observe(root);
  } else {
    loadPanel(activeTab);
  }
})();

/* Boundary section: status and counters work with or without WebGL. */
(() => {
  const buttons = Array.from(document.querySelectorAll("[data-boundary-send]"));
  if (!buttons.length) return;

  const status = document.querySelector("[data-boundary-status]");
  const tokenized = document.querySelector("[data-boundary-tokenized]");
  const crossed = document.querySelector("[data-boundary-crossed]");
  const blocked = document.querySelector("[data-boundary-blocked]");
  let customerTimer = 0;

  const setStatus = (message) => {
    if (status) status.textContent = message;
  };

  const bump = (node, amount) => {
    if (!node) return;
    node.textContent = String(Number(node.textContent || 0) + amount);
  };

  buttons.forEach((button) => {
    button.addEventListener("click", () => {
      const type = button.dataset.boundarySend;
      if (type === "customer") {
        setStatus("Sending a customer record: email, phone, IBAN…");
        window.clearTimeout(customerTimer);
        customerTimer = window.setTimeout(() => {
          bump(tokenized, 3);
          bump(crossed, 3);
          setStatus("3 values tokenized. The provider received tokens only.");
        }, 900);
      } else {
        setStatus("Blocked by policy: salary fields are deny-by-default. The raw record never crossed.");
        bump(blocked, 1);
      }
      window.dispatchEvent(new CustomEvent("haven:boundary", { detail: { type } }));
    });
  });
})();

/* Homepage jurisdiction preview: pack context and local policy clock. */
(() => {
  const root = document.querySelector("[data-jurisdiction-picker]");
  if (!root) return;

  const buttons = Array.from(root.querySelectorAll("[data-jurisdiction]"));
  if (!buttons.length) return;

  const fields = {
    code: root.querySelector("[data-jur-code]"),
    name: root.querySelector("[data-jur-name]"),
    region: root.querySelector("[data-jur-region]"),
    law: root.querySelector("[data-jur-law]"),
    currency: root.querySelector("[data-jur-currency]"),
    label: root.querySelector("[data-jur-label]"),
    sample: root.querySelector("[data-jur-sample]"),
    token: root.querySelector("[data-jur-token]"),
    types: root.querySelector("[data-jur-types]"),
    count: root.querySelector("[data-jur-count]"),
    clock: root.querySelector("[data-jur-clock]"),
    timezone: root.querySelector("[data-jur-tz]"),
  };

  let timezone = "Asia/Dubai";

  const updateClock = () => {
    if (!fields.clock) return;
    try {
      fields.clock.textContent = new Intl.DateTimeFormat("en-GB", {
        timeZone: timezone,
        hour: "2-digit",
        minute: "2-digit",
        hour12: false,
      }).format(new Date());
    } catch {
      fields.clock.textContent = "--:--";
    }
  };

  const select = (button) => {
    if (!button) return;
    buttons.forEach((item) => item.setAttribute("aria-pressed", String(item === button)));
    const data = button.dataset;
    if (fields.code) fields.code.textContent = data.jurisdiction || "";
    if (fields.name) fields.name.textContent = data.name || "";
    if (fields.region) fields.region.textContent = data.region || "";
    if (fields.law) fields.law.textContent = data.law || "";
    if (fields.currency) fields.currency.textContent = data.currency || "";
    if (fields.label) fields.label.textContent = data.label || "";
    if (fields.sample) fields.sample.textContent = data.sample || "";
    if (fields.token) fields.token.textContent = data.token || "";

    const types = (data.types || "").split(",").map((type) => type.trim()).filter(Boolean);
    if (fields.types) {
      fields.types.replaceChildren(
        ...types.map((type) => {
          const chip = document.createElement("span");
          chip.textContent = type;
          return chip;
        })
      );
    }
    if (fields.count) {
      fields.count.textContent = `${types.length} entity type${types.length === 1 ? "" : "s"}`;
    }

    timezone = data.timezone || "UTC";
    if (fields.timezone) fields.timezone.textContent = timezone;
    updateClock();
  };

  buttons.forEach((button) => {
    button.type = "button";
    button.addEventListener("click", () => select(button));
  });

  select(buttons[0]);
  window.setInterval(updateClock, 30000);
})();
