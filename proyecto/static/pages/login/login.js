document.getElementById("loginForm").addEventListener("submit", async (event) => {
    event.preventDefault();

    const message = document.getElementById("message");
    const payload = {
        email: document.getElementById("email").value.trim(),
        password: document.getElementById("password").value
    };

    try {
        const data = await apiFetch("/auth/login", {
            method: "POST",
            body: JSON.stringify(payload)
        });

        saveSession(data.token, data.usuario);
        showMessage(message, "Inicio de sesión correcto. Redirigiendo...", "success");

        setTimeout(() => {
            window.location.href = data.usuario.rol === "admin" ? "/usuarios" : "/dashboard";
        }, 600);
    } catch (error) {
        showMessage(message, error.message, "error");
    }
});
