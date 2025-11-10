async function fetchTasks() {
  const res = await fetch("/api/tasks");
  if (!res.ok) {
    alert("Ошибка авторизации");
    location.href = "/";
    return;
  }
  const tasks = await res.json();
  const list = document.getElementById("taskList");
  list.innerHTML = "";

  tasks.forEach(t => {
    const li = document.createElement("li");

    li.innerHTML = `
      <b>${t.title}</b> (${statusToText(t.status)}) — ${new Date(t.deadline).toLocaleString()}<br>
      ${t.description}<br>
      <button onclick="showEditForm(${t.id}, '${escapeQuotes(t.title)}', '${escapeQuotes(t.description)}', '${t.status}', '${t.deadline}')">Изменить</button>
      <button onclick="deleteTask(${t.id})">Удалить</button>
    `;

    list.appendChild(li);
  });
}

function statusToText(status) {
  switch (status) {
    case "not_started": return "не начата";
    case "in_progress": return "в работе";
    case "done": return "завершена";
    default: return status;
  }
}

function escapeQuotes(str) {
  if (!str) return "";
  return str.replace(/'/g, "\\'").replace(/"/g, '\\"');
}

async function deleteTask(id) {
  await fetch("/api/tasks/" + id, { method: "DELETE" });
  fetchTasks();
}

document.getElementById("newTaskForm").onsubmit = async e => {
  e.preventDefault();
  const data = Object.fromEntries(new FormData(e.target));
  data.deadline = new Date(data.deadline).toISOString();
  await fetch("/api/tasks", {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify(data)
  });
  e.target.reset();
  fetchTasks();
};

async function logout() {
  await fetch("/api/logout", { method: "POST" });
  location.href = "/";
}

// === Форма редактирования задачи ===
function showEditForm(id, title, description, status, deadline) {
  const list = document.getElementById("taskList");
  const form = document.createElement("div");
  form.className = "editForm";
  form.innerHTML = `
    <h3>Редактировать задачу</h3>
    <form id="editForm">
      <label>Название:<br>
        <input type="text" name="title" value="${title}" required>
      </label><br>
      <label>Описание:<br>
        <textarea name="description">${description}</textarea>
      </label><br>
      <label>Статус:<br>
        <select name="status">
          <option value="not_started" ${status==="not_started"?"selected":""}>не начата</option>
          <option value="in_progress" ${status==="in_progress"?"selected":""}>в работе</option>
          <option value="done" ${status==="done"?"selected":""}>завершена</option>
        </select>
      </label><br>
      <label>Дедлайн:<br>
        <input type="datetime-local" name="deadline" value="${deadline ? new Date(deadline).toISOString().slice(0,16) : ""}">
      </label><br><br>
      <button type="submit">💾 Сохранить</button>
      <button type="button" onclick="cancelEdit(this)">Отмена</button>
    </form>
    <hr>
  `;
  list.prepend(form);

  const editForm = form.querySelector("#editForm");
  editForm.onsubmit = async e => {
    e.preventDefault();
    const data = Object.fromEntries(new FormData(e.target));
    data.deadline = new Date(data.deadline).toISOString();

    await updateTask(id, data);
    fetchTasks();
    form.remove();
  };
}

function cancelEdit(btn) {
  btn.closest(".editForm").remove();
}

async function updateTask(id, data) {
  const res = await fetch(`/api/tasks/${id}`, {
    method: "PUT",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify(data)
  });
  if (!res.ok) alert("Ошибка при обновлении задачи");
}

fetchTasks();
