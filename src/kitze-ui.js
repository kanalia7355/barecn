/**
 * ui.kitze — Zero-React Web Platform Runtime
 * Tailwind v4 + Basecoat CSS + Native <dialog> + Popover API + data-kitze-* attributes
 * (with optional <kitze-*> Custom Element aliases).
 * Zero dependencies. No React, no Framer Motion, no Radix, no Vaul, no cmdk.
 */

const MOBILE_MQ = "(max-width: 767.98px)";
const INITIALIZED = new WeakSet();
const CONTROLLERS = new WeakMap();

const resolveElement = (idOrEl) =>
  typeof idOrEl === "string" ? document.getElementById(idOrEl) : idOrEl;

const getController = (el) => {
  if (!el) return null;
  if (CONTROLLERS.has(el)) return CONTROLLERS.get(el);
  const innerDialog = el.querySelector?.("dialog");
  return innerDialog ? CONTROLLERS.get(innerDialog) || null : null;
};

/* ---------------------------------------------------------------------------
   1. [data-kitze-responsive-drawer] on <dialog> (alias: <kitze-responsive-drawer>)
   Desktop (>= 768px): centered modal <dialog>
   Mobile  (<  768px) or [data-force-mobile="true"]: 1:1 pointer-tracked sheet
   --------------------------------------------------------------------------- */
function initResponsiveDrawer(dialog, eventTarget = dialog) {
  if (!dialog || dialog.tagName !== "DIALOG" || INITIALIZED.has(dialog)) return;
  INITIALIZED.add(dialog);
  dialog.classList.add("kitze-responsive-drawer");

  const panel = dialog.querySelector(".kitze-drawer-panel");
  const body = dialog.querySelector(".kitze-drawer-body");

  const open = (opts = {}) => {
    if (dialog.open) return;
    if (opts.forceMobile === true) {
      dialog.dataset.forceMobile = "true";
      dialog.dataset.forceMobileTemp = "true";
    } else if (opts.forceMobile === false) {
      delete dialog.dataset.forceMobile;
    }
    delete dialog.dataset.closing;
    dialog.style.setProperty("--drawer-swipe-y", "0px");
    dialog.style.setProperty("--drawer-swipe-progress", "0");
    dialog.showModal();
    eventTarget.dispatchEvent(new CustomEvent("kitze:open", { bubbles: true }));
  };

  const close = () => {
    if (!dialog.open || dialog.dataset.closing !== undefined) return;
    dialog.dataset.closing = "";
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const finish = () => {
      if (dialog.open) dialog.close();
      delete dialog.dataset.closing;
      if (dialog.dataset.forceMobileTemp === "true") {
        delete dialog.dataset.forceMobile;
        delete dialog.dataset.forceMobileTemp;
      }
      dialog.style.setProperty("--drawer-swipe-y", "0px");
      dialog.style.setProperty("--drawer-swipe-progress", "0");
      eventTarget.dispatchEvent(new CustomEvent("kitze:close", { bubbles: true }));
    };
    if (reduced) finish();
    else window.setTimeout(finish, 260);
  };

  const toggle = (opts) => (dialog.open ? close() : open(opts));
  const ctrl = { open, close, toggle };
  CONTROLLERS.set(dialog, ctrl);
  if (eventTarget !== dialog) CONTROLLERS.set(eventTarget, ctrl);

  // Backdrop click & declarative close buttons
  dialog.addEventListener("click", (e) => {
    if (e.target === dialog || e.target.closest("[data-kitze-close]")) close();
  });

  // Intercept Escape for animated close
  dialog.addEventListener("cancel", (e) => {
    e.preventDefault();
    close();
  });

  // 1:1 pointer-tracked swipe-to-dismiss with upward rubber-band & velocity
  if (panel) {
    let dragging = false;
    let startY = 0;
    let currentY = 0;
    let startTime = 0;
    let pointerId = null;

    const isSheetMode = () =>
      dialog.dataset.forceMobile === "true" || window.matchMedia(MOBILE_MQ).matches;

    const onPointerDown = (e) => {
      if (!isSheetMode() || e.button > 0) return;
      const onHandle = Boolean(
        e.target.closest(".kitze-drawer-handle-bar, .kitze-drawer-header")
      );
      const canDragBody = !body || body.scrollTop <= 0;
      if (!onHandle && !canDragBody) return;
      if (
        e.target.closest("a, button, input, textarea, select, [role='button']")
      ) {
        return;
      }

      dragging = true;
      startY = e.clientY;
      currentY = 0;
      startTime = performance.now();
      pointerId = e.pointerId;
      dialog.dataset.swiping = "";
      panel.setPointerCapture?.(pointerId);
    };

    const onPointerMove = (e) => {
      if (!dragging || e.pointerId !== pointerId) return;
      const dy = e.clientY - startY;
      if (dy < 0 && body && body.scrollTop > 0) {
        endDrag(false);
        return;
      }
      // Rubber-band resistance upward, 1:1 tracking downward
      currentY = dy < 0 ? dy * 0.18 : dy;
      const h = Math.max(panel.offsetHeight, 240);
      const progress = Math.max(0, Math.min(1, currentY / h));
      dialog.style.setProperty("--drawer-swipe-y", `${currentY}px`);
      dialog.style.setProperty("--drawer-swipe-progress", progress.toFixed(3));
    };

    const endDrag = (allowDismiss) => {
      if (!dragging) return;
      dragging = false;
      delete dialog.dataset.swiping;
      if (pointerId !== null) {
        panel.releasePointerCapture?.(pointerId);
        pointerId = null;
      }

      const elapsed = Math.max(1, performance.now() - startTime);
      const velocity = currentY / elapsed; // px/ms
      const h = Math.max(panel.offsetHeight, 240);
      const shouldClose =
        allowDismiss && (currentY > h * 0.3 || (currentY > 40 && velocity > 0.45));

      if (shouldClose) {
        close();
      } else {
        dialog.style.setProperty("--drawer-swipe-y", "0px");
        dialog.style.setProperty("--drawer-swipe-progress", "0");
      }
    };

    panel.addEventListener("pointerdown", onPointerDown);
    panel.addEventListener("pointermove", onPointerMove);
    panel.addEventListener("pointerup", () => endDrag(true));
    panel.addEventListener("pointercancel", () => endDrag(false));
  }
}

/* ---------------------------------------------------------------------------
   2. [data-kitze-theme-switch] on <button> (alias: <kitze-theme-switch>)
   --------------------------------------------------------------------------- */
const SUN_SVG =
  '<svg class="kitze-icon-sun" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></svg>';
const MOON_SVG =
  '<svg class="kitze-icon-moon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>';

function initThemeSwitch(btn) {
  if (!btn || INITIALIZED.has(btn)) return;
  INITIALIZED.add(btn);

  const variant = btn.dataset.variant || btn.getAttribute("variant") || "slider";
  if (btn.tagName === "BUTTON" && !btn.getAttribute("type")) btn.type = "button";

  if (!btn.children.length) {
    if (variant === "minimal") {
      btn.classList.add("kitze-theme-minimal");
      btn.innerHTML = `${SUN_SVG.replace(/14/g, "16")}${MOON_SVG.replace(/14/g, "16")}`;
    } else {
      btn.classList.add("kitze-theme-slider");
      btn.innerHTML =
        '<span class="kitze-theme-stars" aria-hidden="true">' +
        '<span style="left:10px;top:6px;width:2px;height:2px;animation-delay:0s"></span>' +
        '<span style="left:5px;top:14px;width:1.5px;height:1.5px;animation-delay:0.3s"></span>' +
        '<span style="left:13px;top:22px;width:2px;height:2px;animation-delay:0.6s"></span>' +
        '<span style="left:19px;top:11px;width:1.5px;height:1.5px;animation-delay:0.9s"></span>' +
        '<span style="left:24px;top:19px;width:2px;height:2px;animation-delay:1.2s"></span>' +
        `</span><span class="kitze-theme-knob">${SUN_SVG}${MOON_SVG}</span>`;
    }
  } else {
    btn.classList.add(variant === "minimal" ? "kitze-theme-minimal" : "kitze-theme-slider");
  }

  const sync = () => {
    const dark = document.documentElement.classList.contains("dark");
    btn.setAttribute("aria-pressed", String(dark));
    btn.setAttribute("aria-label", dark ? "Switch to light theme" : "Switch to dark theme");
  };

  btn.addEventListener("click", () => {
    toggleTheme();
    sync();
  });
  window.addEventListener("kitze:theme-change", sync);
  sync();
}

/* ---------------------------------------------------------------------------
   3. [data-kitze-segmented-control] on <div> (alias: <kitze-segmented-control>)
   --------------------------------------------------------------------------- */
function initSegmentedControl(el) {
  if (!el || INITIALIZED.has(el)) return;
  INITIALIZED.add(el);

  if (!el.getAttribute("role")) el.setAttribute("role", "tablist");
  let indicator = el.querySelector(":scope > .kitze-seg-indicator");
  if (!indicator) {
    indicator = document.createElement("span");
    indicator.className = "kitze-seg-indicator";
    indicator.setAttribute("aria-hidden", "true");
    el.prepend(indicator);
  }

  const tabs = () => Array.from(el.querySelectorAll(':scope > [role="tab"]'));

  const positionIndicator = (active) => {
    if (!active) return;
    el.style.setProperty("--seg-x", `${active.offsetLeft}px`);
    el.style.setProperty("--seg-w", `${active.offsetWidth}px`);
  };

  const select = (target, emit = true) => {
    tabs().forEach((tab) => {
      const active = tab === target;
      tab.setAttribute("aria-selected", String(active));
      tab.tabIndex = active ? 0 : -1;
    });
    positionIndicator(target);
    if (emit) {
      el.dispatchEvent(
        new CustomEvent("kitze:change", {
          bubbles: true,
          detail: { value: target.dataset.value ?? target.textContent.trim() },
        })
      );
    }
  };

  el.addEventListener("click", (e) => {
    const tab = e.target.closest('[role="tab"]');
    if (tab && tab.parentElement === el && !tab.disabled) select(tab);
  });

  el.addEventListener("keydown", (e) => {
    const list = tabs().filter((t) => !t.disabled);
    const idx = list.indexOf(document.activeElement);
    if (idx === -1) return;
    let next = idx;
    if (e.key === "ArrowRight") next = (idx + 1) % list.length;
    else if (e.key === "ArrowLeft") next = (idx - 1 + list.length) % list.length;
    else if (e.key === "Home") next = 0;
    else if (e.key === "End") next = list.length - 1;
    else return;
    e.preventDefault();
    list[next].focus();
    select(list[next]);
  });

  const initial =
    tabs().find((t) => t.getAttribute("aria-selected") === "true") || tabs()[0];
  if (initial) requestAnimationFrame(() => select(initial, false));

  const ro = new ResizeObserver(() => {
    const active = tabs().find((t) => t.getAttribute("aria-selected") === "true");
    if (active) positionIndicator(active);
  });
  ro.observe(el);
}

/* ---------------------------------------------------------------------------
   4. [data-kitze-tabs] on <div> (alias: <kitze-tabs>)
   --------------------------------------------------------------------------- */
function initTabs(el) {
  if (!el || INITIALIZED.has(el)) return;
  INITIALIZED.add(el);

  const tablist = el.querySelector('[role="tablist"]');
  const tabs = () =>
    Array.from((tablist || el).querySelectorAll('[role="tab"]')).filter(
      (t) => t.closest("[data-kitze-tabs], kitze-tabs") === el
    );
  const panels = () =>
    Array.from(el.querySelectorAll('[role="tabpanel"]')).filter(
      (p) => p.closest("[data-kitze-tabs], kitze-tabs") === el
    );

  const activate = (tab, emit = true) => {
    const targetId = tab.getAttribute("aria-controls") || tab.dataset.tab;
    tabs().forEach((t) => {
      const active = t === tab;
      t.setAttribute("aria-selected", String(active));
      t.tabIndex = active ? 0 : -1;
    });
    panels().forEach((p) => {
      const match = p.id === targetId || p.dataset.panel === targetId;
      p.hidden = !match;
    });
    if (emit) {
      el.dispatchEvent(
        new CustomEvent("kitze:tab-change", {
          bubbles: true,
          detail: { value: targetId },
        })
      );
    }
  };

  el.addEventListener("click", (e) => {
    const tab = e.target.closest('[role="tab"]');
    if (tab && tabs().includes(tab)) activate(tab);
  });

  el.addEventListener("keydown", (e) => {
    const list = tabs();
    const idx = list.indexOf(document.activeElement);
    if (idx === -1) return;
    let next = idx;
    if (e.key === "ArrowRight") next = (idx + 1) % list.length;
    else if (e.key === "ArrowLeft") next = (idx - 1 + list.length) % list.length;
    else if (e.key === "Home") next = 0;
    else if (e.key === "End") next = list.length - 1;
    else return;
    e.preventDefault();
    list[next].focus();
    activate(list[next]);
  });

  const initial =
    tabs().find((t) => t.getAttribute("aria-selected") === "true") || tabs()[0];
  if (initial) activate(initial, false);
}

/* ---------------------------------------------------------------------------
   5. [data-kitze-dropdown] & [data-kitze-popover] (aliases: <kitze-dropdown>, <kitze-popover>)
   Native Popover API + smart viewport flip + 2-step Delete -> Sure? + Cmd/Ctrl bypass
   --------------------------------------------------------------------------- */
function positionAnchoredPopover(trigger, surface, align = "start") {
  const rect = trigger.getBoundingClientRect();
  const sRect = surface.getBoundingClientRect();
  const pad = 8;
  let top = rect.bottom + 6;
  let flipped = false;
  if (top + sRect.height > window.innerHeight - pad && rect.top - sRect.height - 6 > pad) {
    top = rect.top - sRect.height - 6;
    flipped = true;
  }
  let left = align === "end" ? rect.right - sRect.width : rect.left;
  left = Math.max(pad, Math.min(left, window.innerWidth - sRect.width - pad));
  surface.style.position = "fixed";
  surface.style.top = `${top}px`;
  surface.style.left = `${left}px`;
  surface.dataset.side = flipped ? "top" : "bottom";
}

const CONFIRM_SAVED = new WeakMap();

function resetConfirmItem(item) {
  delete item.dataset.confirming;
  const saved = CONFIRM_SAVED.get(item);
  if (saved) {
    item.replaceChildren(...saved.map((n) => n.cloneNode(true)));
  }
}

function initPopover(el) {
  if (!el || INITIALIZED.has(el)) return;
  INITIALIZED.add(el);

  const trigger = el.querySelector("[data-popover-trigger]");
  const surface = el.querySelector("[popover]");
  if (!trigger || !surface) return;

  surface.classList.add("kitze-popover-surface");
  const align = el.dataset.align || el.getAttribute("align") || "start";
  const place = () => positionAnchoredPopover(trigger, surface, align);

  const onViewportChange = () => {
    if (surface.matches(":popover-open")) place();
  };

  trigger.addEventListener("click", (e) => {
    e.stopPropagation();
    if (surface.matches(":popover-open")) surface.hidePopover();
    else {
      surface.showPopover();
      place();
    }
  });

  surface.addEventListener("toggle", (e) => {
    const open = e.newState === "open";
    trigger.setAttribute("aria-expanded", String(open));
    if (open) {
      place();
      window.addEventListener("scroll", onViewportChange, true);
      window.addEventListener("resize", onViewportChange);
      const first = surface.querySelector('[role="menuitem"], input, button, a');
      first?.focus();
    } else {
      window.removeEventListener("scroll", onViewportChange, true);
      window.removeEventListener("resize", onViewportChange);
      surface.querySelectorAll("[data-confirming='true']").forEach(resetConfirmItem);
    }
  });

  surface.addEventListener("keydown", (e) => {
    const items = Array.from(surface.querySelectorAll('[role="menuitem"]:not([disabled])'));
    if (!items.length) return;
    const idx = items.indexOf(document.activeElement);
    if (e.key === "ArrowDown") {
      e.preventDefault();
      items[(idx + 1) % items.length].focus();
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      items[(idx - 1 + items.length) % items.length].focus();
    } else if (e.key === "Home") {
      e.preventDefault();
      items[0].focus();
    } else if (e.key === "End") {
      e.preventDefault();
      items[items.length - 1].focus();
    }
  });

  surface.addEventListener("click", (e) => {
    if (e.target.closest("[data-kitze-close]")) {
      surface.hidePopover();
      return;
    }
    const item = e.target.closest("[data-confirm-inline]");
    if (item) {
      const bypass = e.metaKey || e.ctrlKey;
      if (!bypass && item.dataset.confirming !== "true") {
        e.preventDefault();
        e.stopPropagation();
        if (!CONFIRM_SAVED.has(item)) {
          CONFIRM_SAVED.set(
            item,
            Array.from(item.childNodes).map((n) => n.cloneNode(true))
          );
        }
        item.dataset.confirming = "true";
        item.textContent = item.dataset.confirmLabel || "Sure? Click again";
        return;
      }
      resetConfirmItem(item);
      item.dispatchEvent(
        new CustomEvent("kitze:confirmed-delete", {
          bubbles: true,
          detail: { bypassed: bypass },
        })
      );
      surface.hidePopover();
      return;
    }
    if (e.target.closest('[role="menuitem"]')) {
      surface.hidePopover();
    }
  });
}

/* ---------------------------------------------------------------------------
   6. [data-kitze-command] on <dialog> (alias: <kitze-command>)
   --------------------------------------------------------------------------- */
function initCommand(dialog, hostEl = dialog) {
  if (!dialog || dialog.tagName !== "DIALOG" || INITIALIZED.has(dialog)) return;
  INITIALIZED.add(dialog);
  dialog.classList.add("kitze-command-dialog");

  const input = dialog.querySelector("input");
  const emptyEl = dialog.querySelector("[data-command-empty]");
  if (!input) return;

  const items = () => Array.from(dialog.querySelectorAll(".kitze-command-item"));
  const groups = () => Array.from(dialog.querySelectorAll(".kitze-command-group"));
  const visibleItems = () => items().filter((el) => !el.hidden);

  const setActive = (idx) => {
    const list = visibleItems();
    list.forEach((el, i) => {
      el.setAttribute("aria-selected", String(i === idx));
      if (i === idx) el.scrollIntoView({ block: "nearest" });
    });
  };

  const filter = () => {
    const q = input.value.trim().toLowerCase();
    let shown = 0;
    items().forEach((el) => {
      const hay = `${el.textContent} ${el.dataset.keywords || ""}`.toLowerCase();
      const match = !q || hay.includes(q);
      el.hidden = !match;
      if (match) shown++;
    });
    groups().forEach((g) => {
      g.hidden = !g.querySelector(".kitze-command-item:not([hidden])");
    });
    if (emptyEl) emptyEl.hidden = shown > 0;
    setActive(0);
  };

  const open = () => {
    input.value = "";
    filter();
    dialog.showModal();
    input.focus();
  };

  const close = () => {
    if (dialog.open) dialog.close();
  };

  const toggle = () => (dialog.open ? close() : open());
  const ctrl = { open, close, toggle };
  CONTROLLERS.set(dialog, ctrl);
  if (hostEl !== dialog) CONTROLLERS.set(hostEl, ctrl);

  input.addEventListener("input", filter);

  input.addEventListener("keydown", (e) => {
    const list = visibleItems();
    if (!list.length) return;
    const cur = Math.max(
      0,
      list.findIndex((el) => el.getAttribute("aria-selected") === "true")
    );
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setActive((cur + 1) % list.length);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setActive((cur - 1 + list.length) % list.length);
    } else if (e.key === "Enter") {
      e.preventDefault();
      const target = list[cur];
      close();
      target?.click();
    }
  });

  dialog.addEventListener("click", (e) => {
    if (e.target === dialog || e.target.closest(".kitze-command-item")) close();
  });

  const hasShortcut =
    dialog.hasAttribute("data-shortcut") ||
    hostEl.hasAttribute("shortcut") ||
    hostEl.hasAttribute("data-shortcut");
  if (hasShortcut) {
    window.addEventListener("keydown", (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        toggle();
      }
    });
  }
}

/* ---------------------------------------------------------------------------
   7. Imperative Toast API on Basecoat .toaster / .toast stack
   --------------------------------------------------------------------------- */
const TOAST_ICONS = {
  info: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>',
  success: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>',
  warning: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg>',
  error: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/></svg>',
};

function ensureToaster() {
  let el = document.querySelector(".toaster[data-kitze-toaster], .toaster");
  if (!el) {
    el = document.createElement("ol");
    el.className = "toaster";
    el.dataset.kitzeToaster = "";
    el.setAttribute("role", "region");
    el.setAttribute("aria-label", "Notifications");
    document.body.appendChild(el);
  }
  return el;
}

function layoutToaster(host) {
  const active = Array.from(
    host.querySelectorAll('.toast:not([aria-hidden="true"])')
  ).reverse();
  const frontHeight = active[0]?.scrollHeight || 0;
  let offset = 0;
  active.forEach((toast, idx) => {
    const h = toast.scrollHeight;
    toast.style.setProperty("--toast-index", String(idx));
    toast.style.setProperty("--toast-height", `${h}px`);
    toast.style.setProperty("--toast-front-height", `${frontHeight}px`);
    toast.style.setProperty("--toast-offset", `${offset}px`);
    if (idx >= 3) toast.dataset.toastStackOverflow = "";
    else delete toast.dataset.toastStackOverflow;
    offset += h + 12;
  });
}

export function kitzeToast({
  title = "",
  description = "",
  variant,
  category,
  duration = 4000,
  action,
} = {}) {
  const host = ensureToaster();
  const rawCat = category || variant || "info";
  const cat = rawCat === "destructive" ? "error" : rawCat === "default" ? "info" : rawCat;

  const li = document.createElement("li");
  li.className = "toast";
  li.dataset.category = cat;
  li.setAttribute("role", cat === "error" ? "alert" : "status");
  li.setAttribute("aria-live", cat === "error" ? "assertive" : "polite");

  const content = document.createElement("div");
  content.className = "toast-content";
  content.innerHTML = TOAST_ICONS[cat] || TOAST_ICONS.info;

  const section = document.createElement("section");
  const h2 = document.createElement("h2");
  h2.textContent = title;
  section.appendChild(h2);
  if (description) {
    const p = document.createElement("p");
    p.textContent = description;
    section.appendChild(p);
  }

  const footer = document.createElement("footer");

  const dismiss = () => {
    if (li.getAttribute("aria-hidden") === "true") return;
    li.setAttribute("aria-hidden", "true");
    layoutToaster(host);
    window.setTimeout(() => {
      li.remove();
      layoutToaster(host);
    }, 420);
  };

  if (action && action.label) {
    const actBtn = document.createElement("button");
    actBtn.type = "button";
    actBtn.className = "btn";
    actBtn.dataset.variant = "outline";
    actBtn.dataset.toastAction = "";
    actBtn.textContent = action.label;
    actBtn.addEventListener("click", () => {
      action.onClick?.();
      dismiss();
    });
    footer.appendChild(actBtn);
  }

  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.className = "btn";
  closeBtn.dataset.variant = "ghost";
  closeBtn.dataset.size = "icon-sm";
  closeBtn.setAttribute("aria-label", "Dismiss notification");
  closeBtn.textContent = "×";
  closeBtn.addEventListener("click", dismiss);
  footer.appendChild(closeBtn);

  content.append(section, footer);
  li.appendChild(content);
  host.appendChild(li);
  requestAnimationFrame(() => layoutToaster(host));

  if (duration > 0) {
    let timer = window.setTimeout(dismiss, duration);
    li.addEventListener("mouseenter", () => window.clearTimeout(timer));
    li.addEventListener("mouseleave", () => {
      timer = window.setTimeout(dismiss, 1800);
    });
  }
  return dismiss;
}

/* ---------------------------------------------------------------------------
   8. Theme controller + declarative trigger delegation
   --------------------------------------------------------------------------- */
export function setTheme(mode) {
  const dark = mode === "dark";
  document.documentElement.classList.toggle("dark", dark);
  try {
    localStorage.setItem("kitze-theme", mode);
  } catch {}
  window.dispatchEvent(new CustomEvent("kitze:theme-change", { detail: { mode } }));
}

export function toggleTheme() {
  setTheme(document.documentElement.classList.contains("dark") ? "light" : "dark");
}

document.addEventListener("click", (e) => {
  const trigger = e.target.closest("[data-kitze-open]");
  if (!trigger) return;
  const target = document.getElementById(trigger.dataset.kitzeOpen);
  if (!target) return;
  const forceMobile =
    trigger.dataset.kitzeForceMobile === "true" ? true : undefined;
  openKitze(target, forceMobile !== undefined ? { forceMobile } : undefined);
});

export function openKitze(idOrEl, opts) {
  const el = resolveElement(idOrEl);
  if (!el) return;
  const ctrl = getController(el);
  if (ctrl) ctrl.open(opts);
  else if (typeof el.open === "function") el.open(opts);
  else if (el.tagName === "DIALOG") el.showModal();
}

export function closeKitze(idOrEl) {
  const el = resolveElement(idOrEl);
  if (!el) return;
  const ctrl = getController(el);
  if (ctrl) ctrl.close();
  else if (typeof el.close === "function") el.close();
}

export function toggleKitze(idOrEl, opts) {
  const el = resolveElement(idOrEl);
  if (!el) return;
  const ctrl = getController(el);
  if (ctrl) ctrl.toggle(opts);
  else if (typeof el.toggle === "function") el.toggle(opts);
}

/* ---------------------------------------------------------------------------
   9. Auto-init(root) + MutationObserver for dynamic HTML (HTMX / fragments)
   --------------------------------------------------------------------------- */
const SELECTORS = [
  ["[data-kitze-responsive-drawer]", (el) => initResponsiveDrawer(el)],
  ["[data-kitze-dropdown], [data-kitze-popover]", (el) => initPopover(el)],
  ["[data-kitze-segmented-control]", (el) => initSegmentedControl(el)],
  ["[data-kitze-tabs]", (el) => initTabs(el)],
  ["[data-kitze-command]", (el) => initCommand(el)],
  ["[data-kitze-theme-switch]", (el) => initThemeSwitch(el)],
];

export function init(root = document) {
  if (!root || (root.nodeType !== 1 && root.nodeType !== 9 && root.nodeType !== 11)) return;
  for (const [sel, fn] of SELECTORS) {
    if (root.nodeType === 1 && root.matches(sel)) fn(root);
    root.querySelectorAll?.(sel).forEach(fn);
  }
}

function boot() {
  init(document);
  if (typeof MutationObserver !== "undefined" && document.documentElement) {
    const mo = new MutationObserver((mutations) => {
      for (const m of mutations) {
        for (const node of m.addedNodes) {
          if (node.nodeType === 1) init(node);
        }
      }
    });
    mo.observe(document.documentElement, { childList: true, subtree: true });
  }
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", boot, { once: true });
} else {
  boot();
}

/* ---------------------------------------------------------------------------
   10. Optional thin <kitze-*> Custom Element aliases
   --------------------------------------------------------------------------- */
const define = (tag, ctor) => {
  if (!customElements.get(tag)) customElements.define(tag, ctor);
};

define(
  "kitze-responsive-drawer",
  class extends HTMLElement {
    connectedCallback() {
      const dialog = this.querySelector("dialog");
      if (!dialog) return;
      if (this.hasAttribute("size") && !dialog.dataset.size) {
        dialog.dataset.size = this.getAttribute("size");
      }
      if (this.hasAttribute("data-force-mobile") && !dialog.dataset.forceMobile) {
        dialog.dataset.forceMobile = this.getAttribute("data-force-mobile");
      }
      initResponsiveDrawer(dialog, this);
    }
    open(opts) { getController(this)?.open(opts); }
    close() { getController(this)?.close(); }
    toggle(opts) { getController(this)?.toggle(opts); }
  }
);

define(
  "kitze-theme-switch",
  class extends HTMLElement {
    connectedCallback() {
      if (this._wired) return;
      this._wired = true;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.dataset.variant = this.getAttribute("variant") || "slider";
      this.appendChild(btn);
      initThemeSwitch(btn);
    }
  }
);

define(
  "kitze-segmented-control",
  class extends HTMLElement {
    connectedCallback() { initSegmentedControl(this); }
  }
);

define(
  "kitze-tabs",
  class extends HTMLElement {
    connectedCallback() { initTabs(this); }
  }
);

define(
  "kitze-popover",
  class extends HTMLElement {
    connectedCallback() { initPopover(this); }
  }
);

define(
  "kitze-dropdown",
  class extends HTMLElement {
    connectedCallback() { initPopover(this); }
  }
);

define(
  "kitze-command",
  class extends HTMLElement {
    connectedCallback() {
      const dialog = this.querySelector("dialog");
      if (dialog) initCommand(dialog, this);
    }
    open() { getController(this)?.open(); }
    close() { getController(this)?.close(); }
    toggle() { getController(this)?.toggle(); }
  }
);

window.kitzeUI = {
  init,
  toast: kitzeToast,
  setTheme,
  toggleTheme,
  open: openKitze,
  close: closeKitze,
  toggle: toggleKitze,
};
