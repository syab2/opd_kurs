document.addEventListener('DOMContentLoaded', async () => {
  const params = new URLSearchParams(location.search);
  const id = params.get('id');
  if (!id) { location.href = '/'; return; }

  await loadBook(id);
  bindActions(id);
});

async function loadBook(id) {
  const data = await App.apiFetch(`/books/${id}`);
  document.getElementById('title').textContent = data.title;
  document.getElementById('author').textContent = data.author;
  document.getElementById('description').textContent = data.description || '';

  const avail = document.getElementById('availability');
  if (data.available_count > 0) {
    avail.textContent = `Доступно: ${data.available_count}`;
  } else {
    const due = data.next_due_at ? new Date(data.next_due_at).toLocaleDateString() : 'неизвестно';
    avail.textContent = `Забронирована. Ожидаемая дата возврата: ${due}`;
  }

  // Admin controls
  try {
    const me = await App.apiFetch('/me');
    if (me.role === 'admin') {
      document.getElementById('delete-btn').classList.remove('d-none');
    }
  } catch (e) {}
}

function bindActions(id) {
  const reserve = document.getElementById('reserve-btn');
  reserve.onclick = async () => {
    const due = new Date(Date.now() + 7*24*60*60*1000).toISOString();
    try {
      await App.apiFetch('/reservations', { method: 'POST', body: JSON.stringify({ book_id: Number(id), due_at: due }) });
      alert('Забронировано');
      await loadBook(id);
    } catch (e) { alert('Ошибка бронирования (нужен вход)'); }
  };

  const del = document.getElementById('delete-btn');
  del.onclick = async () => {
    if (!confirm('Удалить книгу?')) return;
    try {
      await App.apiFetch(`/books/${id}`, { method: 'DELETE' });
      location.href = '/';
    } catch (e) { alert('Удаление доступно только администратору'); }
  };
}



