let usuarios = [];
let passwordModal;

document.addEventListener("DOMContentLoaded", async () => {
    requireLogin(true);
    passwordModal = new bootstrap.Modal(document.getElementById("passwordModal"));
    document.getElementById("userForm").addEventListener("submit", saveUsuario);
    await loadUsuarios();
});

async function loadUsuarios() {
    const tbody = document.getElementById("usuariosTable");
    tbody.innerHTML = `<tr><td colspan="5" class="text-center text-secondary py-4">Cargando...</td></tr>`;
    try {
        const data = await apiFetch("/usuarios");
        usuarios = data.usuarios || [];
        renderUsuarios();
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-danger text-center py-4">${error.message}</td></tr>`;
    }
}

function renderUsuarios() {
    const tbody = document.getElementById("usuariosTable");
    if (!usuarios.length) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-center text-secondary py-4">No hay usuarios</td></tr>`;
        return;
    }
    tbody.innerHTML = usuarios.map((u) => `
        <tr>
            <td><strong>${u.nombre}</strong></td>
            <td>${u.email}</td>
            <td><span class="badge rounded-pill ${u.rol === "admin" ? "text-bg-primary" : "text-bg-info"}">${u.rol}</span></td>
            <td>${badgeActivo(u.activo)}</td>
            <td class="text-end">
                <button class="btn btn-sm btn-outline-primary" onclick="editUsuario(${u.id})"><i class="bi bi-pencil"></i></button>
                <button class="btn btn-sm btn-outline-warning" onclick="openPasswordModal(${u.id})"><i class="bi bi-key"></i></button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteUsuario(${u.id})"><i class="bi bi-trash"></i></button>
            </td>
        </tr>`).join("");
}

async function saveUsuario(event) {
    event.preventDefault();
    const message = document.getElementById("userMessage");
    hideMessage(message);
    const id = document.getElementById("usuarioId").value;
    const payload = {
        nombre: document.getElementById("nombre").value.trim(),
        email: document.getElementById("email").value.trim(),
        rol: document.getElementById("rol").value,
        activo: document.getElementById("activo").checked
    };
    if (!id) payload.password = document.getElementById("password").value;
    try {
        await apiFetch(id ? `/usuarios/${id}` : "/usuarios", { method: id ? "PUT" : "POST", body: JSON.stringify(payload) });
        showMessage(message, "Usuario guardado correctamente");
        resetUserForm();
        await loadUsuarios();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}

function editUsuario(id) {
    const usuario = usuarios.find((u) => u.id === id);
    if (!usuario) return;
    document.getElementById("userFormTitle").textContent = "Editar usuario";
    document.getElementById("usuarioId").value = usuario.id;
    document.getElementById("nombre").value = usuario.nombre;
    document.getElementById("email").value = usuario.email;
    document.getElementById("rol").value = usuario.rol;
    document.getElementById("activo").checked = usuario.activo;
    document.getElementById("password").value = "";
    document.getElementById("passwordGroup").style.display = "none";
    window.scrollTo({ top: 0, behavior: "smooth" });
}

function resetUserForm() {
    document.getElementById("userFormTitle").textContent = "Nuevo usuario";
    document.getElementById("userForm").reset();
    document.getElementById("usuarioId").value = "";
    document.getElementById("activo").checked = true;
    document.getElementById("passwordGroup").style.display = "block";
}

async function deleteUsuario(id) {
    if (!confirm("¿Deseas desactivar este usuario?")) return;
    try {
        await apiFetch(`/usuarios/${id}`, { method: "DELETE" });
        await loadUsuarios();
    } catch (error) {
        alert(error.message);
    }
}

function openPasswordModal(id) {
    document.getElementById("passwordUsuarioId").value = id;
    document.getElementById("newPassword").value = "";
    hideMessage(document.getElementById("passwordMessage"));
    passwordModal.show();
}

async function savePassword() {
    const id = document.getElementById("passwordUsuarioId").value;
    const password = document.getElementById("newPassword").value;
    const message = document.getElementById("passwordMessage");
    try {
        await apiFetch(`/usuarios/${id}/password`, { method: "PATCH", body: JSON.stringify({ password }) });
        showMessage(message, "Contraseña actualizada correctamente");
        setTimeout(() => passwordModal.hide(), 800);
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}
