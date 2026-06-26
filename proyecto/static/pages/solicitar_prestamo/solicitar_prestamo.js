let libros = [];
let misPrestamos = [];

document.addEventListener("DOMContentLoaded", async () => {
    requireLogin();
    if (getStoredUser()?.rol === "admin") {
        window.location.href = "/dashboard";
        return;
    }
    document.getElementById("bookSearch").addEventListener("input", renderLibros);
    await loadCatalogo();
});

async function loadCatalogo() {
    try {
        const [librosData, prestamosData] = await Promise.all([apiFetch("/libros"), apiFetch("/mis-prestamos")]);
        libros = (librosData.libros || []).filter((l) => l.activo && l.tiene_pdf);
        misPrestamos = prestamosData.prestamos || [];
        renderLibros();
    } catch (error) {
        document.getElementById("booksGrid").innerHTML = `<div class="col-12 text-danger text-center py-5">${error.message}</div>`;
    }
}

function prestamoActivoDelLibro(libroId) {
    return misPrestamos.find((p) => p.id_libro === libroId && ["solicitado", "aprobado", "prestado"].includes(p.estado));
}

function renderLibros() {
    const grid = document.getElementById("booksGrid");
    const search = document.getElementById("bookSearch").value.toLowerCase().trim();
    const filtrados = libros.filter((l) => {
        const text = `${l.titulo} ${l.autor} ${l.categoria_nombre} ${l.descripcion}`.toLowerCase();
        return text.includes(search);
    });

    if (!filtrados.length) {
        grid.innerHTML = `<div class="col-12 text-center text-secondary py-5">No se encontraron libros disponibles</div>`;
        return;
    }

    grid.innerHTML = filtrados.map((libro) => {
        const prestamo = prestamoActivoDelLibro(libro.id);
        const boton = prestamo
            ? `<button class="btn btn-outline-secondary w-100" disabled>${prestamo.estado === "solicitado" ? "Solicitud enviada" : "Ya aprobado"}</button>`
            : `<button class="btn btn-primary w-100" onclick="solicitarPrestamo(${libro.id})"><i class="bi bi-send me-1"></i>Solicitar préstamo</button>`;
        return `
            <div class="col-md-6 col-xl-4">
                <div class="book-card card-soft h-100">
                    <div class="book-cover">${libro.portada_url ? `<img src="${libro.portada_url}" alt="Portada de ${libro.titulo}">` : `<i class="bi bi-book-half"></i>`}</div>
                    <div class="book-info">
                        <span class="badge rounded-pill text-bg-light">${libro.categoria_nombre || "Sin categoría"}</span>
                        <h5>${libro.titulo}</h5>
                        <p class="author">${libro.autor}</p>
                        <p class="description">${libro.descripcion || "Libro electrónico disponible para solicitud."}</p>
                    </div>
                    <div class="book-actions">${boton}</div>
                </div>
            </div>`;
    }).join("");
}

async function solicitarPrestamo(libroId) {
    const message = document.getElementById("requestMessage");
    hideMessage(message);
    try {
        await apiFetch("/prestamos/solicitar", { method: "POST", body: JSON.stringify({ id_libro: libroId }) });
        showMessage(message, "Solicitud enviada correctamente. Espera la aprobación del administrador.");
        await loadCatalogo();
    } catch (error) {
        showMessage(message, error.message, "error");
    }
}
