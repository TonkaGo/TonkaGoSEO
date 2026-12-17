(function () {
  "use strict";
  var API = "/admin/plugins/seo/analytics/api";
  var form = document.getElementById("seo-analytics");
  var notice = document.getElementById("notice");
  var siteSelect = document.getElementById("seo-site");
  var scopeHint = document.getElementById("seo-scope-hint");
  var resetButton = document.getElementById("seo-reset");
  var csrf = "";

  function show(message, kind) {
    notice.textContent = message;
    notice.className = "plugin-notice is-" + kind;
    notice.hidden = false;
  }

  function clearErrors() {
    form.querySelectorAll("[data-error]").forEach(function (el) { el.textContent = ""; });
  }

  function url() {
    return siteSelect.value ? API + "?site=" + encodeURIComponent(siteSelect.value) : API;
  }

  function fill(values) {
    Array.prototype.forEach.call(form.elements, function (el) {
      if (el.name) el.value = (values && values[el.name]) || "";
    });
  }

  function collect() {
    var out = {};
    Array.prototype.forEach.call(form.elements, function (el) {
      if (el.name) out[el.name] = el.value;
    });
    return out;
  }

  function json(response) {
    return response.json().catch(function () { return {}; }).then(function (body) {
      return { ok: response.ok, body: body };
    });
  }

  function render(body) {
    fill(body.settings);
    var isSite = !!siteSelect.value;
    resetButton.hidden = !(isSite && body.own);
    if (!isSite) {
      scopeHint.textContent = "Gilt für alle Sites, die keine eigenen Einstellungen haben.";
    } else if (body.own) {
      scopeHint.textContent = "Diese Site nutzt eigene Einstellungen. Sie ersetzen den Standard vollständig.";
    } else {
      scopeHint.textContent = "Diese Site nutzt den Standard. Speichern legt eigene Einstellungen für diese Site an.";
    }
  }

  function load() {
    clearErrors();
    return fetch(url(), { credentials: "same-origin" }).then(json).then(function (res) {
      if (res.ok) render(res.body);
      else show(res.body.error || "Einstellungen konnten nicht geladen werden.", "error");
    }).catch(function () { show("Einstellungen konnten nicht geladen werden.", "error"); });
  }

  function loadSites() {
    return fetch("/admin/api/v1/documents/sites", { credentials: "same-origin" })
      .then(function (r) { return r.ok ? r.json() : []; })
      .then(function (sites) {
        (sites || []).forEach(function (site) {
          if (!site || !site.key) return;
          var option = document.createElement("option");
          option.value = site.key;
          option.textContent = site.name || site.key;
          siteSelect.appendChild(option);
        });
      })
      .catch(function () { /* the default scope still works without the list */ });
  }

  fetch("/admin/api/v1/auth/me", { credentials: "same-origin" })
    .then(function (r) { return r.json(); })
    .then(function (me) { csrf = (me && me.csrf_token) || ""; })
    .then(loadSites)
    .then(load)
    .catch(function () { show("Einstellungen konnten nicht geladen werden.", "error"); });

  siteSelect.addEventListener("change", load);

  form.addEventListener("submit", function (event) {
    event.preventDefault();
    clearErrors();
    fetch(url(), {
      method: "PUT",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify(collect())
    }).then(json).then(function (res) {
      if (res.ok) {
        render(res.body);
        show("Gespeichert.", "info");
        return;
      }
      var errors = res.body.errors || {};
      Object.keys(errors).forEach(function (key) {
        var el = form.querySelector('[data-error="' + key + '"]');
        if (el) el.textContent = errors[key];
      });
      show(res.body.error || "Speichern fehlgeschlagen.", "error");
    }).catch(function () { show("Speichern fehlgeschlagen.", "error"); });
  });

  resetButton.addEventListener("click", function () {
    fetch(url(), {
      method: "DELETE",
      credentials: "same-origin",
      headers: { "X-CSRF-Token": csrf }
    }).then(json).then(function (res) {
      if (res.ok) {
        render(res.body);
        show("Auf Standard zurückgesetzt.", "info");
      } else {
        show(res.body.error || "Zurücksetzen fehlgeschlagen.", "error");
      }
    }).catch(function () { show("Zurücksetzen fehlgeschlagen.", "error"); });
  });
})();
