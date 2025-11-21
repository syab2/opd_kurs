document.addEventListener('DOMContentLoaded', async () => {
  await refresh();
  document.getElementById('add-book-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const title = document.getElementById('title').value;
    const author = document.getElementById('author').value;
    const description = document.getElementById('description').value;
    const available = Number(document.getElementById('available').value || '1');
    try {
      await App.apiFetch('/books', { method: 'POST', body: JSON.stringify({ title, author, description, available_count: available })});
      e.target.reset();
      await refresh();
    } catch (e) { alert('Ошибка (нужен админ)'); }
  });
});

async function refresh() {
  const list = document.getElementById('admin-books');
  try {
    const books = await App.apiFetch('/books');
    list.innerHTML = books.map(b => `
      <div class="list-group-item d-flex justify-content-between align-items-center">
        <div>
          <strong>${b.title}</strong> — ${b.author}
        </div>
        <button class="btn btn-sm btn-danger" data-id="${b.id}">Удалить</button>
      </div>
    `).join('');
    list.onclick = async (e) => {
      const btn = e.target.closest('button[data-id]');
      if (!btn) return;
      const id = btn.getAttribute('data-id');
      try { await App.apiFetch(`/books/${id}`, { method: 'DELETE' }); await refresh(); } catch (e) { alert('Ошибка удаления'); }
    }
  } catch (e) {
    list.textContent = 'Недоступно';
  }
}



