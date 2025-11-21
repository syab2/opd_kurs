document.addEventListener('DOMContentLoaded', async () => {
  // Only admin
  try {
    const me = await App.apiFetch('/me');
    if (me.role !== 'admin') { location.href = '/'; return; }
  } catch (e) { location.href = '/login.html'; return; }

  const form = document.getElementById('add-form');
  form.onsubmit = async (e) => {
    e.preventDefault();
    const title = document.getElementById('title').value.trim();
    const author = document.getElementById('author').value.trim();
    const description = document.getElementById('description').value.trim();
    const available = Number(document.getElementById('available').value || '1');
    try {
      await App.apiFetch('/books', { method: 'POST', body: JSON.stringify({ title, author, description, available_count: available }) });
      location.href = '/';
    } catch (e) { alert('Ошибка добавления (только для администратора)'); }
  };
});



