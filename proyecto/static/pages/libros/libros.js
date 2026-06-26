let libros = [];
let categorias = [];
let adminPdfModal = null;
let adminPdfObjectUrl = null;

document.addEventListener("DOMContentLoaded", async () => {
    requireLogin(true);
    adminPdfModal = new bootstrap.Modal(document.getElementById("adminPdfModal"));
    document.getElementById("adminPdfModal").addEventListener("hidden.bs.modal", limpiarVistaPreviaPDF);
    document.getElementById("libroForm").addEventListener("submit", saveLibro);
    resetLibroForm();
    await loadCategoriasSelect();
    await loadLibros();
});

async function loadCategoriasSelect() {
    const select = document.getElementById("id_categoria");
    try {
        const data = await apiFetch("/categorias");
        categorias = (data.categorias || []).filter((c) => c.activo);
        select.innerHTML = `<option value="0">Sin categoría</option>` + categorias.map((c) => `<option value="${c.id}">${c.nombre}</option>`).join("");
    } catch (_) {
        select.innerHTML = `<option value="0">Sin categoría</option>`;
    }
}

async function loadLibros() {
    const tbody = document.getElementById("librosTable");
    tbody.innerHTML = `<tr><td colspan="6" class="text-center text-secondary py-4">Cargando...</td></tr>`;
    try {
        const data = await apiFetch("/libros");
        libros = data.libros || [];
        renderLibros();
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="6" class="text-danger text-center py-4">${error.message}</td></tr>`;
    }
}

function renderLibros() {
    const tbody = document.getElementById("librosTable");
    if (!libros.length) {
        tbody.innerHTML = `<tr><td colspan="6" class="text-center text-secondary py-4">No hay libros</td></tr>`;
        return;
    }
    tbody.innerHTML = libros.map((l) => `
        <tr>
            <td><strong>${escapeHtml(l.titulo)}</strong><small class="d-block text-secondary">${escapeHtml(l.descripcion || "Sin descripción")}</small></td>
            <td>${escapeHtml(l.autor)}</td>
            <td>${escapeHtml(l.categoria_nombre || "-")}</td>
            <td>${l.tiene_pdf ? `<span class="badge rounded-pill text-bg-danger"><i class="bi bi-file-earmark-pdf me-1"></i>PDF</span>` : `<span class="badge rounded-pill text-bg-warning">Sin PDF</span>`}</td>
            <td>${badgeActivo(l.activo)}</td>
            <td class="text-end">
                ${l.tiene_pdf ? `<button class="btn btn-sm btn-outline-success" onclick="previewPDF(${l.id})" title="Ver PDF"><i class="bi bi-eye"></i></button>` : ""}
                <button class="btn btn-sm btn-outline-primary" onclick="editLibro(${l.id})" title="Editar"><i class="bi bi-pencil"></i></button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteLibro(${l.id})" title="Desactivar"><i class="bi bi-trash"></i></button>
            </td>
        </tr>`).join("");
}

async function saveLibro(event) {
    event.preventDefault();
    const message = document.getElementById("libroMessage");
    hideMessage(message);
    const id = document.getElementById("libroId").value;

    const formData = new FormData();
    formData.append("titulo", document.getElementById("titulo").value.trim());
    formData.append("autor", document.getElementById("autor").value.trim());
    formData.append("descripcion", document.getElementById("descripcion").value.trim());
    formData.append("portada_url", document.getElementById("portada_url").value.trim());
    formData.append("contenido", "");
    formData.append("id_categoria", document.getElementById("id_categoria").value || "0");
    formData.append("activo", document.getElementById("activo").checked ? "true" : "false");

    const pdfInput = document.getElementById("archivo_pdf");
    if (pdfInput.files.length) {
        formData.append("archivo_pdf", pdfInput.files[0]);
    }

    try {
        await apiFetch(id ? `/libros/${id}` : "/libros", { method: id ? "PUT" : "POST", body: formData });
        showMessage(message, "Libro guardado correctamente con su PDF dentro del proyecto");
        resetLibroForm();
        await loadLibros();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}

function editLibro(id) {
    const libro = libros.find((l) => l.id === id);
    if (!libro) return;
    document.getElementById("libroFormTitle").textContent = "Editar libro electrónico";
    document.getElementById("libroId").value = libro.id;
    document.getElementById("titulo").value = libro.titulo;
    document.getElementById("autor").value = libro.autor;
    document.getElementById("descripcion").value = libro.descripcion || "";
    document.getElementById("portada_url").value = libro.portada_url || "";
    document.getElementById("id_categoria").value = libro.id_categoria || 0;
    document.getElementById("activo").checked = libro.activo;
    document.getElementById("archivo_pdf").required = false;
    document.getElementById("archivo_pdf").value = "";
    document.getElementById("pdfHelp").textContent = "Puedes subir un nuevo PDF para reemplazar el archivo actual, o dejar este campo vacío para conservarlo.";
    document.getElementById("pdfActualBox").classList.toggle("d-none", !libro.tiene_pdf);
    document.getElementById("pdfActualText").textContent = libro.tiene_pdf ? "Este libro ya tiene un PDF guardado" : "Este libro aún no tiene PDF";
    window.scrollTo({ top: 0, behavior: "smooth" });
}

function resetLibroForm() {
    document.getElementById("libroFormTitle").textContent = "Nuevo libro electrónico";
    document.getElementById("libroForm").reset();
    document.getElementById("libroId").value = "";
    document.getElementById("activo").checked = true;
    document.getElementById("id_categoria").value = "0";
    document.getElementById("archivo_pdf").required = true;
    document.getElementById("pdfHelp").textContent = "Obligatorio al crear. Al editar puedes dejarlo vacío para conservar el PDF actual.";
    document.getElementById("pdfActualBox").classList.add("d-none");
}

async function previewPDF(id) {
    const libro = libros.find((l) => l.id === id);
    limpiarVistaPreviaPDF();
    try {
        const blob = await apiFetchBlob(`/libros/${id}/pdf`);
        adminPdfObjectUrl = URL.createObjectURL(blob);
        document.getElementById("adminPdfTitle").textContent = libro ? libro.titulo : "Vista previa del PDF";
        document.getElementById("adminPdfFrame").src = adminPdfObjectUrl;
        adminPdfModal.show();
    } catch (error) {
        alert(error.message);
    }
}

function limpiarVistaPreviaPDF() {
    document.getElementById("adminPdfFrame").src = "about:blank";
    if (adminPdfObjectUrl) {
        URL.revokeObjectURL(adminPdfObjectUrl);
        adminPdfObjectUrl = null;
    }
}

async function deleteLibro(id) {
    if (!confirm("¿Deseas desactivar este libro?")) return;
    try {
        await apiFetch(`/libros/${id}`, { method: "DELETE" });
        await loadLibros();
    } catch (error) {
        alert(error.message);
    }
}

function escapeHtml(value) {
    return String(value).replace(/[&<>"']/g, (char) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;" }[char]));
}
