(() => {
  const root = document.getElementById('notes');
  if (!root) return;
  const api = root.dataset.api;
  const csrf = root.dataset.csrf;
  const form = root.querySelector('form');
  const input = form.querySelector('textarea');
  const list = root.querySelector('ul');
  const status = root.querySelector('[role=status]');

  const render = (notes) => {
    list.replaceChildren(...notes.map((n) => {
      const li = document.createElement('li');
      li.className = 'note';
      const text = document.createElement('p');
      text.textContent = n.text;
      const time = document.createElement('time');
      time.className = 'muted';
      time.dateTime = n.created_at;
      time.textContent = new Date(n.created_at).toLocaleString('ru-RU');
      li.append(text, time);
      return li;
    }));
    status.textContent = notes.length ? '' : 'Заметок пока нет.';
  };

  const load = async () => {
    const res = await fetch(`${api}/notes`, { credentials: 'include', headers: { Accept: 'application/json' } });
    if (!res.ok) throw new Error(`notes: ${res.status}`);
    render(await res.json());
  };

  load().catch(() => { status.textContent = 'Не удалось загрузить заметки, обновите страницу.'; });

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const text = input.value.trim();
    if (!text) return;
    try {
      const res = await fetch(`${api}/notes`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-Token': csrf },
        body: JSON.stringify({ text }),
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        status.textContent = body.error || 'Не удалось сохранить заметку, попробуйте ещё раз.';
        return;
      }
      input.value = '';
      await load();
    } catch {
      status.textContent = 'Не удалось сохранить заметку, попробуйте ещё раз.';
    }
  });
})();
