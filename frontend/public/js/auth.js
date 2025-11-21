document.addEventListener('DOMContentLoaded', () => {
  if (window.PAGE === 'login') bindLogin();
  if (window.PAGE === 'register') bindRegister();
});

function bindLogin() {
  const form = document.getElementById('login-form');
  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const email = document.getElementById('email').value;
    const password = document.getElementById('password').value;
    try {
      const data = await App.apiFetch('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ email, password })
      });
      App.saveToken(data.token);
      location.href = '/';
    } catch (err) {
      document.getElementById('msg').textContent = 'Ошибка входа';
    }
  });
}

function bindRegister() {
  const form = document.getElementById('register-form');
  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const email = document.getElementById('email').value;
    const password = document.getElementById('password').value;
    try {
      await App.apiFetch('/auth/register', {
        method: 'POST',
        body: JSON.stringify({ email, password })
      });
      location.href = '/login.html';
    } catch (err) {
      document.getElementById('msg').textContent = 'Ошибка регистрации';
    }
  });
}



