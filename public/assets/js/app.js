async function api(path, options = {}) {
  const opts = Object.assign({ credentials: 'same-origin' }, options);
  opts.headers = Object.assign({}, options.headers || {});
  if (opts.body && typeof opts.body !== 'string') {
    opts.body = JSON.stringify(opts.body);
    opts.headers['Content-Type'] = 'application/json';
  }
  const res = await fetch(path, opts);
  if (res.status === 401) {
    window.location.href = '/login';
    throw new Error('Sign in required');
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.error || 'Request failed');
    err.status = res.status;
    throw err;
  }
  return data;
}

function esc(value) {
  return String(value == null ? '' : value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function statusBadge(status) {
  const s = String(status || '').toLowerCase();
  let cls = '';
  if (['scheduled', 'active', 'approved', 'ready', 'open'].includes(s)) cls = 'ok';
  if (['cancelled', 'denied', 'failed', 'high', 'low'].includes(s)) cls = 'warn';
  if (['in review', 'queued', 'refill requested'].includes(s)) cls = 'info';
  return `<span class="badge ${cls}">${esc(status)}</span>`;
}

const NAV = [
  ['/dashboard', 'Dashboard'],
  ['/appointments', 'Appointments'],
  ['/prescriptions', 'Prescriptions'],
  ['/lab-results', 'Lab results'],
  ['/documents', 'Documents'],
  ['/consultations', 'Consultations'],
  ['/claims', 'Insurance claims'],
  ['/exports', 'History exports'],
  ['/profile', 'Patient profile'],
];

async function loadShell(active) {
  const me = await api('/api/me');
  const top = document.getElementById('topbar');
  top.innerHTML = `
    <div class="brand">Riverside Health Partners &middot; Patient Portal</div>
    <div class="who"><span>${esc(me.fullName)} (${esc(me.role)})</span><button id="logout">Sign out</button></div>`;
  document.getElementById('logout').addEventListener('click', async () => {
    await api('/api/logout', { method: 'POST' });
    window.location.href = '/login';
  });
  const nav = document.getElementById('nav');
  nav.innerHTML = NAV.map(([href, label]) => `<a href="${href}" class="${href === active ? 'active' : ''}">${label}</a>`).join('');
  return me;
}

async function patientOptions(select) {
  const patients = await api('/api/patients');
  select.innerHTML = patients.map(p => `<option value="${p.id}">${esc(p.fullName)} (${esc(p.relationship)})</option>`).join('');
  return patients;
}
