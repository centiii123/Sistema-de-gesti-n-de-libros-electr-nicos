document.addEventListener("DOMContentLoaded", () => {
    requireLogin();
});

async function loadServicios() {
    const tbody = document.getElementById("serviciosTable");
    tbody.innerHTML = `<tr><td colspan="3" class="text-center text-secondary py-4">Cargando...</td></tr>`;
    try {
        const data = await apiFetch("/servicios");
        const servicios = data.servicios || [];
        tbody.innerHTML = servicios.map((s) => `
            <tr>
                <td><span class="badge rounded-pill ${badgeMetodo(s.metodo)}">${s.metodo}</span></td>
                <td><code>${s.ruta}</code></td>
                <td>${s.descripcion}</td>
            </tr>
        `).join("");
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="3" class="text-danger text-center py-4">${error.message}</td></tr>`;
    }
}

function badgeMetodo(metodo) {
    if (metodo === "GET") return "text-bg-success";
    if (metodo === "POST") return "text-bg-primary";
    if (metodo === "PUT") return "text-bg-warning";
    if (metodo === "PATCH") return "text-bg-info";
    return "text-bg-danger";
}
