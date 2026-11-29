package main

// ── HTML ──────────────────────────────────────────────────────────────────────

const settingsHTML = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>SnapFlow Settings</title>
<style>
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:"Segoe UI",system-ui,sans-serif;font-size:13px;
     background:#f0f0f0;color:#1c1c1e;height:100vh;display:flex;flex-direction:column}
.toolbar{background:#ececec;border-bottom:1px solid #c8c8c8;padding:10px 0 0;
         display:flex;flex-direction:column;align-items:stretch}
.toolbar-inner{display:flex;justify-content:space-between;align-items:flex-end;padding:0 14px}
.toolbar-tabs{display:flex}
.tab-btn{border:none;background:transparent;padding:6px 0 8px;width:90px;font-size:11px;
         color:#555;cursor:pointer;outline:none;font-family:inherit;
         display:flex;flex-direction:column;align-items:center;gap:3px;
         border-bottom:2.5px solid transparent;transition:color .15s}
.tab-btn.active{color:#1a1a1a;border-bottom-color:#1a1a1a}
.tab-btn svg{opacity:.55}.tab-btn.active svg{opacity:1}
.lang-group{display:flex;gap:3px;padding-bottom:8px}
.lang-btn{border:1px solid #c8c8c8;background:white;padding:2px 10px;font-size:11px;
          font-family:inherit;cursor:pointer;border-radius:4px;color:#666;outline:none}
.lang-btn.active{background:#1a1a1a;color:white;border-color:#1a1a1a}
.page{display:none;flex:1;overflow:hidden;flex-direction:column;background:white}
.page.active{display:flex}
/* Shortcuts */
.list-wrap{flex:1;overflow-y:auto}
.sec-hdr{padding:5px 12px 3px;font-size:10px;font-weight:700;color:#888;
         text-transform:uppercase;letter-spacing:.6px;background:#f5f5f5;
         border-bottom:1px solid #e8e8e8;position:sticky;top:0;z-index:1}
.sc-row{display:flex;align-items:center;padding:0 12px;height:32px;
        border-bottom:1px solid #f0f0f0;gap:8px}
.sc-row:hover{background:#f8f9ff}
.sc-diagram{flex-shrink:0;width:36px;height:24px;display:flex;align-items:center}
.sc-name{flex:1;font-size:12.5px}
.chip{min-width:126px;height:22px;display:flex;align-items:center;justify-content:center;
      border-radius:5px;font-size:11.5px;padding:0 9px;cursor:pointer;user-select:none;
      font-family:Consolas,monospace;transition:all .12s}
.chip.on{background:#eef2ff;border:1px solid #c7d2fe;color:#3730a3}
.chip.on:hover{background:#e0e7ff}
.chip.off{background:#f4f4f5;border:1px solid #e0e0e0;color:#aaa;font-family:inherit;font-size:12px}
.chip.rec{background:#fffbeb;border:1.5px solid #f59e0b;color:#92400e;
          animation:blink .9s step-end infinite}
@keyframes blink{50%{border-color:transparent}}
.chip.changed{background:#ecfdf5;border:1px solid #a7f3d0;color:#065f46}
.sc-reset{width:22px;height:22px;border:none;background:transparent;color:#999;cursor:pointer;
          border-radius:4px;font-size:13px;visibility:hidden;flex-shrink:0}
.sc-row:hover .sc-reset.show{visibility:visible}
.sc-reset:hover{background:#eee;color:#333}
.sc-hint{padding:7px 14px;font-size:11.5px;color:#555;background:#fafafa;border-bottom:1px solid #e8e8e8;
         display:flex;align-items:center;gap:8px}
.sc-hint b{font-weight:600;color:#333}
.sc-search{margin-left:auto;height:24px;width:180px;border:1px solid #d0d0d0;border-radius:5px;
           padding:0 8px;font-size:12px;font-family:inherit;outline:none}
.sc-search:focus{border-color:#0078d4;box-shadow:0 0 0 2px rgba(0,120,212,.15)}
.toast{position:fixed;left:50%;bottom:60px;transform:translateX(-50%) translateY(10px);opacity:0;
       background:#1f2937;color:white;padding:7px 14px;border-radius:6px;font-size:12px;
       transition:all .2s;pointer-events:none;z-index:10;max-width:80%;text-align:center}
.toast.show{opacity:1;transform:translateX(-50%) translateY(0)}
.switch{position:relative;width:34px;height:18px;flex-shrink:0}
.switch input{opacity:0;width:0;height:0}
.switch span{position:absolute;inset:0;background:#c8c8c8;border-radius:9px;transition:.15s;cursor:pointer}
.switch span::before{content:'';position:absolute;width:14px;height:14px;left:2px;top:2px;
                     background:white;border-radius:50%;transition:.15s}
.switch input:checked+span{background:#0078d4}
.switch input:checked+span::before{transform:translateX(16px)}
/* Snap Areas */
.snap-page{flex:1;overflow-y:auto;background:#f5f5f5;padding:12px 16px}
.winsnap-row{margin-bottom:12px;padding:9px 14px;background:white;border:1px solid #e0e0e0;
             border-radius:8px;display:flex;align-items:center;gap:10px}
.winsnap-lbl{flex:1}
.winsnap-lbl-main{font-size:13px;color:#1a1a1a;font-weight:600}
.winsnap-lbl-sub{font-size:11px;color:#888;margin-top:1px}
.snap-opts{display:flex;flex-wrap:wrap;gap:8px 28px;margin-bottom:12px}
.snap-opts label{display:flex;align-items:center;gap:6px;font-size:12.5px;cursor:pointer}
.snap-opts input[type=checkbox]{width:14px;height:14px;accent-color:#0078d4}
.thirds-info{display:none;margin-bottom:12px;padding:10px 14px;
             background:#eff6ff;border:1px solid #bfdbfe;border-radius:8px;font-size:12px;color:#1e40af}
.thirds-info-title{font-weight:700;margin-bottom:6px}
.thirds-info-body{display:flex;gap:12px;align-items:center}
.thirds-info-text{line-height:1.6}
/* Zone grid */
.snap-grid{display:grid;grid-template-columns:1fr 2fr 1fr;gap:7px;
           max-width:570px;margin:0 auto}
.zone-cell{background:white;border:1px solid #ddd;border-radius:7px;
           padding:5px 6px 6px;display:flex;flex-direction:column;align-items:center;gap:3px}
.zone-cell-lbl{font-size:9px;font-weight:700;color:#999;text-transform:uppercase;
               letter-spacing:.4px;align-self:flex-start}
.zone-cell-diag{display:flex;align-items:center;justify-content:center}
.zone-sel{background:white;border:1px solid #c8c8c8;border-radius:5px;
          padding:2px 4px;font-size:10.5px;font-family:inherit;color:#1a1a1a;
          cursor:pointer;outline:none;width:100%;appearance:auto;height:26px}
.zone-sel:focus{border-color:#0078d4;box-shadow:0 0 0 2px rgba(0,120,212,.2)}
.screen-cell{background:linear-gradient(135deg,#1a1a2e 0%,#16213e 50%,#0f3460 100%);
             border-radius:8px;border:2px solid #555;display:flex;align-items:center;
             justify-content:center;position:relative;overflow:hidden;min-height:110px}
.screen-cell::before{content:'';position:absolute;inset:0;
  background:radial-gradient(ellipse at 30% 40%,rgba(0,120,212,.3) 0%,transparent 60%)}
.screen-icon{color:rgba(255,255,255,.4);font-size:26px;z-index:1}
/* General */
.gen-wrap{flex:1;overflow-y:auto;padding:16px 20px;background:#f5f5f5}
.gen-card{background:white;border-radius:10px;border:1px solid #e0e0e0;margin-bottom:14px;overflow:hidden}
.gen-card-title{padding:10px 16px;font-size:11px;font-weight:700;color:#666;
                text-transform:uppercase;letter-spacing:.5px;
                border-bottom:1px solid #f0f0f0;background:#fafafa}
.gen-row{display:flex;align-items:center;padding:9px 16px;gap:10px;border-bottom:1px solid #f8f8f8}
.gen-row:last-child{border-bottom:none}
.gen-lbl{flex:1}
.gen-lbl-main{font-size:13px;color:#1a1a1a}
.gen-lbl-sub{font-size:11px;color:#888;margin-top:1px}
.num-in{width:68px;height:26px;border:1px solid #c8c8c8;border-radius:6px;padding:0 8px;
        font-size:13px;font-family:inherit;text-align:center;background:#fafafa;outline:none}
.num-in:focus{border-color:#0078d4;background:white;box-shadow:0 0 0 2px rgba(0,120,212,.15)}
.gen-sfx{font-size:11.5px;color:#888;min-width:20px}
/* Footer */
.footer{display:flex;align-items:center;padding:9px 14px;
        background:#ececec;border-top:1px solid #c8c8c8;gap:8px}
.fl{flex:1;display:flex;gap:8px}
.btn{height:26px;padding:0 13px;border-radius:5px;font-size:12px;font-family:inherit;
     cursor:pointer;border:1px solid #bbb;background:white;color:#333;outline:none}
.btn:hover{background:#e8e8e8}
.btn.ok{background:#0078d4;color:white;border-color:#006abc}
.btn.ok:hover{background:#006abc}
.saved{font-size:11.5px;color:#107c10;font-weight:500;opacity:0;transition:opacity .3s}
.saved.show{opacity:1}
</style></head>
<body>
<div class="toolbar">
  <div class="toolbar-inner">
    <div class="toolbar-tabs">
      <button class="tab-btn active" id="btn-shortcuts" onclick="showTab('shortcuts',this)">
        <svg width="22" height="22" viewBox="0 0 22 22" fill="none">
          <rect x="2" y="5" width="18" height="12" rx="2" stroke="currentColor" stroke-width="1.5" fill="none"/>
          <text x="11" y="14" text-anchor="middle" font-size="6" fill="currentColor">KB</text>
        </svg>
        <span data-i18n="tabShortcuts">Shortcuts</span>
      </button>
      <button class="tab-btn" id="btn-snapAreas" onclick="showTab('snapAreas',this)">
        <svg width="22" height="22" viewBox="0 0 22 22" fill="none">
          <rect x="2" y="2" width="8" height="8" rx="1.5" stroke="currentColor" stroke-width="1.5" fill="none"/>
          <rect x="12" y="2" width="8" height="8" rx="1.5" stroke="currentColor" stroke-width="1.5" fill="none"/>
          <rect x="2" y="12" width="8" height="8" rx="1.5" stroke="currentColor" stroke-width="1.5" fill="none"/>
          <rect x="12" y="12" width="8" height="8" rx="1.5" stroke="currentColor" stroke-width="1.5" fill="none"/>
        </svg>
        <span data-i18n="tabSnapAreas">Snap Areas</span>
      </button>
      <button class="tab-btn" id="btn-general" onclick="showTab('general',this)">
        <svg width="22" height="22" viewBox="0 0 22 22" fill="none">
          <circle cx="11" cy="11" r="3" stroke="currentColor" stroke-width="1.5" fill="none"/>
          <path d="M11 2v2M11 18v2M2 11h2M18 11h2M4.9 4.9l1.4 1.4M15.7 15.7l1.4 1.4M4.9 17.1l1.4-1.4M15.7 6.3l1.4-1.4"
                stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>
        </svg>
        <span data-i18n="tabGeneral">General</span>
      </button>
      <button class="tab-btn" id="btn-about" onclick="showTab('about',this)">
        <svg width="22" height="22" viewBox="0 0 22 22" fill="none">
          <circle cx="11" cy="11" r="9" stroke="currentColor" stroke-width="1.5" fill="none"/>
          <line x1="11" y1="10" x2="11" y2="15" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>
          <circle cx="11" cy="7.5" r="0.9" fill="currentColor"/>
        </svg>
        <span data-i18n="tabAbout">About</span>
      </button>
    </div>
    <div class="lang-group">
      <button class="lang-btn active" data-lang="en" onclick="setLang('en',true)">EN</button>
      <button class="lang-btn" data-lang="es" onclick="setLang('es',true)">ES</button>
    </div>
  </div>
</div>

<div id="page-shortcuts" class="page active">
  <div class="sc-hint">
    <span data-i18n="scHint">Click a shortcut to change it. <b>Backspace</b> clears it, <b>Esc</b> cancels.</span>
    <input class="sc-search" id="scSearch" type="search" oninput="filterShortcuts(this.value)">
  </div>
  <div class="list-wrap"><div id="scList"></div></div>
</div>
<div class="toast" id="toast"></div>

<div id="page-snapAreas" class="page">
  <div class="snap-page">
    <div class="winsnap-row">
      <div class="winsnap-lbl">
        <div class="winsnap-lbl-main" data-i18n="winSnapTitle">Windows Snap (AeroSnap)</div>
        <div class="winsnap-lbl-sub" data-i18n="winSnapSub">Disable to prevent Windows from intercepting drag-to-edge gestures</div>
      </div>
      <label style="display:flex;align-items:center;gap:6px;font-size:12px;cursor:pointer">
        <input type="checkbox" id="winSnapEnabled" style="width:14px;height:14px;accent-color:#0078d4"
               onchange="setWinSnap(this)">
        <span data-i18n="winSnapEnabled">Enabled</span>
      </label>
    </div>
    <div class="snap-opts">
      <label><input type="checkbox" id="snapByDragging"> <span data-i18n="cbSnap">Snap windows by dragging</span></label>
      <label><input type="checkbox" id="restoreSize"> <span data-i18n="cbRestore">Restore window size when unsnapped</span></label>
      <label><input type="checkbox" id="animateFootprint"> <span data-i18n="cbAnimate">Animate footprint</span></label>
      <label><input type="checkbox" id="animateWindows"> <span data-i18n="cbAnimWin">Animate window movement</span></label>
      <label><input type="checkbox" id="squareCorners"> <span data-i18n="cbSquare">Square corners and no border on snapped windows</span></label>
    </div>
    <div class="thirds-info" id="thirdsInfo">
      <div class="thirds-info-title" data-i18n="thirdsTitle">Bottom edge — Compound Thirds</div>
      <div class="thirds-info-body">
        <svg width="114" height="44" viewBox="0 0 114 44" style="flex-shrink:0">
          <rect x="2" y="2" width="110" height="40" rx="3" fill="#dbeafe" stroke="#93c5fd" stroke-width="1.2"/>
          <line x1="38.7" y1="2" x2="38.7" y2="42" stroke="#93c5fd" stroke-width="0.8" stroke-dasharray="2,2"/>
          <line x1="75.3" y1="2" x2="75.3" y2="42" stroke="#93c5fd" stroke-width="0.8" stroke-dasharray="2,2"/>
          <rect x="2" y="30" width="110" height="12" fill="#93c5fd" opacity="0.5" rx="0"/>
          <rect x="3" y="31" width="34.7" height="10" fill="#3b82f6" opacity="0.5" rx="1"/>
          <rect x="40.7" y="31" width="33.6" height="10" fill="#1d4ed8" opacity="0.85" rx="1"/>
          <rect x="76.3" y="31" width="34.7" height="10" fill="#3b82f6" opacity="0.5" rx="1"/>
          <text x="20" y="22" text-anchor="middle" font-size="9" fill="#1d4ed8">1/3</text>
          <text x="57" y="22" text-anchor="middle" font-size="9" fill="#1d4ed8">1/3</text>
          <text x="94" y="22" text-anchor="middle" font-size="9" fill="#1d4ed8">1/3</text>
        </svg>
        <div class="thirds-info-text">
          <div data-i18n="thirdsP">Drag a window to the bottom edge and release:</div>
          <div>• <span data-i18n="thirdsL1">In the <b>first third</b> → snaps to left 1/3</span></div>
          <div>• <span data-i18n="thirdsL2"><b>Drag across two thirds</b> → snaps to 2/3</span></div>
          <div>• <span data-i18n="thirdsL3"><b>All three thirds</b> → maximizes</span></div>
        </div>
      </div>
    </div>
    <div class="snap-grid" id="snapGrid"></div>
  </div>
</div>

<div id="page-general" class="page">
  <div class="gen-wrap" id="genWrap"></div>
</div>

<div id="page-about" class="page">
  <div style="flex:1;display:flex;flex-direction:column;align-items:center;justify-content:center;
              gap:20px;padding:32px;background:#f5f5f5">
    <!-- Logo + name -->
    <div style="display:flex;flex-direction:column;align-items:center;gap:10px">
      <svg width="64" height="64" viewBox="0 0 64 64">
        <rect width="64" height="64" rx="14" fill="url(#g)"/>
        <defs>
          <linearGradient id="g" x1="0" y1="0" x2="0" y2="64" gradientUnits="userSpaceOnUse">
            <stop offset="0" stop-color="#0078D4"/>
            <stop offset="1" stop-color="#004E8C"/>
          </linearGradient>
        </defs>
        <!-- left panel (snapped window) -->
        <rect x="9" y="9" width="27" height="46" rx="4" fill="white"/>
        <!-- top-right panel -->
        <rect x="40" y="9" width="15" height="21" rx="3" fill="white" opacity=".65"/>
        <!-- bottom-right panel -->
        <rect x="40" y="34" width="15" height="21" rx="3" fill="white" opacity=".65"/>
      </svg>
      <div style="font-size:22px;font-weight:700;color:#1a1a1a">SnapFlow</div>
      <div style="font-size:13px;color:#666" data-i18n="aboutSub">Window Manager for Windows</div>
    </div>

    <!-- Version card -->
    <div style="background:white;border:1px solid #e0e0e0;border-radius:10px;
                padding:16px 28px;text-align:center;min-width:240px">
      <div style="font-size:11px;font-weight:700;color:#888;text-transform:uppercase;
                  letter-spacing:.5px;margin-bottom:6px" data-i18n="aboutInstalled">Installed version</div>
      <div id="versionBadge" style="font-size:24px;font-weight:700;color:#0078d4;
                                    font-family:Consolas,monospace">
        v<span id="versionNum">—</span>
      </div>
      <div id="updateStatus" style="margin-top:6px;font-size:12px;color:#888"></div>
    </div>

    <!-- Check updates button -->
    <button id="checkUpdBtn" class="btn"
            style="padding:0 24px;height:32px;font-size:13px;font-weight:500"
            onclick="runCheckUpdates()">
      <span data-i18n="aboutCheckBtn">Check for updates</span>
    </button>

    <!-- GitHub link -->
    <a href="#" onclick="goOpenRepo(); return false;"
       style="font-size:12px;color:#0078d4;text-decoration:none">
      github.com/Alexaalex93/SnapFlow
    </a>
  </div>
</div>

<div class="footer">
  <div class="fl">
    <button class="btn" onclick="resetDefaults()"><span data-i18n="btnReset">Reset defaults</span></button>
    <button class="btn" onclick="goOpenConfigFile()"><span data-i18n="btnConfig">Open config file</span></button>
  </div>
  <span class="saved" id="savedMsg"><span data-i18n="saved">Saved ✓</span></span>
  <button class="btn" onclick="goClose()"><span data-i18n="btnCancel">Cancel</span></button>
  <button class="btn ok" onclick="save()"><span data-i18n="btnSave">Save</span></button>
</div>

<script>
// ── i18n ──────────────────────────────────────────────────────────────────────
const LANGS = {
  en:{
    tabShortcuts:'Shortcuts',tabSnapAreas:'Snap Areas',tabGeneral:'General',tabAbout:'About',
    aboutSub:'Window Manager for Windows',aboutInstalled:'Installed version',
    aboutCheckBtn:'Check for updates',aboutChecking:'Checking…',
    aboutUpToDate:'You are up to date',aboutNewVer:'New version available',
    winSnapTitle:'Windows Snap (AeroSnap)',
    winSnapSub:'Disable to prevent Windows from intercepting drag-to-edge gestures',
    winSnapEnabled:'Enabled',
    cbSnap:'Snap windows by dragging',cbRestore:'Restore window size when unsnapped',cbAnimate:'Animate footprint',cbSquare:'Square corners and no border on snapped windows',cbAnimWin:'Animate window movement',
    zTL:'Top-Left',zT:'Top',zTR:'Top-Right',zL:'Left',zR:'Right',zBL:'Bot-Left',zB:'Bottom',zBR:'Bot-Right',
    thirdsTitle:'Bottom edge — Compound Thirds',
    thirdsP:'Drag a window to the bottom edge and release:',
    thirdsL1:'In the <b>first third</b> → snaps to left 1/3',
    thirdsL2:'<b>Drag across two thirds</b> → snaps to 2/3',
    thirdsL3:'<b>All three thirds</b> → maximizes',
    gSnapZones:'Snap Zones',gEdge:'Edge threshold',gEdgeSub:'How close the cursor must get to the screen edge to trigger snap (px). Lower = must push harder to the edge.',
    gCorner:'Corner hot zone',gCornerSub:'Size of corner snap squares',
    gShort:'Short edge zone',gShortSub:'Top/bottom band height on left/right edges',
    gGap:'Gap Between Windows',gGapSize:'Gap size',gGapSizeSub:'Space inserted between snapped windows',
    gAlmost:'Almost Maximize',gW:'Width',gH:'Height',
    gResize:'Resize Step',gStep:'Step size (Larger / Smaller actions)',
    gStartup:'Startup',gAutorun:'Launch at login',gAutorunSub:'Start SnapFlow automatically when you log in to Windows',
    gKeyboard:'Keyboard',gCycle:'Cycle sizes',gCycleSub:'Pressing Left/Right Half again cycles ½ → ⅔ → ⅓',
    gAppearance:'Snap preview',gOpacity:'Preview opacity',gOpacitySub:'How solid the blue preview looks while dragging',
    scHint:'Click a shortcut to change it. <b>Backspace</b> clears it, <b>Esc</b> cancels.',
    scSearch:'Search…',recPress:'Press keys…',recNeedMod:'Use at least Ctrl, Alt or Win (or an F-key)',
    recMoved:'Removed from “%s” (it had the same shortcut)',scResetOne:'Back to default',
    btnReset:'Reset defaults',btnConfig:'Open config file',btnCancel:'Cancel',btnSave:'Save',saved:'Saved ✓',
  },
  es:{
    tabShortcuts:'Atajos',tabSnapAreas:'Zonas',tabGeneral:'General',tabAbout:'Acerca de',
    aboutSub:'Administrador de ventanas para Windows',aboutInstalled:'Versión instalada',
    aboutCheckBtn:'Buscar actualizaciones',aboutChecking:'Comprobando…',
    aboutUpToDate:'Estás al día',aboutNewVer:'Nueva versión disponible',
    winSnapTitle:'Windows Snap (AeroSnap)',
    winSnapSub:'Desactivar para evitar que Windows intercepte gestos de arrastre al borde',
    winSnapEnabled:'Activado',
    cbSnap:'Ajustar ventanas arrastrando',cbRestore:'Restaurar tamaño al desanclar',cbAnimate:'Animar huella',cbSquare:'Esquinas cuadradas y sin borde en ventanas ajustadas',cbAnimWin:'Animar el movimiento de las ventanas',
    zTL:'Sup-Izq',zT:'Arriba',zTR:'Sup-Der',zL:'Izquierda',zR:'Derecha',zBL:'Inf-Izq',zB:'Abajo',zBR:'Inf-Der',
    thirdsTitle:'Borde inferior — Tercios compuestos',
    thirdsP:'Arrastra una ventana al borde inferior y suéltala:',
    thirdsL1:'En el <b>primer tercio</b> → ocupa 1/3 izquierdo',
    thirdsL2:'<b>Arrastra entre dos tercios</b> → ocupa 2/3',
    thirdsL3:'<b>Los tres tercios</b> → maximiza',
    gSnapZones:'Zonas de ajuste',gEdge:'Umbral de borde',gEdgeSub:'Qué cerca debe llegar el cursor al borde para activar el ajuste (px). Menor = hay que empujar más hasta el borde.',
    gCorner:'Zona de esquina',gCornerSub:'Tamaño de los cuadrados de esquina',
    gShort:'Zona de borde corto',gShortSub:'Altura de la banda superior/inferior en bordes izq/der',
    gGap:'Espacio entre ventanas',gGapSize:'Tamaño del espacio',gGapSizeSub:'Espacio entre ventanas ajustadas',
    gAlmost:'Casi maximizar',gW:'Ancho',gH:'Alto',
    gResize:'Paso de redimensión',gStep:'Tamaño de paso (Ampliar / Reducir)',
    gStartup:'Inicio',gAutorun:'Iniciar al iniciar sesión',gAutorunSub:'Ejecutar SnapFlow automáticamente al iniciar sesión en Windows',
    gKeyboard:'Teclado',gCycle:'Alternar tamaños',gCycleSub:'Pulsar otra vez Mitad izq./der. alterna ½ → ⅔ → ⅓',
    gAppearance:'Vista previa',gOpacity:'Opacidad de la vista previa',gOpacitySub:'Lo sólida que se ve la vista previa azul al arrastrar',
    scHint:'Haz clic en un atajo para cambiarlo. <b>Retroceso</b> lo borra, <b>Esc</b> cancela.',
    scSearch:'Buscar…',recPress:'Pulsa las teclas…',recNeedMod:'Usa al menos Ctrl, Alt o Win (o una tecla F)',
    recMoved:'Quitado de «%s» (tenía el mismo atajo)',scResetOne:'Volver al predeterminado',
    btnReset:'Restaurar valores',btnConfig:'Abrir configuración',btnCancel:'Cancelar',btnSave:'Guardar',saved:'Guardado ✓',
  },
};
let curLang = 'en';
function T(k){ return LANGS[curLang][k] || LANGS.en[k] || k; }

function setLang(l, persist){
  curLang = l;
  document.documentElement.lang = l;
  document.querySelectorAll('[data-i18n]').forEach(el => { el.innerHTML = T(el.dataset.i18n); });
  document.querySelectorAll('.lang-btn').forEach(b => b.classList.toggle('active', b.dataset.lang === l));
  const s=document.getElementById('scSearch'); if(s) s.placeholder=T('scSearch');
  readGeneral();
  buildGeneral();
  if(persist && window.goSetLanguage) goSetLanguage(l);
}
function toast(msg){
  const t=document.getElementById('toast');
  t.textContent=msg;t.classList.add('show');
  clearTimeout(t._h);t._h=setTimeout(()=>t.classList.remove('show'),2600);
}

// ── Tab switching ─────────────────────────────────────────────────────────────
function showTab(id, btn) {
  document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
  document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
  document.getElementById('page-' + id).classList.add('active');
  btn.classList.add('active');
}

// ── Action diagrams ───────────────────────────────────────────────────────────
const ACT = {
  0:[0,0,.5,1],1:[.5,0,.5,1],10:[0,.5,1,.5],11:[0,0,1,.5],30:[.25,0,.5,1],
  13:[0,.5,.5,.5],14:[.5,.5,.5,.5],15:[0,0,.5,.5],16:[.5,0,.5,.5],
  20:[0,0,.333,1],21:[0,0,.667,1],22:[.333,0,.333,1],23:[.333,0,.667,1],
  24:[.667,0,.333,1],84:[.167,0,.667,1],
  87:[0,0,1,.333],88:[0,.333,1,.333],89:[0,.667,1,.333],
  90:[0,0,1,.667],91:[0,.333,1,.667],
  31:[0,0,.25,1],32:[.25,0,.25,1],33:[.5,0,.25,1],34:[.75,0,.25,1],
  35:[0,0,.75,1],85:[.125,0,.75,1],36:[.25,0,.75,1],
  37:[0,0,.333,.5],38:[.333,0,.333,.5],39:[.667,0,.333,.5],
  40:[0,.5,.333,.5],41:[.333,.5,.333,.5],42:[.667,.5,.333,.5],
  58:[0,0,.25,.5],59:[.25,0,.25,.5],60:[.5,0,.25,.5],61:[.75,0,.25,.5],
  62:[0,.5,.25,.5],63:[.25,.5,.25,.5],64:[.5,.5,.25,.5],65:[.75,.5,.25,.5],
  45:[0,0,.333,.333],46:[.333,0,.333,.333],47:[.667,0,.333,.333],
  48:[0,.333,.333,.333],49:[.333,.333,.333,.333],50:[.667,.333,.333,.333],
  51:[0,.667,.333,.333],52:[.333,.667,.333,.333],53:[.667,.667,.333,.333],
  54:[0,0,.333,.5],55:[.667,0,.333,.5],56:[0,.5,.333,.5],57:[.667,.5,.333,.5],
  92:[0,0,.25,.333],93:[.25,0,.25,.333],94:[.5,0,.25,.333],95:[.75,0,.25,.333],
  96:[0,.333,.25,.333],97:[.25,.333,.25,.333],98:[.5,.333,.25,.333],99:[.75,.333,.25,.333],
  100:[0,.667,.25,.333],101:[.25,.667,.25,.333],102:[.5,.667,.25,.333],103:[.75,.667,.25,.333],
  104:[0,0,.25,.25],105:[.25,0,.25,.25],106:[.5,0,.25,.25],107:[.75,0,.25,.25],
  108:[0,.25,.25,.25],109:[.25,.25,.25,.25],110:[.5,.25,.25,.25],111:[.75,.25,.25,.25],
  112:[0,.5,.25,.25],113:[.25,.5,.25,.25],114:[.5,.5,.25,.25],115:[.75,.5,.25,.25],
  116:[0,.75,.25,.25],117:[.25,.75,.25,.25],118:[.5,.75,.25,.25],119:[.75,.75,.25,.25],
  2:[0,0,1,1],29:[.05,.05,.9,.9],12:[.25,.25,.5,.5],71:[.125,.125,.75,.75],
};

// zone string value → action int for diagrams
const ZONE_INT = {
  compoundThirds:-1,none:-999,
  leftHalf:0,rightHalf:1,topHalf:11,bottomHalf:10,centerHalf:30,
  topLeft:15,topRight:16,bottomLeft:13,bottomRight:14,
  firstThird:20,centerThird:22,lastThird:24,
  firstTwoThirds:21,centerTwoThirds:84,lastTwoThirds:23,
  topVerticalThird:87,middleVerticalThird:88,bottomVerticalThird:89,
  topVerticalTwoThirds:90,bottomVerticalTwoThirds:91,
  firstFourth:31,secondFourth:32,thirdFourth:33,lastFourth:34,
  firstThreeFourths:35,centerThreeFourths:85,lastThreeFourths:36,
  topLeftSixth:37,topCenterSixth:38,topRightSixth:39,
  bottomLeftSixth:40,bottomCenterSixth:41,bottomRightSixth:42,
  topLeftThird:54,topRightThird:55,bottomLeftThird:56,bottomRightThird:57,
  maximize:2,almostMaximize:29,maximizeHeight:3,center:12,centerProminently:71,
};

const DW=36,DH=24,DP=1.5;
function makeDiagram(aid){
  const bg='#e8eaed',hl='#0078d4',br='#b0b8c4';
  const iw=DW-2*DP,ih=DH-2*DP;
  const screen=` + "`" + `<rect x="${DP}" y="${DP}" width="${iw}" height="${ih}" rx="2" fill="${bg}" stroke="${br}" stroke-width="0.8"/>` + "`" + `;
  if(aid===-1){
    // compound thirds: three thirds shown in bottom strip
    const bh=ih*.38,by=DP+ih-bh,tw=(iw-2)/3;
    return ` + "`" + `<svg width="${DW}" height="${DH}" viewBox="0 0 ${DW} ${DH}">${screen}
      <rect x="${DP}"          y="${by}" width="${tw-.5}" height="${bh}" fill="${hl}" rx="1" opacity=".4"/>
      <rect x="${DP+tw+.5}"    y="${by}" width="${tw-1}"  height="${bh}" fill="${hl}" rx="1" opacity=".9"/>
      <rect x="${DP+tw*2+.5}"  y="${by}" width="${tw-.5}" height="${bh}" fill="${hl}" rx="1" opacity=".4"/>
    </svg>` + "`" + `;
  }
  if(aid===3){
    return ` + "`" + `<svg width="${DW}" height="${DH}" viewBox="0 0 ${DW} ${DH}">${screen}
      <rect x="${DP+iw*.3}" y="${DP}" width="${iw*.4}" height="${ih}" fill="${hl}" rx="1"/></svg>` + "`" + `;
  }
  const c=ACT[aid];
  if(!c) return ` + "`" + `<svg width="${DW}" height="${DH}" viewBox="0 0 ${DW} ${DH}">${screen}</svg>` + "`" + `;
  const [lf,tf,wf,hf]=c;
  return ` + "`" + `<svg width="${DW}" height="${DH}" viewBox="0 0 ${DW} ${DH}">${screen}
    <rect x="${DP+lf*iw}" y="${DP+tf*ih}" width="${wf*iw}" height="${hf*ih}" fill="${hl}" rx="1"/></svg>` + "`" + `;
}

// ── Shortcuts ─────────────────────────────────────────────────────────────────
// window._shortcuts is edited in place and sent back on Save.
// Modifier bits match Win32 MOD_*: Alt=1, Ctrl=2, Shift=4, Win=8.
const SC=window._shortcuts;
let rec=-1; // index of the shortcut being recorded, -1 = none

function isCustom(e){ return e.mod!==e.defMod||e.vk!==e.defVk; }
function renderChip(i){
  const e=SC[i];
  const c=document.querySelector('.chip[data-i="'+i+'"]');
  if(c){ c.className='chip '+(!e.vk?'off':(isCustom(e)?'changed':'on')); c.textContent=e.text||'—'; }
  const r=document.querySelector('.sc-reset[data-i="'+i+'"]');
  if(r) r.classList.toggle('show',isCustom(e));
}
function buildShortcuts(){
  let sec='',h='';
  SC.forEach((e,i)=>{
    if(e.section!==sec){ sec=e.section; h+='<div class="sec-hdr">'+sec+'</div>'; }
    h+='<div class="sc-row" data-name="'+e.label.toLowerCase()+'">'+
       '<span class="sc-diagram">'+makeDiagram(e.action)+'</span>'+
       '<span class="sc-name">'+e.label+'</span>'+
       '<button class="sc-reset" data-i="'+i+'" title="'+T('scResetOne')+'" onclick="resetOne('+i+')">↺</button>'+
       '<div class="chip" data-i="'+i+'" onclick="startRec('+i+')"></div></div>';
  });
  document.getElementById('scList').innerHTML=h;
  SC.forEach((_,i)=>renderChip(i));
}
function filterShortcuts(q){
  q=q.trim().toLowerCase();
  document.querySelectorAll('.sc-row').forEach(r=>{ r.style.display=(!q||r.dataset.name.includes(q))?'':'none'; });
  document.querySelectorAll('.sec-hdr').forEach(hd=>{
    let n=hd.nextElementSibling,any=false;
    while(n&&!n.classList.contains('sec-hdr')){ if(n.style.display!=='none')any=true; n=n.nextElementSibling; }
    hd.style.display=any?'':'none';
  });
}
function stopRec(){
  if(rec<0)return;
  const i=rec; rec=-1; renderChip(i);
  if(window.goSuspendHotkeys) goSuspendHotkeys(false);
}
function startRec(i){
  if(rec===i){ stopRec(); return; }
  stopRec(); rec=i;
  const c=document.querySelector('.chip[data-i="'+i+'"]');
  c.className='chip rec'; c.textContent=T('recPress');
  // Release SnapFlow's global hotkeys so the page can see the keys.
  if(window.goSuspendHotkeys) goSuspendHotkeys(true);
}
function resetOne(i){ const e=SC[i]; setBinding(i,e.defMod,e.defVk); }
function setBinding(i,mod,vk){
  const e=SC[i];
  e.vk=vk; e.mod=vk?mod:0;
  if(!vk){ e.text=''; renderChip(i); return; }
  // One combo, one action: take it away from whoever had it.
  SC.forEach((o,j)=>{
    if(j!==i&&o.vk===vk&&o.mod===e.mod){
      o.mod=0;o.vk=0;o.text='';renderChip(j);
      toast(T('recMoved').replace('%s',o.label));
    }
  });
  goShortcutText(e.mod,vk).then(t=>{ e.text=t; renderChip(i); });
}
document.addEventListener('mousedown',ev=>{
  if(rec>=0&&!ev.target.classList.contains('chip')) stopRec();
});
document.addEventListener('keydown',ev=>{
  if(rec<0){
    if(ev.ctrlKey&&(ev.key==='s'||ev.key==='S')){ ev.preventDefault(); save(); }
    return;
  }
  ev.preventDefault(); ev.stopPropagation();
  const k=ev.key;
  if(k==='Escape'){ stopRec(); return; }
  if(['Control','Alt','Shift','Meta','OS','CapsLock','AltGraph'].includes(k)) return;
  let mod=0;
  if(ev.altKey)mod|=1; if(ev.ctrlKey)mod|=2; if(ev.shiftKey)mod|=4; if(ev.metaKey)mod|=8;
  const vk=ev.keyCode; // Chromium on Windows reports the Win32 virtual-key code
  if(!mod&&(k==='Backspace'||k==='Delete')){ const i=rec; stopRec(); setBinding(i,0,0); return; }
  const isF=vk>=0x70&&vk<=0x87;
  if(!(mod&(1|2|8))&&!isF){ toast(T('recNeedMod')); return; }
  const i=rec; rec=-1;
  if(window.goSuspendHotkeys) goSuspendHotkeys(false);
  setBinding(i,mod,vk);
},true);

// ── Snap Areas ────────────────────────────────────────────────────────────────
const ALL_ZONE_OPTS=[
  ['leftHalf','Left Half','Halves'],['rightHalf','Right Half','Halves'],
  ['topHalf','Top Half','Halves'],['bottomHalf','Bottom Half','Halves'],['centerHalf','Center Half','Halves'],
  ['topLeft','Top Left','Quarters'],['topRight','Top Right','Quarters'],
  ['bottomLeft','Bottom Left','Quarters'],['bottomRight','Bottom Right','Quarters'],
  ['firstThird','First Third','Thirds'],['centerThird','Center Third','Thirds'],['lastThird','Last Third','Thirds'],
  ['firstTwoThirds','First Two Thirds','Thirds'],['centerTwoThirds','Center Two Thirds','Thirds'],
  ['lastTwoThirds','Last Two Thirds','Thirds'],
  ['topVerticalThird','Top Third','Vertical Thirds'],['middleVerticalThird','Middle Third','Vertical Thirds'],
  ['bottomVerticalThird','Bottom Third','Vertical Thirds'],
  ['topVerticalTwoThirds','Top Two Thirds','Vertical Thirds'],['bottomVerticalTwoThirds','Bottom Two Thirds','Vertical Thirds'],
  ['firstFourth','First Fourth','Fourths'],['secondFourth','Second Fourth','Fourths'],
  ['thirdFourth','Third Fourth','Fourths'],['lastFourth','Last Fourth','Fourths'],
  ['firstThreeFourths','First Three Fourths','Fourths'],['centerThreeFourths','Center Three Fourths','Fourths'],
  ['lastThreeFourths','Last Three Fourths','Fourths'],
  ['topLeftSixth','Top Left Sixth','Sixths'],['topCenterSixth','Top Center Sixth','Sixths'],
  ['topRightSixth','Top Right Sixth','Sixths'],['bottomLeftSixth','Bottom Left Sixth','Sixths'],
  ['bottomCenterSixth','Bottom Center Sixth','Sixths'],['bottomRightSixth','Bottom Right Sixth','Sixths'],
  ['topLeftThird','Top Left Third','Corner Thirds'],['topRightThird','Top Right Third','Corner Thirds'],
  ['bottomLeftThird','Bottom Left Third','Corner Thirds'],['bottomRightThird','Bottom Right Third','Corner Thirds'],
  ['maximize','Maximize','Maximize'],['almostMaximize','Almost Maximize','Maximize'],
  ['maximizeHeight','Maximize Height','Maximize'],
  ['center','Center','Center'],['centerProminently','Center Prominently','Center'],
  ['none','None',''],
];

const botOpts=[
  ['compoundThirds','Thirds — drag to span  (recommended)','Compound'],
  ...ALL_ZONE_OPTS,
];
const topAllowed=new Set(['maximize','almostMaximize','maximizeHeight','topHalf',
  'topVerticalThird','topVerticalTwoThirds','center','centerProminently',
  'firstThird','centerThird','lastThird','none']);
const topOpts=ALL_ZONE_OPTS.filter(([v])=>topAllowed.has(v));
const leftAllowed=new Set(['leftHalf','firstThird','firstTwoThirds','firstFourth',
  'firstThreeFourths','topLeft','bottomLeft','topLeftSixth','bottomLeftSixth',
  'topLeftThird','bottomLeftThird','none']);
const leftOpts=[['leftHalf','Left Half  (+ subdivided edge)','Halves'],
  ...ALL_ZONE_OPTS.filter(([v])=>leftAllowed.has(v)&&v!=='leftHalf')];
const rightAllowed=new Set(['rightHalf','lastThird','lastTwoThirds','lastFourth',
  'lastThreeFourths','topRight','bottomRight','topRightSixth','bottomRightSixth',
  'topRightThird','bottomRightThird','none']);
const rightOpts=[['rightHalf','Right Half  (+ subdivided edge)','Halves'],
  ...ALL_ZONE_OPTS.filter(([v])=>rightAllowed.has(v)&&v!=='rightHalf')];
const cornerOpts=ALL_ZONE_OPTS;

function mkSelHtml(id,opts,val){
  let h='<select class="zone-sel" id="'+id+'" onchange="updateZoneDiag(\''+id+'\')">',g='';
  opts.forEach(([v,l,grp])=>{
    if(grp&&grp!==g&&grp!==''){ if(g)h+='</optgroup>'; h+='<optgroup label="'+grp+'">'; g=grp; }
    h+='<option value="'+v+'"'+(v===val?' selected':'')+'>'+l+'</option>';
  });
  if(g)h+='</optgroup>';
  return h+'</select>';
}

function mkZoneCell(id,labelKey,opts,val){
  const aid=ZONE_INT[val]??-999;
  return ` + "`" + `<div class="zone-cell">
    <div class="zone-cell-lbl">${T(labelKey)}</div>
    <div class="zone-cell-diag" id="diag-${id}">${makeDiagram(aid)}</div>
    ${mkSelHtml('z-'+id,opts,val)}
  </div>` + "`" + `;
}

function updateZoneDiag(selId){
  const id=selId.replace(/^z-/,'');
  const sel=document.getElementById(selId);
  const diag=document.getElementById('diag-'+id);
  if(sel&&diag){ diag.innerHTML=makeDiagram(ZONE_INT[sel.value]??-999); }
  if(id==='bottom') updateThirdsInfo();
}

function buildSnapAreas(){
  const sa=window._snapAreas;
  document.getElementById('snapByDragging').checked=sa.snapByDragging;
  document.getElementById('restoreSize').checked=sa.restoreSize;
  document.getElementById('animateFootprint').checked=sa.animateFootprint;
  document.getElementById('squareCorners').checked=sa.squareCorners;
  document.getElementById('animateWindows').checked=sa.animateWindows;
  document.getElementById('winSnapEnabled').checked=window._winSnap;
  const g=document.getElementById('snapGrid');
  g.innerHTML=
    mkZoneCell('topLeft','zTL',cornerOpts,sa.topLeft)+
    mkZoneCell('top','zT',topOpts,sa.top)+
    mkZoneCell('topRight','zTR',cornerOpts,sa.topRight)+
    mkZoneCell('left','zL',leftOpts,sa.left)+
    '<div class="screen-cell"><span class="screen-icon">🖥</span></div>'+
    mkZoneCell('right','zR',rightOpts,sa.right)+
    mkZoneCell('bottomLeft','zBL',cornerOpts,sa.bottomLeft)+
    mkZoneCell('bottom','zB',botOpts,sa.bottom)+
    mkZoneCell('bottomRight','zBR',cornerOpts,sa.bottomRight);
  updateThirdsInfo();
  document.getElementById('z-bottom').addEventListener('change',updateThirdsInfo);
}

function updateThirdsInfo(){
  const sel=document.getElementById('z-bottom');
  document.getElementById('thirdsInfo').style.display=
    sel&&sel.value==='compoundThirds'?'block':'none';
}

// ── General ───────────────────────────────────────────────────────────────────
function buildGeneral(){
  const g=window._general;
  document.getElementById('genWrap').innerHTML=` + "`" + `
    <div class="gen-card">
      <div class="gen-card-title">${T('gSnapZones')}</div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gEdge')}</div>
          <div class="gen-lbl-sub">${T('gEdgeSub')}</div></div>
        <input class="num-in" id="edgeThreshold" type="number" min="1" max="200" value="${g.edgeThreshold}">
        <span class="gen-sfx">px</span>
      </div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gCorner')}</div>
          <div class="gen-lbl-sub">${T('gCornerSub')}</div></div>
        <input class="num-in" id="cornerSize" type="number" min="1" max="200" value="${g.cornerSize}">
        <span class="gen-sfx">px</span>
      </div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gShort')}</div>
          <div class="gen-lbl-sub">${T('gShortSub')}</div></div>
        <input class="num-in" id="shortEdgeSize" type="number" min="1" max="500" value="${g.shortEdgeSize}">
        <span class="gen-sfx">px</span>
      </div>
    </div>
    <div class="gen-card">
      <div class="gen-card-title">${T('gGap')}</div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gGapSize')}</div>
          <div class="gen-lbl-sub">${T('gGapSizeSub')}</div></div>
        <input class="num-in" id="gapSize" type="number" min="0" max="100" value="${g.gapSize}">
        <span class="gen-sfx">px</span>
      </div>
    </div>
    <div class="gen-card">
      <div class="gen-card-title">${T('gAlmost')}</div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gW')}</div></div>
        <input class="num-in" id="almostMaxWidth" type="number" min="50" max="100" value="${Math.round(g.almostMaxWidth)}">
        <span class="gen-sfx">%</span>
      </div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gH')}</div></div>
        <input class="num-in" id="almostMaxHeight" type="number" min="50" max="100" value="${Math.round(g.almostMaxHeight)}">
        <span class="gen-sfx">%</span>
      </div>
    </div>
    <div class="gen-card">
      <div class="gen-card-title">${T('gResize')}</div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gStep')}</div></div>
        <input class="num-in" id="sizeStep" type="number" min="1" max="200" value="${g.sizeStep}">
        <span class="gen-sfx">px</span>
      </div>
    </div>
    <div class="gen-card">
      <div class="gen-card-title">${T('gKeyboard')}</div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gCycle')}</div>
          <div class="gen-lbl-sub">${T('gCycleSub')}</div></div>
        <label class="switch"><input type="checkbox" id="cycleHalves" ${g.cycleHalves?'checked':''}><span></span></label>
      </div>
    </div>
    <div class="gen-card">
      <div class="gen-card-title">${T('gAppearance')}</div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gOpacity')}</div>
          <div class="gen-lbl-sub">${T('gOpacitySub')}</div></div>
        <input class="num-in" id="previewOpacity" type="number" min="10" max="90" value="${g.previewOpacity}">
        <span class="gen-sfx">%</span>
      </div>
    </div>
    <div class="gen-card">
      <div class="gen-card-title">${T('gStartup')}</div>
      <div class="gen-row">
        <div class="gen-lbl"><div class="gen-lbl-main">${T('gAutorun')}</div>
          <div class="gen-lbl-sub">${T('gAutorunSub')}</div></div>
        <label class="switch"><input type="checkbox" id="autorunEnabled"
               ${window._autorun?'checked':''} onchange="setAutorun(this)"><span></span></label>
      </div>
    </div>` + "`" + `;
}

// Keep unsaved edits when the General tab is rebuilt (e.g. language switch).
function readGeneral(){
  const g=window._general, v=id=>document.getElementById(id);
  if(!v('edgeThreshold')) return;
  const n=id=>parseInt(v(id).value||'0',10);
  g.edgeThreshold=n('edgeThreshold'); g.cornerSize=n('cornerSize'); g.shortEdgeSize=n('shortEdgeSize');
  g.gapSize=n('gapSize'); g.almostMaxWidth=n('almostMaxWidth'); g.almostMaxHeight=n('almostMaxHeight');
  g.sizeStep=n('sizeStep'); g.previewOpacity=n('previewOpacity'); g.cycleHalves=v('cycleHalves').checked;
}
function setAutorun(el){
  goSetAutorun(el.checked).then(on=>{ el.checked=on; window._autorun=on; });
}
function setWinSnap(el){
  goSetWindowsSnap(el.checked).then(on=>{ el.checked=on; window._winSnap=on; });
}

// ── Save / Reset ──────────────────────────────────────────────────────────────
function save(){
  const gi=id=>parseInt(document.getElementById(id)?.value||'0',10);
  const gv=id=>document.getElementById(id)?.value||'';
  const gc=id=>document.getElementById(id)?.checked||false;
  stopRec();
  goSaveSettings(JSON.stringify({
    general:{edgeThreshold:gi('edgeThreshold'),cornerSize:gi('cornerSize'),
             shortEdgeSize:gi('shortEdgeSize'),gapSize:gi('gapSize'),
             almostMaxWidth:gi('almostMaxWidth'),almostMaxHeight:gi('almostMaxHeight'),
             sizeStep:gi('sizeStep'),cycleHalves:gc('cycleHalves'),
             previewOpacity:gi('previewOpacity')},
    snapAreas:{snapByDragging:gc('snapByDragging'),restoreSize:gc('restoreSize'),
               animateFootprint:gc('animateFootprint'),squareCorners:gc('squareCorners'),animateWindows:gc('animateWindows'),
               topLeft:gv('z-topLeft'),top:gv('z-top'),topRight:gv('z-topRight'),
               left:gv('z-left'),right:gv('z-right'),
               bottomLeft:gv('z-bottomLeft'),bottom:gv('z-bottom'),bottomRight:gv('z-bottomRight')},
    shortcuts:SC.map(e=>({action:e.action,mod:e.mod,vk:e.vk})),
    language:curLang
  }));
}
function resetDefaults(){
  const d={edgeThreshold:12,cornerSize:20,shortEdgeSize:145,
           gapSize:0,almostMaxWidth:90,almostMaxHeight:90,sizeStep:30,previewOpacity:30};
  Object.entries(d).forEach(([k,v])=>{const el=document.getElementById(k);if(el)el.value=v;});
  const ch=document.getElementById('cycleHalves'); if(ch) ch.checked=true;
  document.getElementById('restoreSize').checked=true;
  document.getElementById('squareCorners').checked=true;
  document.getElementById('animateWindows').checked=true;
  stopRec();
  SC.forEach((e,i)=>{ e.mod=e.defMod; e.vk=e.defVk; e.text=e.defText; renderChip(i); });
  const z={topLeft:'topLeft',top:'maximize',topRight:'topRight',
           left:'leftHalf',right:'rightHalf',
           bottomLeft:'bottomLeft',bottom:'compoundThirds',bottomRight:'bottomRight'};
  Object.entries(z).forEach(([k,v])=>{
    const sel=document.getElementById('z-'+k);
    if(sel){sel.value=v;updateZoneDiag('z-'+k);}
  });
  document.getElementById('snapByDragging').checked=true;
  document.getElementById('animateFootprint').checked=true;
}

window.showSaved=function(){
  const m=document.getElementById('savedMsg');
  m.classList.add('show');setTimeout(()=>m.classList.remove('show'),2000);
};

// ── About tab ─────────────────────────────────────────────────────────────────
function buildAbout(){
  document.getElementById('versionNum').textContent = window._version || '—';
}

function runCheckUpdates(){
  const btn  = document.getElementById('checkUpdBtn');
  const stat = document.getElementById('updateStatus');
  btn.disabled = true;
  btn.querySelector('[data-i18n]').innerHTML = T('aboutChecking');
  stat.textContent = '';
  goCheckUpdates().then(result => {
    btn.disabled = false;
    btn.querySelector('[data-i18n]').innerHTML = T('aboutCheckBtn');
    if (result === 'uptodate') {
      stat.style.color = '#107c10';
      stat.textContent = '✓ ' + T('aboutUpToDate');
    } else if (result.startsWith('new:')) {
      stat.style.color = '#d97706';
      stat.textContent = '↑ ' + T('aboutNewVer') + ': ' + result.slice(4);
    } else {
      stat.style.color = '#888';
      stat.textContent = result;
    }
  }).catch(() => {
    btn.disabled = false;
    btn.querySelector('[data-i18n]').innerHTML = T('aboutCheckBtn');
    stat.style.color = '#888';
    stat.textContent = 'Could not reach update server';
  });
}

buildShortcuts();
buildSnapAreas();
buildGeneral();
buildAbout();
setLang(window._lang==='es'?'es':'en', false);
</script>
</body></html>`
