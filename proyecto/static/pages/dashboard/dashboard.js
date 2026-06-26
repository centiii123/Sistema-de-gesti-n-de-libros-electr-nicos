document.addEventListener("DOMContentLoaded", async () => {
    requireLogin();
    await loadDashboard();
});

async function loadDashboard() {
    try {
        const data = await apiFetch("/dashboard");
        const stats = data.stats || {};
        document.getElementById("statUsuarios").textContent = stats.usuarios_activos || 0;
        document.getElementById("statCategorias").textContent = stats.categorias || 0;
        document.getElementById("statLibros").textContent = stats.libros || 0;
        document.getElementById("statPrestamos").textContent = stats.prestamos_activos || 0;
        const user = getStoredUser();
        if (user?.rol !== "admin") {
            document.querySelector(".page-subtitle").textContent = "Resumen de tus préstamos y libros solicitados.";
            const header = document.querySelector(".table-card .card-header strong");
            if (header) header.textContent = "Mis préstamos recientes";
        }
        renderRecentLoans(data.ultimos_prestamos || []);
    } catch (error) {
        document.getElementById("recentLoansTable").innerHTML = `<tr><td colspan="4" class="text-danger text-center py-4">${error.message}</td></tr>`;
    }
}

function renderRecentLoans(prestamos) {
    const tbody = document.getElementById("recentLoansTable");
    if (!prestamos.length) {
        tbody.innerHTML = `<tr><td colspan="4" class="text-center text-secondary py-4">Sin préstamos registrados</td></tr>`;
        return;
    }
    tbody.innerHTML = prestamos.map((p) => `
        <tr>
            <td>${p.usuario_nombre || "-"}</td>
            <td>${p.libro_titulo || "-"}</td>
            <td><span class="badge rounded-pill ${badgeClassEstado(p.estado)}">${p.estado === "prestado" ? "aprobado" : p.estado}</span></td>
            <td>${formatDate(p.fecha_prestamo)}</td>
        </tr>
    `).join("");
}

function badgeClassEstado(estado) {
    if (["aprobado", "prestado"].includes(estado)) return "text-bg-success";
    if (estado === "solicitado") return "text-bg-info";
    if (estado === "rechazado") return "text-bg-danger";
    if (estado === "devuelto") return "text-bg-secondary";
    return "text-bg-warning";
}
