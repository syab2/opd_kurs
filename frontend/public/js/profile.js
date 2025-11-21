document.addEventListener('DOMContentLoaded', async () => {
  if (!App.isLoggedIn()) { location.href = '/login.html'; return; }
  await loadReservations();
});

async function loadReservations() {
  const list = document.getElementById('reservations');
  try {
    const items = await App.apiFetch('/reservations');
    if (!Array.isArray(items) || items.length === 0) {
      list.innerHTML = '<div class="text-muted">Нет активных бронирований</div>';
      return;
    }
    list.innerHTML = items.map(i => {
      const returned = i.returned_at ? ' (возвращена)' : '';
      const title = i.title || `Книга #${i.book_id}`;
      return `
        <div class="list-group-item d-flex justify-content-between align-items-center">
          <div>
            ${title} — до ${new Date(i.due_at).toLocaleDateString()}${returned}
          </div>
          ${i.returned_at ? '' : `<button class="btn btn-sm btn-secondary" data-id="${i.id}">Вернуть</button>`}
        </div>`;
    }).join('');
    list.onclick = async (e) => {
      const btn = e.target.closest('button[data-id]');
      if (!btn) return;
      const id = btn.getAttribute('data-id');
      await App.apiFetch(`/reservations/${id}/return`, { method: 'POST' });
      await loadReservations();
    };
  } catch (e) {
    list.innerHTML = '<div class="text-danger">Ошибка загрузки</div>';
  }
}

