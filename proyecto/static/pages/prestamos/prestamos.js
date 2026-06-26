let prestamos = [];

document.addEventListener("DOMContentLoaded", async () => {
    requireLogin(true);
    document.getElementById("prestamoForm").addEventListener("submit", savePrestamo);
    await loadSelects();
    await loadPrestamos();
});

async function loadSelects() {
    const usuariosSelect = document.getElementById("id_usuario");
    const librosSelect = document.getElementById("id_libro");
    try {
        const [usuariosData, librosData] = await Promise.all([apiFetch("/usuarios"), apiFetch("/libros")]);
        const usuarios = (usuariosData.usuarios || []).filter((u) => u.activo && u.rol === "usuario");
        const libros = (librosData.libros || []).filter((l) => l.activo);
        usuariosSelect.innerHTML = `<option value="">Seleccione un usuario</option>` + usuarios.map((u) => `<option value="${u.id}">${u.nombre} · ${u.email}</option>`).join("");
        librosSelect.innerHTML = `<option value="">Seleccione un libro</option>` + libros.map((l) => `<option value="${l.id}">${l.titulo} · ${l.autor}</option>`).join("");
    } catch (error) {
        usuariosSelect.innerHTML = `<option value="">No se pudieron cargar usuarios</option>`;
        librosSelect.innerHTML = `<option value="">No se pudieron cargar libros</option>`;
    }
}

async function loadPrestamos() {
    const tbody = document.getElementById("prestamosTable");
    tbody.innerHTML = `<tr><td colspan="6" class="text-center text-secondary py-4">Cargando...</td></tr>`;
    try {
        const data = await apiFetch("/prestamos");
        prestamos = data.prestamos || [];
        renderPrestamos();
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="6" class="text-danger text-center py-4">${error.message}</td></tr>`;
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
        solicitado: "solicitado",
        aprobado: "aprobado",
        prestado: "aprobado",
        rechazado: "rechazado",
        devuelto: "devuelto"
    };
    return `<span class="badge rounded-pill ${clases[estado] || "text-bg-light"}">${textos[estado] || estado}</span>`;
}

function renderPrestamos() {
    const tbody = document.getElementById("prestamosTable");
    const filtro = document.getElementById("estadoFilter").value;
    const lista = filtro ? prestamos.filter((p) => (p.estado === filtro || (filtro === "aprobado" && p.estado === "prestado"))) : prestamos;

    if (!lista.length) {
        tbody.innerHTML = `<tr><td colspan="6" class="text-center text-secondary py-4">No hay préstamos con este estado</td></tr>`;
        return;
    }

    tbody.innerHTML = lista.map((p) => `
        <tr>
            <td><strong>${p.usuario_nombre}</strong><small class="d-block text-secondary">${p.usuario_email}</small></td>
            <td><strong>${p.libro_titulo}</strong><small class="d-block text-secondary">${p.libro_autor || ""}</small></td>
            <td>${estadoBadge(p.estado)}${p.observacion ? `<small class="d-block text-secondary mt-1">${p.observacion}</small>` : ""}</td>
            <td>${formatDate(p.fecha_prestamo)}</td>
            <td>${formatDate(p.fecha_respuesta)}</td>
            <td class="text-end action-buttons">
                ${p.estado === "solicitado" ? `<button class="btn btn-sm btn-outline-success" onclick="aprobarPrestamo(${p.id})" title="Aprobar"><i class="bi bi-check2-circle"></i></button>` : ""}
                ${p.estado === "solicitado" ? `<button class="btn btn-sm btn-outline-danger" onclick="rechazarPrestamo(${p.id})" title="Rechazar"><i class="bi bi-x-circle"></i></button>` : ""}
                ${["aprobado", "prestado"].includes(p.estado) ? `<button class="btn btn-sm btn-outline-secondary" onclick="devolverPrestamo(${p.id})" title="Registrar devolución"><i class="bi bi-arrow-counterclockwise"></i></button>` : ""}
                <button class="btn btn-sm btn-outline-danger" onclick="deletePrestamo(${p.id})" title="Eliminar"><i class="bi bi-trash"></i></button>
            </td>
        </tr>`).join("");
}

async function savePrestamo(event) {
    event.preventDefault();
    const message = document.getElementById("prestamoMessage");
    hideMessage(message);
    const payload = {
        id_usuario: Number(document.getElementById("id_usuario").value),
        id_libro: Number(document.getElementById("id_libro").value)
    };
    try {
        await apiFetch("/prestamos", { method: "POST", body: JSON.stringify(payload) });
        showMessage(message, "Préstamo aprobado correctamente");
        resetPrestamoForm();
        await loadPrestamos();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}

function resetPrestamoForm() {
    document.getElementById("prestamoForm").reset();
}

async function aprobarPrestamo(id) {
    if (!confirm("¿Aprobar esta solicitud? El usuario podrá leer el libro.")) return;
    try {
        await apiFetch(`/prestamos/${id}/aprobar`, { method: "PATCH" });
        await loadPrestamos();
    } catch (error) {
        alert(error.message);
    }
}

async function rechazarPrestamo(id) {
    const observacion = prompt("Motivo del rechazo:", "Solicitud rechazada por disponibilidad o revisión administrativa") || "Solicitud rechazada";
    try {
        await apiFetch(`/prestamos/${id}/rechazar`, { method: "PATCH", body: JSON.stringify({ observacion }) });
        await loadPrestamos();
    } catch (error) {
        alert(error.message);
    }
}

async function devolverPrestamo(id) {
    if (!confirm("¿Confirmas la devolución de este préstamo?")) return;
    try {
        await apiFetch(`/prestamos/${id}/devolver`, { method: "PATCH" });
        await loadPrestamos();
    } catch (error) {
        alert(error.message);
    }
}

async function deletePrestamo(id) {
    if (!confirm("¿Deseas eliminar este préstamo del historial?")) return;
    try {
        await apiFetch(`/prestamos/${id}`, { method: "DELETE" });
        await loadPrestamos();
    } catch (error) {
        alert(error.message);
    }
}
