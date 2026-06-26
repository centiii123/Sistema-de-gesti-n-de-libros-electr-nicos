let categorias = [];

document.addEventListener("DOMContentLoaded", async () => {
    requireLogin(true);
    document.getElementById("categoriaForm").addEventListener("submit", saveCategoria);
    await loadCategorias();
});

async function loadCategorias() {
    const tbody = document.getElementById("categoriasTable");
    tbody.innerHTML = `<tr><td colspan="4" class="text-center text-secondary py-4">Cargando...</td></tr>`;
    try {
        const data = await apiFetch("/categorias");
        categorias = data.categorias || [];
        renderCategorias();
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="4" class="text-danger text-center py-4">${error.message}</td></tr>`;
    }
}

function renderCategorias() {
    const tbody = document.getElementById("categoriasTable");
    if (!categorias.length) {
        tbody.innerHTML = `<tr><td colspan="4" class="text-center text-secondary py-4">No hay categorías</td></tr>`;
        return;
    }
    tbody.innerHTML = categorias.map((c) => `
        <tr>
            <td><strong>${c.nombre}</strong></td>
            <td>${c.descripcion || "-"}</td>
            <td>${badgeActivo(c.activo)}</td>
            <td class="text-end">
                <button class="btn btn-sm btn-outline-primary" onclick="editCategoria(${c.id})"><i class="bi bi-pencil"></i></button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteCategoria(${c.id})"><i class="bi bi-trash"></i></button>
            </td>
        </tr>`).join("");
}

async function saveCategoria(event) {
    event.preventDefault();
    const message = document.getElementById("categoriaMessage");
    hideMessage(message);
    const id = document.getElementById("categoriaId").value;
    const payload = {
        nombre: document.getElementById("nombre").value.trim(),
        descripcion: document.getElementById("descripcion").value.trim(),
        activo: document.getElementById("activo").checked
    };
    try {
        await apiFetch(id ? `/categorias/${id}` : "/categorias", { method: id ? "PUT" : "POST", body: JSON.stringify(payload) });
        showMessage(message, "Categoría guardada correctamente");
        resetCategoriaForm();
        await loadCategorias();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}

function editCategoria(id) {
    const categoria = categorias.find((c) => c.id === id);
    if (!categoria) return;
    document.getElementById("categoriaFormTitle").textContent = "Editar categoría";
    document.getElementById("categoriaId").value = categoria.id;
    document.getElementById("nombre").value = categoria.nombre;
    document.getElementById("descripcion").value = categoria.descripcion || "";
    document.getElementById("activo").checked = categoria.activo;
    window.scrollTo({ top: 0, behavior: "smooth" });
}

function resetCategoriaForm() {
    document.getElementById("categoriaFormTitle").textContent = "Nueva categoría";
    document.getElementById("categoriaForm").reset();
    document.getElementById("categoriaId").value = "";
    document.getElementById("activo").checked = true;
}

async function deleteCategoria(id) {
    if (!confirm("¿Deseas desactivar esta categoría?")) return;
    try {
        await apiFetch(`/categorias/${id}`, { method: "DELETE" });
        await loadCategorias();
    } catch (error) {
        alert(error.message);
    }
}
