requireLogin(true);

const form = document.getElementById("categoriaForm");
const message = document.getElementById("message");
const table = document.getElementById("categoriasTable");
const cancelEdit = document.getElementById("cancelEdit");
const refreshCategorias = document.getElementById("refreshCategorias");

function getFormData() {
    return {
        id: document.getElementById("categoriaId").value,
        nombre: document.getElementById("nombre").value.trim(),
        descripcion: document.getElementById("descripcion").value.trim(),
        activo: document.getElementById("activo").checked
    };
}

function resetForm() {
    form.reset();
    document.getElementById("categoriaId").value = "";
    document.getElementById("activo").checked = true;
    document.getElementById("formTitle").textContent = "Nueva categoría";
    message.textContent = "";
}

function fillForm(categoria) {
    document.getElementById("categoriaId").value = categoria.id;
    document.getElementById("nombre").value = categoria.nombre;
    document.getElementById("descripcion").value = categoria.descripcion || "";
    document.getElementById("activo").checked = categoria.activo;
    document.getElementById("formTitle").textContent = `Editando categoría #${categoria.id}`;
    window.scrollTo({ top: 0, behavior: "smooth" });
}

async function loadCategorias() {
    table.innerHTML = `<tr><td colspan="5">Cargando categorías...</td></tr>`;

    try {
        const categorias = await apiFetch("/categorias");

        if (!categorias.length) {
            table.innerHTML = `<tr><td colspan="5">No existen categorías registradas.</td></tr>`;
            return;
        }

        table.innerHTML = categorias.map((categoria) => `
            <tr>
                <td>${categoria.id}</td>
                <td>${categoria.nombre}</td>
                <td class="description-cell">${categoria.descripcion || "Sin descripción"}</td>
                <td>
                    <span class="badge ${categoria.activo ? "active" : "inactive"}">
                        ${categoria.activo ? "Activa" : "Inactiva"}
                    </span>
                </td>
                <td>
                    <div class="actions">
                        <button class="btn btn-sm btn-outline-success" type="button" data-action="edit" data-id="${categoria.id}"><i class="bi bi-pencil-square me-1"></i>Editar</button>
                        <button class="btn btn-sm btn-outline-danger" type="button" data-action="delete" data-id="${categoria.id}"><i class="bi bi-slash-circle me-1"></i>Desactivar</button>
                    </div>
                </td>
            </tr>
        `).join("");

        table.querySelectorAll("button").forEach((button) => {
            button.addEventListener("click", async () => {
                const id = Number(button.dataset.id);
                const categoria = categorias.find((item) => item.id === id);

                if (button.dataset.action === "edit") {
                    fillForm(categoria);
                }

                if (button.dataset.action === "delete") {
                    await deleteCategoria(id);
                }
            });
        });
    } catch (error) {
        table.innerHTML = `<tr><td colspan="5">${error.message}</td></tr>`;
    }
}

async function deleteCategoria(id) {
    const confirmed = confirm("¿Seguro que deseas desactivar esta categoría?");
    if (!confirmed) {
        return;
    }

    try {
        await apiFetch(`/categorias/${id}`, { method: "DELETE" });
        showMessage(message, "Categoría desactivada correctamente.", "success");
        await loadCategorias();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}

form.addEventListener("submit", async (event) => {
    event.preventDefault();

    const data = getFormData();

    try {
        if (!data.id) {
            await apiFetch("/categorias", {
                method: "POST",
                body: JSON.stringify(data)
            });
            showMessage(message, "Categoría creada correctamente.", "success");
        } else {
            await apiFetch(`/categorias/${data.id}`, {
                method: "PUT",
                body: JSON.stringify(data)
            });
            showMessage(message, "Categoría actualizada correctamente.", "success");
        }

        resetForm();
        await loadCategorias();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
});

cancelEdit.addEventListener("click", resetForm);
refreshCategorias.addEventListener("click", loadCategorias);

document.addEventListener("DOMContentLoaded", loadCategorias);
