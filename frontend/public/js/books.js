document.addEventListener('DOMContentLoaded', async () => {
  try {
    const books = await App.apiFetch('/books');
    const container = document.getElementById('books-list');
    container.innerHTML = books.map(b => `
      <div class="col-md-4">
        <div class="card card-book">
          <div class="card-body">
            <h5 class="card-title">${b.title}</h5>
            <h6 class="card-subtitle mb-2 text-muted">${b.author}</h6>
            <p class="card-text">${b.description || ''}</p>
            <div class="d-flex gap-2">
              <a class="btn btn-sm btn-outline-primary" href="/book.html?id=${b.id}">Подробнее</a>
              <button class="btn btn-sm btn-primary" data-reserve="${b.id}" ${b.available_count < 1 ? 'disabled' : ''}>Забронировать</button>
            </div>
          </div>
        </div>
      </div>
    `).join('');

    container.addEventListener('click', async (e) => {
      const btn = e.target.closest('button[data-reserve]');
      if (!btn) return;
      const id = btn.getAttribute('data-reserve');
      const due = new Date(Date.now() + 7*24*60*60*1000).toISOString();
      try {
        await App.apiFetch('/reservations', { method: 'POST', body: JSON.stringify({ book_id: Number(id), due_at: due }) });
        alert('Забронировано');
      } catch (err) {
        alert('Ошибка бронирования (нужен вход)');
      }
    });
  } catch (e) {
    // ignore for now
  }
});

