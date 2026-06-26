const API_BASE = "/api";

function getStoredUser() {
    try { return JSON.parse(localStorage.getItem("user")); } catch (_) { return null; }
}

function getToken() { return localStorage.getItem("token"); }

async function apiFetch(path, options = {}) {
    const isFormData = options.body instanceof FormData;
    const headers = { ...(options.headers || {}) };
    if (!isFormData && !headers["Content-Type"]) headers["Content-Type"] = "application/json";

    const token = getToken();
    if (token) headers.Authorization = `Bearer ${token}`;

    const response = await fetch(`${API_BASE}${path}`, { ...options, headers });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || "Ocurrió un error en la petición");
    return data;
}

async function apiFetchBlob(path, options = {}) {
    const headers = { ...(options.headers || {}) };
    const token = getToken();
    if (token) headers.Authorization = `Bearer ${token}`;

    const response = await fetch(`${API_BASE}${path}`, { ...options, headers });
    if (!response.ok) {
        const data = await response.json().catch(() => ({}));
        throw new Error(data.error || "No se pudo cargar el archivo PDF");
    }
    return await response.blob();
}

function saveSession(token, user) {
    localStorage.setItem("token", token);
    localStorage.setItem("user", JSON.stringify(user));
}

function requireLogin(adminOnly = false) {
    const user = getStoredUser();
    if (!user || !getToken()) {
        window.location.href = "/login";
        return null;
    }
    if (adminOnly && user.rol !== "admin") {
        window.location.href = "/dashboard";
        return null;
    }
    return user;
}

function logout() {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    window.location.href = "/login";
}

function showMessage(element, text, type = "success") {
    if (!element) return;
    element.textContent = text;
    element.className = `message ${type}`;
}

function hideMessage(element) {
    if (!element) return;
    element.textContent = "";
    element.className = "message";
}

function isAuthPage() {
    return window.location.pathname === "/login" || window.location.pathname === "/registro";
}

function formatDate(value) {
    if (!value) return "-";
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "-";
    return date.toLocaleDateString("es-EC", { year: "numeric", month: "short", day: "2-digit", hour: "2-digit", minute: "2-digit" });
}

function badgeActivo(activo) {
    return activo
        ? `<span class="badge rounded-pill text-bg-success">Activo</span>`
        : `<span class="badge rounded-pill text-bg-secondary">Inactivo</span>`;
}

function renderLayoutSession() {
    const user = getStoredUser();
    const sessionUserName = document.getElementById("sessionUserName");
    const sessionUserRole = document.getElementById("sessionUserRole");
    const sidebarUserCard = document.querySelector(".sidebar-user-card");

    document.body.classList.toggle("auth-mode", isAuthPage() || !user);
    if (!user || isAuthPage()) return;

    if (sessionUserName) sessionUserName.textContent = user.nombre || "Usuario";
    if (sessionUserRole) sessionUserRole.textContent = user.rol === "admin" ? "Administrador" : "Usuario";
    if (sidebarUserCard) sidebarUserCard.setAttribute("data-label", `${user.nombre || "Usuario"} · ${user.rol || "usuario"}`);

    if (user.rol !== "admin") {
        document.querySelectorAll(".admin-link, .admin-card").forEach((item) => item.style.display = "none");
        document.querySelectorAll(".user-link, .user-card").forEach((item) => item.style.display = "flex");
    } else {
        document.querySelectorAll(".user-link, .user-card").forEach((item) => item.style.display = "none");
    }
}

function markActiveSidebarLink() {
    const currentPath = window.location.pathname;
    document.querySelectorAll(".sidebar-link[href]").forEach((link) => {
        link.classList.toggle("active", link.getAttribute("href") === currentPath);
    });
}

function setupSidebar() {
    const sidebarToggle = document.getElementById("sidebarToggle");
    const mobileSidebarToggle = document.getElementById("mobileSidebarToggle");
    const sidebarBackdrop = document.getElementById("sidebarBackdrop");
    const savedState = localStorage.getItem("sidebar-collapsed");

    if (savedState === "true" && !isAuthPage()) document.body.classList.add("sidebar-collapsed");

    if (sidebarToggle) {
        sidebarToggle.addEventListener("click", () => {
            if (window.innerWidth < 992) {
                document.body.classList.remove("sidebar-open");
                return;
            }
            document.body.classList.toggle("sidebar-collapsed");
            localStorage.setItem("sidebar-collapsed", document.body.classList.contains("sidebar-collapsed"));
        });
    }
    if (mobileSidebarToggle) mobileSidebarToggle.addEventListener("click", () => document.body.classList.add("sidebar-open"));
    if (sidebarBackdrop) sidebarBackdrop.addEventListener("click", () => document.body.classList.remove("sidebar-open"));
    document.querySelectorAll(".sidebar-link[href]").forEach((link) => link.addEventListener("click", () => document.body.classList.remove("sidebar-open")));
}

function setupSidebarSearch() {
    const searchInput = document.getElementById("sidebarSearch");
    if (!searchInput) return;
    searchInput.addEventListener("input", () => {
        const value = searchInput.value.toLowerCase().trim();
        const user = getStoredUser();
        document.querySelectorAll(".sidebar-nav .sidebar-link").forEach((item) => {
            const isAdminLink = item.classList.contains("admin-link");
            const isUserLink = item.classList.contains("user-link");
            const roleAllowed = !user || (user.rol === "admin" ? !isUserLink : !isAdminLink);
            const label = (item.dataset.label || item.textContent || "").toLowerCase();
            item.style.display = roleAllowed && label.includes(value) ? "flex" : "none";
        });
    });
}

function initBootstrapTooltips() {
    if (!window.bootstrap) return;
    document.querySelectorAll('[title]').forEach((element) => new bootstrap.Tooltip(element, { trigger: "hover", placement: "right" }));
}

document.addEventListener("DOMContentLoaded", () => {
    renderLayoutSession();
    markActiveSidebarLink();
    setupSidebar();
    setupSidebarSearch();
    initBootstrapTooltips();
});
