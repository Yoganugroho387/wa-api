// WA API - HTTP API WhatsApp berbasis whatsmeow.
// Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api

package server

import "embed"

// swaggerAssets menyimpan aset Swagger UI (swagger-ui-dist 5.36.0) agar halaman /docs
// tetap bisa dibuka tanpa koneksi internet / CDN.
//
//go:embed swaggerui/swagger-ui.css swaggerui/swagger-ui-bundle.js swaggerui/swagger-ui-standalone-preset.js
var swaggerAssets embed.FS

// docsHTML adalah halaman dokumentasi Swagger UI. Spec dimuat dari /openapi.json.
// Placeholder {{APP_NAME}}, {{APP_AUTHOR}}, {{WATERMARK}}, {{REPO_URL}} diganti saat serve.
const docsHTML = `<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{APP_NAME}} - Dokumentasi API (Swagger UI)</title>
<link rel="icon" href="data:,">
<link rel="stylesheet" href="/swagger-ui/swagger-ui.css">
<style>
  html { box-sizing: border-box; overflow-y: scroll; }
  *, *::before, *::after { box-sizing: inherit; }
  body { margin: 0; background: #fafafa; }
  .wa-header { background: #1e293b; color: #e2e8f0; padding: 16px 24px; }
  .wa-header .wa-title { font-size: 20px; font-weight: 700; }
  .wa-header .wa-title span { font-weight: 400; color: #94a3b8; font-size: 14px; }
  .wa-header .wa-sub { margin-top: 4px; font-size: 12px; color: #cbd5e1; }
  .wa-header a { color: #7dd3fc; text-decoration: none; }
  .wa-header a:hover { text-decoration: underline; }
  .wa-footer { max-width: 1460px; margin: 0 auto; padding: 16px 20px 36px; color: #64748b; font-size: 12px; }
  .wa-footer a { color: #0284c7; text-decoration: none; }
  .wa-footer a:hover { text-decoration: underline; }
  #swagger-ui { max-width: 1460px; margin: 0 auto; padding: 12px 20px 0; }
  .swagger-ui .topbar { display: none; }
</style>
</head>
<body>
<header class="wa-header">
  <div class="wa-title">{{APP_NAME}} <span>(whatsmeow)</span></div>
  <div class="wa-sub">Dokumentasi API interaktif dengan Swagger UI. Klik <b>Authorize</b> untuk mengisi API token, lalu <b>Try it out</b> untuk mencoba endpoint. &mdash; <a href="/dashboard">Buka dashboard</a></div>
  <div class="wa-sub">{{WATERMARK}} &mdash; dibuat oleh {{APP_AUTHOR}} &mdash; <a href="{{REPO_URL}}" target="_blank" rel="noopener">{{REPO_URL}}</a></div>
</header>

<div id="swagger-ui"></div>

<footer class="wa-footer">
  {{WATERMARK}} &mdash; dibuat oleh {{APP_AUTHOR}} dengan Go + whatsmeow &mdash; <a href="{{REPO_URL}}" target="_blank" rel="noopener">{{REPO_URL}}</a>
</footer>

<noscript>Halaman ini membutuhkan JavaScript untuk menampilkan Swagger UI. Spesifikasi mentah tersedia di <a href="/openapi.json">/openapi.json</a>.</noscript>

<script src="/swagger-ui/swagger-ui-bundle.js"></script>
<script src="/swagger-ui/swagger-ui-standalone-preset.js"></script>
<script>
window.onload = function () {
  window.ui = SwaggerUIBundle({
    url: "/openapi.json",
    dom_id: "#swagger-ui",
    deepLinking: true,
    docExpansion: "list",
    filter: true,
    persistAuthorization: true,
    tryItOutEnabled: true,
    validatorUrl: null,
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
    layout: "BaseLayout"
  });
};
</script>
</body>
</html>
`
