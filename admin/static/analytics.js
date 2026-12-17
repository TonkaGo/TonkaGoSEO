(function () {
  "use strict";
  var API = "/admin/plugins/seo/analytics/api";
  var form = document.getElementById("seo-analytics");
  var notice = document.getElementById("notice");
  var csrf = "";

  function show(message, kind) {
    notice.textContent = message;
    notice.className = "plugin-notice is-" + kind;
    notice.hidden = false;
  }

  function clearErrors() {
    form.querySelectorAll("[data-error]").forEach(function (el) { el.textContent = ""; });
  }

  function fill(values) {
    Object.keys(values || {}).forEach(function (key) {
      var input = form.elements[key];
      if (input) input.value = values[key] || "";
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

  fetch("/admin/api/v1/auth/me", { credentials: "same-origin" })
    .then(function (r) { return r.json(); })
    .then(function (me) { csrf = (me && me.csrf_token) || ""; })
    .then(function () { return fetch(API, { credentials: "same-origin" }); })
    .then(json)
    .then(function (res) {
      if (res.ok) fill(res.body);
      else show(res.body.error || "Einstellungen konnten nicht geladen werden.", "error");
    })
    .catch(function () { show("Einstellungen konnten nicht geladen werden.", "error"); });

  form.addEventListener("submit", function (event) {
    event.preventDefault();
    clearErrors();
    fetch(API, {
      method: "PUT",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify(collect())
    }).then(json).then(function (res) {
      if (res.ok) {
        fill(res.body);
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
})();
