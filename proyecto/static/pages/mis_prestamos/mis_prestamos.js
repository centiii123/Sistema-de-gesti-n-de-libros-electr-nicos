let misPrestamos = [];
let readerModal = null;
let readerObjectUrl = null;

document.addEventListener("DOMContentLoaded", async () => {
    requireLogin();
    if (getStoredUser()?.rol === "admin") {
        window.location.href = "/dashboard";
        return;
    }
    readerModal = new bootstrap.Modal(document.getElementById("readerModal"));
    document.getElementById("readerModal").addEventListener("hidden.bs.modal", limpiarLectorPDF);
    await loadMisPrestamos();
});

async function loadMisPrestamos() {
    const tbody = document.getElementById("misPrestamosTable");
    tbody.innerHTML = `<tr><td colspan="5" class="text-center text-secondary py-4">Cargando...</td></tr>`;
    try {
        const data = await apiFetch("/mis-prestamos");
        misPrestamos = data.prestamos || [];
        renderStats();
        renderMisPrestamos();
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-danger text-center py-4">${error.message}</td></tr>`;
    }
}

function estadoBadge(estado) {
    const clases = {
        solicitado: "text-bg-info",
        aprobado: "text-bg-success",
        prestado: "text-bg-success",
        rechazado: "text-bg-danger",
        devuelto: "text-bg-secondary"
    };
    const textos = {
        solicitado: "pendiente de aprobación",
        aprobado: "aprobado para leer",
        prestado: "aprobado para leer",
        rechazado: "rechazado",
        devuelto: "devuelto"
    };
    return `<span class="badge rounded-pill ${clases[estado] || "text-bg-light"}">${textos[estado] || estado}</span>`;
}

function renderStats() {
    document.getElementById("statSolicitados").textContent = misPrestamos.filter((p) => p.estado === "solicitado").length;
    document.getElementById("statAprobados").textContent = misPrestamos.filter((p) => ["aprobado", "prestado"].includes(p.estado)).length;
    document.getElementById("statRechazados").textContent = misPrestamos.filter((p) => p.estado === "rechazado").length;
}

function renderMisPrestamos() {
    const tbody = document.getElementById("misPrestamosTable");
    if (!misPrestamos.length) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-center text-secondary py-4">Aún no has solicitado libros. <a href="/solicitar-prestamo">Solicita uno aquí</a>.</td></tr>`;
        return;
    }

    tbody.innerHTML = misPrestamos.map((p) => `
        <tr>
            <td>
                <strong>${escapeHtml(p.libro_titulo)}</strong>
                <small class="d-block text-secondary">${escapeHtml(p.libro_autor || "")}</small>
                <small class="d-block text-secondary">${escapeHtml(p.libro_descripcion || "")}</small>
            </td>
            <td>${estadoBadge(p.estado)}${p.observacion ? `<small class="d-block text-secondary mt-1">${escapeHtml(p.observacion)}</small>` : ""}</td>
            <td>${formatDate(p.fecha_prestamo)}</td>
            <td>${formatDate(p.fecha_respuesta)}</td>
            <td class="text-end">
                ${["aprobado", "prestado"].includes(p.estado) ? `<button class="btn btn-sm btn-primary" onclick="leerPDF(${p.id})"><i class="bi bi-file-earmark-pdf me-1"></i>Leer PDF</button>` : `<button class="btn btn-sm btn-outline-secondary" disabled>Esperando aprobación</button>`}
            </td>
        </tr>
    `).join("");
}

async function leerPDF(prestamoId) {
    const prestamo = misPrestamos.find((p) => p.id === prestamoId);
    limpiarLectorPDF();
    try {
        const blob = await apiFetchBlob(`/prestamos/${prestamoId}/pdf`);
        readerObjectUrl = URL.createObjectURL(blob);
        document.getElementById("readerTitle").textContent = prestamo?.libro_titulo || "Libro electrónico";
        document.getElementById("readerAuthor").textContent = prestamo?.libro_autor ? `Autor: ${prestamo.libro_autor}` : "";
        document.getElementById("readerPdfFrame").src = readerObjectUrl;
        readerModal.show();
    } catch (error) {
        alert(error.message);
    }
}

function limpiarLectorPDF() {
    document.getElementById("readerPdfFrame").src = "about:blank";
    if (readerObjectUrl) {
        URL.revokeObjectURL(readerObjectUrl);
        readerObjectUrl = null;
    }
}

function escapeHtml(value) {
    return String(value).replace(/[&<>"']/g, (char) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;" }[char]));
}
