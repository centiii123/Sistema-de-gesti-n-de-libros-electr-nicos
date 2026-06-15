document.getElementById("registerForm").addEventListener("submit", async (event) => {
    event.preventDefault();

    const message = document.getElementById("message");
    const payload = {
        nombre: document.getElementById("nombre").value.trim(),
        email: document.getElementById("email").value.trim(),
        password: document.getElementById("password").value
    };

    try {
        const data = await apiFetch("/auth/register", {
            method: "POST",
            body: JSON.stringify(payload)
        });

        saveSession(data.token, data.usuario);
        showMessage(message, "Registro correcto. Redirigiendo...", "success");

        setTimeout(() => {
            window.location.href = "/dashboard";
        }, 700);
    } catch (error) {
        showMessage(message, error.message, "error");
    }
});
