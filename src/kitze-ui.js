/**
 * ui.kitze — Zero-React Web Platform Runtime
 * Tailwind v4 + Basecoat UI + Native <dialog> + Popover API + Custom Elements.
 * Zero dependencies. No React, no Framer Motion, no Radix, no Vaul.
 */

const MOBILE_MQ = "(max-width: 767.98px)";

/* ---------------------------------------------------------------------------
   1. <kitze-responsive-drawer>
   Desktop (>= 768px): centered modal <dialog>
   Mobile  (<  768px): swipe-to-dismiss bottom sheet drawer
   Single semantic HTML markup block. Native top-layer focus trap & Escape.
   --------------------------------------------------------------------------- */
class KitzeResponsiveDrawer extends HTMLElement {
  connectedCallback() {
    if (this._init) return;
    this._init = true;

    const dialog = this.querySelector("dialog");
    if (!dialog) return;
    this._dialog = dialog;
    dialog.classList.add("kitze-responsive-drawer");
    if (this.hasAttribute("size")) {
      dialog.dataset.size = this.getAttribute("size");
    }

    const panel = dialog.querySelector(".kitze-drawer-panel");
    const body = dialog.querySelector(".kitze-drawer-body");
    this._panel = panel;

    // Backdrop click dismiss (click directly on <dialog>, outside panel)
    dialog.addEventListener("click", (e) => {
      if (e.target === dialog) this.close();
    });

    // Native Escape key interception for smooth animated exit
    dialog.addEventListener("cancel", (e) => {
      e.preventDefault();
      this.close();
    });

    // Declarative close buttons inside dialog
    dialog.addEventListener("click", (e) => {
      if (e.target.closest("[data-kitze-close]")) this.close();
    });

    // Mobile swipe-to-dismiss gesture controller (1:1 finger tracking + velocity)
    if (panel) {
      let dragging = false;
      let startY = 0;
      let currentY = 0;
      let startTime = 0;
      let pointerId = null;

      const isMobile = () => window.matchMedia(MOBILE_MQ).matches;

      const onPointerDown = (e) => {
        if (!isMobile() || e.button > 0) return;
        const onHandle = Boolean(
          e.target.closest(".kitze-drawer-handle-bar, .kitze-drawer-header")
        );
        const canDragBody = !body || body.scrollTop <= 0;
        if (!onHandle && !canDragBody) return;
        // Don't hijack interactive controls unless dragging the handle itself
        if (
          !onHandle &&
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

        // If user scrolls content downward inside body when not on handle, abort swipe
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
          this.close();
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

  open() {
    const dialog = this._dialog;
    if (!dialog || dialog.open) return;
    delete dialog.dataset.closing;
    dialog.style.setProperty("--drawer-swipe-y", "0px");
    dialog.style.setProperty("--drawer-swipe-progress", "0");
    dialog.showModal();
    this.dispatchEvent(new CustomEvent("kitze:open", { bubbles: true }));
  }

  close() {
    const dialog = this._dialog;
    if (!dialog || !dialog.open || dialog.dataset.closing !== undefined) return;
    dialog.dataset.closing = "";
    const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const finish = () => {
      if (dialog.open) dialog.close();
      delete dialog.dataset.closing;
      dialog.style.setProperty("--drawer-swipe-y", "0px");
      dialog.style.setProperty("--drawer-swipe-progress", "0");
      this.dispatchEvent(new CustomEvent("kitze:close", { bubbles: true }));
    };
    if (reduced) {
      finish();
    } else {
      window.setTimeout(finish, 260);
    }
  }

  toggle() {
    this._dialog?.open ? this.close() : this.open();
  }
}

/* ---------------------------------------------------------------------------
   2. <kitze-theme-switch> (Zero-Framer-Motion animated sun/moon toggle)
   --------------------------------------------------------------------------- */
class KitzeThemeSwitch extends HTMLElement {
  connectedCallback() {
    if (this._init) return;
    this._init = true;

    const variant = this.getAttribute("variant") || "slider";
    const btn = document.createElement("button");
    btn.type = "button";
    btn.setAttribute("aria-label", "Toggle color theme");

    if (variant === "minimal") {
      btn.className = "kitze-theme-minimal";
      btn.innerHTML = `
        <svg class="kitze-icon-sun" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/></svg>
        <svg class="kitze-icon-moon" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>
      `;
    } else {
      btn.className = "kitze-theme-slider";
      btn.innerHTML = `
        <span class="kitze-theme-stars" aria-hidden="true">
          <span style="left:10px;top:6px;width:2px;height:2px;animation-delay:0s"></span>
          <span style="left:5px;top:14px;width:1.5px;height:1.5px;animation-delay:0.3s"></span>
          <span style="left:13px;top:22px;width:2px;height:2px;animation-delay:0.6s"></span>
          <span style="left:19px;top:11px;width:1.5px;height:1.5px;animation-delay:0.9s"></span>
          <span style="left:24px;top:19px;width:2px;height:2px;animation-delay:1.2s"></span>
        </span>
        <span class="kitze-theme-knob">
          <svg class="kitze-icon-sun" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/></svg>
          <svg class="kitze-icon-moon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>
        </span>
      `;
    }

    const sync = () => {
      const dark = document.documentElement.classList.contains("dark");
      btn.setAttribute("aria-pressed", String(dark));
      btn.setAttribute(
        "aria-label",
        dark ? "Switch to light theme" : "Switch to dark theme"
      );
    };

    btn.addEventListener("click", () => {
      toggleTheme();
      sync();
    });

    window.addEventListener("kitze:theme-change", sync);
    this.appendChild(btn);
    sync();
  }
}

/* ---------------------------------------------------------------------------
   3. <kitze-segmented-control> (Gliding pill indicator + roving tabindex)
   --------------------------------------------------------------------------- */
class KitzeSegmentedControl extends HTMLElement {
  connectedCallback() {
    if (this._init) return;
    this._init = true;

    this.setAttribute("role", "tablist");
    const indicator = document.createElement("span");
    indicator.className = "kitze-seg-indicator";
    indicator.setAttribute("aria-hidden", "true");
    this.prepend(indicator);

    const tabs = () => Array.from(this.querySelectorAll('[role="tab"]'));

    const positionIndicator = (active) => {
      if (!active) return;
      this.style.setProperty("--seg-x", `${active.offsetLeft}px`);
      this.style.setProperty("--seg-w", `${active.offsetWidth}px`);
    };

    const select = (target, emit = true) => {
      tabs().forEach((tab) => {
        const isActive = tab === target;
        tab.setAttribute("aria-selected", String(isActive));
        tab.tabIndex = isActive ? 0 : -1;
      });
      positionIndicator(target);
      if (emit) {
        this.dispatchEvent(
          new CustomEvent("kitze:change", {
            bubbles: true,
            detail: { value: target.dataset.value ?? target.textContent.trim() },
          })
        );
      }
    };

    this.addEventListener("click", (e) => {
      const tab = e.target.closest('[role="tab"]');
      if (tab && !tab.disabled) select(tab);
    });

    this.addEventListener("keydown", (e) => {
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
    if (initial) {
      requestAnimationFrame(() => select(initial, false));
    }

    const ro = new ResizeObserver(() => {
      const active = tabs().find((t) => t.getAttribute("aria-selected") === "true");
      if (active) positionIndicator(active);
    });
    ro.observe(this);
  }
}

/* ---------------------------------------------------------------------------
   4. <kitze-tabs> (Accessible tablist + panels)
   --------------------------------------------------------------------------- */
class KitzeTabs extends HTMLElement {
  connectedCallback() {
    if (this._init) return;
    this._init = true;

    const tabs = () => Array.from(this.querySelectorAll('[role="tab"]'));
    const panels = () => Array.from(this.querySelectorAll('[role="tabpanel"]'));

    const activate = (tab) => {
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
    };

    this.addEventListener("click", (e) => {
      const tab = e.target.closest('[role="tab"]');
      if (tab) activate(tab);
    });

    this.addEventListener("keydown", (e) => {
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
    if (initial) activate(initial);
  }
}

/* ---------------------------------------------------------------------------
   5. <kitze-dropdown> & <kitze-popover> (Native Popover API + smart positioning
      + inline two-step Delete -> Sure? confirmation + Cmd-click bypass)
   --------------------------------------------------------------------------- */
function positionAnchoredPopover(trigger, surface, align = "start") {
  const rect = trigger.getBoundingClientRect();
  const sRect = surface.getBoundingClientRect();
  const pad = 8;
  let top = rect.bottom + 6;
  if (top + sRect.height > window.innerHeight - pad && rect.top - sRect.height - 6 > pad) {
    top = rect.top - sRect.height - 6;
  }
  let left = align === "end" ? rect.right - sRect.width : rect.left;
  left = Math.max(pad, Math.min(left, window.innerWidth - sRect.width - pad));
  surface.style.position = "fixed";
  surface.style.top = `${top}px`;
  surface.style.left = `${left}px`;
}

class KitzePopover extends HTMLElement {
  connectedCallback() {
    if (this._init) return;
    this._init = true;

    const trigger = this.querySelector("[data-popover-trigger]");
    const surface = this.querySelector("[popover]");
    if (!trigger || !surface) return;

    surface.classList.add("kitze-popover-surface");
    const align = this.getAttribute("align") || "start";

    const place = () => positionAnchoredPopover(trigger, surface, align);

    trigger.addEventListener("click", (e) => {
      e.stopPropagation();
      if (surface.matches(":popover-open")) {
        surface.hidePopover();
      } else {
        surface.showPopover();
        place();
      }
    });

    surface.addEventListener("toggle", (e) => {
      const open = e.newState === "open";
      trigger.setAttribute("aria-expanded", String(open));
      if (open) {
        place();
        const first = surface.querySelector('[role="menuitem"], button, a');
        first?.focus();
      } else {
        // Reset any inline two-step delete confirmations on close
        surface.querySelectorAll("[data-confirming='true']").forEach((el) => {
          delete el.dataset.confirming;
          if (el.dataset.originalLabel) el.textContent = el.dataset.originalLabel;
        });
      }
    });

    // Keyboard navigation for menus + inline Delete -> Sure? confirmation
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
      const item = e.target.closest("[data-confirm-inline]");
      if (item) {
        // Cmd/Ctrl+click bypasses inline confirmation (Kitze UI signature!)
        const bypass = e.metaKey || e.ctrlKey;
        if (!bypass && item.dataset.confirming !== "true") {
          e.preventDefault();
          e.stopPropagation();
          item.dataset.originalLabel = item.textContent;
          item.dataset.confirming = "true";
          item.textContent = item.dataset.confirmLabel || "Sure? Click again";
          return;
        }
        delete item.dataset.confirming;
        if (item.dataset.originalLabel) item.textContent = item.dataset.originalLabel;
        item.dispatchEvent(new CustomEvent("kitze:confirmed-delete", { bubbles: true }));
        surface.hidePopover();
        return;
      }
      if (e.target.closest('[role="menuitem"]')) {
        surface.hidePopover();
      }
    });
  }
}

/* ---------------------------------------------------------------------------
   6. <kitze-command> (Spotlight / Cmd+K Command Palette via native <dialog>)
   --------------------------------------------------------------------------- */
class KitzeCommand extends HTMLElement {
  connectedCallback() {
    if (this._init) return;
    this._init = true;

    const dialog = this.querySelector("dialog");
    const input = this.querySelector("input");
    const items = () => Array.from(this.querySelectorAll(".kitze-command-item"));
    const emptyEl = this.querySelector("[data-command-empty]");
    if (!dialog || !input) return;

    dialog.classList.add("kitze-command-dialog");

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
      if (emptyEl) emptyEl.hidden = shown > 0;
      setActive(0);
    };

    input.addEventListener("input", filter);

    input.addEventListener("keydown", (e) => {
      const list = visibleItems();
      if (!list.length) return;
      const cur = Math.max(0, list.findIndex((el) => el.getAttribute("aria-selected") === "true"));
      if (e.key === "ArrowDown") {
        e.preventDefault();
        setActive((cur + 1) % list.length);
      } else if (e.key === "ArrowUp") {
        e.preventDefault();
        setActive((cur - 1 + list.length) % list.length);
      } else if (e.key === "Enter") {
        e.preventDefault();
        list[cur]?.click();
        dialog.close();
      }
    });

    dialog.addEventListener("click", (e) => {
      if (e.target === dialog) dialog.close();
      if (e.target.closest(".kitze-command-item")) dialog.close();
    });

    if (this.hasAttribute("shortcut")) {
      window.addEventListener("keydown", (e) => {
        if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
          e.preventDefault();
          dialog.open ? dialog.close() : this.open();
        }
      });
    }

    this._open = () => {
      input.value = "";
      filter();
      dialog.showModal();
      input.focus();
    };
  }

  open() {
    this._open?.();
  }
}

/* ---------------------------------------------------------------------------
   7. Imperative Toast API (kitzeToast)
   --------------------------------------------------------------------------- */
function ensureToaster() {
  let el = document.querySelector(".kitze-toaster");
  if (!el) {
    el = document.createElement("div");
    el.className = "kitze-toaster";
    el.setAttribute("role", "region");
    el.setAttribute("aria-label", "Notifications");
    document.body.appendChild(el);
  }
  return el;
}

export function kitzeToast({
  title,
  description = "",
  variant = "default",
  duration = 3800,
} = {}) {
  const host = ensureToaster();
  const item = document.createElement("div");
  item.className = "kitze-toast";
  item.dataset.variant = variant;
  item.setAttribute("role", "status");
  item.setAttribute("aria-live", "polite");

  const copy = document.createElement("div");
  const h = document.createElement("div");
  h.style.fontWeight = "600";
  h.textContent = title || "";
  copy.appendChild(h);
  if (description) {
    const p = document.createElement("div");
    p.style.fontSize = "0.8125rem";
    p.style.opacity = "0.75";
    p.style.marginTop = "2px";
    p.textContent = description;
    copy.appendChild(p);
  }

  const closeBtn = document.createElement("button");
  closeBtn.type = "button";
  closeBtn.setAttribute("aria-label", "Dismiss notification");
  closeBtn.style.cssText =
    "border:0;background:transparent;color:inherit;opacity:0.6;cursor:pointer;padding:2px;font-size:16px;line-height:1;";
  closeBtn.textContent = "×";

  const dismiss = () => {
    if (item.dataset.leaving) return;
    item.dataset.leaving = "true";
    window.setTimeout(() => item.remove(), 220);
  };

  closeBtn.addEventListener("click", dismiss);
  item.append(copy, closeBtn);
  host.appendChild(item);

  if (duration > 0) {
    let timer = window.setTimeout(dismiss, duration);
    item.addEventListener("mouseenter", () => window.clearTimeout(timer));
    item.addEventListener("mouseleave", () => {
      timer = window.setTimeout(dismiss, 1600);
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

// Declarative triggers: <button data-kitze-open="my-drawer">
document.addEventListener("click", (e) => {
  const trigger = e.target.closest("[data-kitze-open]");
  if (!trigger) return;
  const target = document.getElementById(trigger.dataset.kitzeOpen);
  if (target && typeof target.open === "function") {
    target.open();
  } else if (target && target.tagName === "DIALOG") {
    target.showModal();
  }
});

// Register Custom Elements safely
if (!customElements.get("kitze-responsive-drawer")) {
  customElements.define("kitze-responsive-drawer", KitzeResponsiveDrawer);
}
if (!customElements.get("kitze-theme-switch")) {
  customElements.define("kitze-theme-switch", KitzeThemeSwitch);
}
if (!customElements.get("kitze-segmented-control")) {
  customElements.define("kitze-segmented-control", KitzeSegmentedControl);
}
if (!customElements.get("kitze-tabs")) {
  customElements.define("kitze-tabs", KitzeTabs);
}
if (!customElements.get("kitze-popover")) {
  customElements.define("kitze-popover", KitzePopover);
}
if (!customElements.get("kitze-dropdown")) {
  customElements.define("kitze-dropdown", class extends KitzePopover {});
}
if (!customElements.get("kitze-command")) {
  customElements.define("kitze-command", KitzeCommand);
}

window.kitzeUI = {
  toast: kitzeToast,
  setTheme,
  toggleTheme,
  open(id) {
    document.getElementById(id)?.open?.();
  },
  close(id) {
    document.getElementById(id)?.close?.();
  },
};
