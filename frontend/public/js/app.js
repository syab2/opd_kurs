const API_BASE = '/v1';

function saveToken(token) {
  localStorage.setItem('token', token);
}

function getToken() {
  return localStorage.getItem('token');
}

function isLoggedIn() {
  return !!getToken();
}

function renderNavAuth() {
  const el = document.getElementById('nav-auth');
  if (!el) return;
  if (isLoggedIn()) {
    el.innerHTML = `
      <a class="btn btn-outline-secondary me-2" href="/profile.html" title="Профиль">
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" fill="currentColor" viewBox="0 0 16 16">
          <path d="M8 8a3 3 0 1 0 0-6 3 3 0 0 0 0 6z"/>
          <path fill-rule="evenodd" d="M14 14s-1-1.5-6-1.5S2 14 2 14s1-4 6-4 6 4 6 4z"/>
        </svg>
      </a>
      <a class="btn btn-outline-success me-2 d-none" id="add-book-link" href="/add-book.html">Добавить книгу</a>
      <button class="btn btn-outline-danger" id="logout-btn">Выход</button>
    `;
    const btn = document.getElementById('logout-btn');
    if (btn) btn.onclick = () => { localStorage.removeItem('token'); location.href = '/'; };
    // Check role for admin link
    (async () => {
      try { const me = await App.apiFetch('/me'); if (me.role === 'admin') document.getElementById('add-book-link').classList.remove('d-none'); } catch (e) {}
    })();
  } else {
    el.innerHTML = `
      <a class="btn btn-outline-primary me-2" href="/login.html">Войти</a>
      <a class="btn btn-outline-success" href="/register.html">Регистрация</a>
    `;
  }
}

async function apiFetch(path, options = {}) {
  const headers = options.headers || {};
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  headers['Content-Type'] = 'application/json';
  const res = await fetch(`/api${API_BASE}${path}`, { ...options, headers });
  if (!res.ok) throw new Error(await res.text());
  const ct = res.headers.get('content-type') || '';
  const cl = res.headers.get('content-length');
  if (res.status === 204 || cl === '0') return {};
  if (ct.includes('application/json')) return res.json();
  return { text: await res.text() };
}

document.addEventListener('DOMContentLoaded', renderNavAuth);

window.App = { API_BASE, saveToken, getToken, apiFetch, isLoggedIn, renderNavAuth };

