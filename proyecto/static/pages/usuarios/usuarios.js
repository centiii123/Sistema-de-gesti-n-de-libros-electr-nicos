const authUser = requireLogin(true);

const form = document.getElementById("usuarioForm");
const message = document.getElementById("message");
const table = document.getElementById("usuariosTable");
const cancelEdit = document.getElementById("cancelEdit");
const refreshUsers = document.getElementById("refreshUsers");

function getFormData() {
    return {
        id: document.getElementById("usuarioId").value,
        nombre: document.getElementById("nombre").value.trim(),
        email: document.getElementById("email").value.trim(),
        password: document.getElementById("password").value,
        rol: document.getElementById("rol").value,
        activo: document.getElementById("activo").checked
    };
}

function resetForm() {
    form.reset();
    document.getElementById("usuarioId").value = "";
    document.getElementById("activo").checked = true;
    document.getElementById("formTitle").textContent = "Nuevo usuario";
    message.textContent = "";
}

function fillForm(usuario) {
    document.getElementById("usuarioId").value = usuario.id;
    document.getElementById("nombre").value = usuario.nombre;
    document.getElementById("email").value = usuario.email;
    document.getElementById("password").value = "";
    document.getElementById("rol").value = usuario.rol;
    document.getElementById("activo").checked = usuario.activo;
    document.getElementById("formTitle").textContent = `Editando usuario #${usuario.id}`;
    window.scrollTo({ top: 0, behavior: "smooth" });
}

async function loadUsuarios() {
    table.innerHTML = `<tr><td colspan="6">Cargando usuarios...</td></tr>`;

    try {
        const usuarios = await apiFetch("/usuarios");

        if (!usuarios.length) {
            table.innerHTML = `<tr><td colspan="6">No existen usuarios registrados.</td></tr>`;
            return;
        }

        table.innerHTML = usuarios.map((usuario) => `
            <tr>
                <td>${usuario.id}</td>
                <td>${usuario.nombre}</td>
                <td>${usuario.email}</td>
                <td>${usuario.rol}</td>
                <td>
                    <span class="badge ${usuario.activo ? "active" : "inactive"}">
                        ${usuario.activo ? "Activo" : "Inactivo"}
                    </span>
                </td>
                <td>
                    <div class="actions">
                        <button class="btn btn-sm btn-outline-success" type="button" data-action="edit" data-id="${usuario.id}"><i class="bi bi-pencil-square me-1"></i>Editar</button>
                        <button class="btn btn-sm btn-outline-danger" type="button" data-action="delete" data-id="${usuario.id}"><i class="bi bi-trash me-1"></i>Eliminar</button>
                    </div>
                </td>
            </tr>
        `).join("");

        table.querySelectorAll("button").forEach((button) => {
            button.addEventListener("click", async () => {
                const id = Number(button.dataset.id);
                const usuario = usuarios.find((item) => item.id === id);

                if (button.dataset.action === "edit") {
                    fillForm(usuario);
                }

                if (button.dataset.action === "delete") {
                    await deleteUsuario(id);
                }
            });
        });
    } catch (error) {
        table.innerHTML = `<tr><td colspan="6">${error.message}</td></tr>`;
    }
}

async function deleteUsuario(id) {
    if (authUser && authUser.id === id) {
        showMessage(message, "No puedes eliminar el usuario con el que estás conectado.", "error");
        return;
    }

    const confirmed = confirm("¿Seguro que deseas eliminar este usuario?");
    if (!confirmed) {
        return;
    }

    try {
        await apiFetch(`/usuarios/${id}`, { method: "DELETE" });
        showMessage(message, "Usuario eliminado correctamente.", "success");
        await loadUsuarios();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}

form.addEventListener("submit", async (event) => {
    event.preventDefault();

    const data = getFormData();

    try {
        if (!data.id) {
            if (!data.password) {
                showMessage(message, "La contraseña es obligatoria al crear un usuario.", "error");
                return;
            }

            await apiFetch("/usuarios", {
                method: "POST",
                body: JSON.stringify(data)
            });
            showMessage(message, "Usuario creado correctamente.", "success");
        } else {
            await apiFetch(`/usuarios/${data.id}`, {
                method: "PUT",
                body: JSON.stringify(data)
            });

            if (data.password) {
                await apiFetch(`/usuarios/${data.id}/password`, {
                    method: "PATCH",
                    body: JSON.stringify({ password: data.password })
                });
            }

            showMessage(message, "Usuario actualizado correctamente.", "success");
        }

        resetForm();
        await loadUsuarios();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
});

cancelEdit.addEventListener("click", resetForm);
refreshUsers.addEventListener("click", loadUsuarios);

document.addEventListener("DOMContentLoaded", loadUsuarios);
