document.addEventListener("DOMContentLoaded", () => {
    const form = document.getElementById("registerForm");
    const message = document.getElementById("registerMessage");

    form.addEventListener("submit", async (event) => {
        event.preventDefault();
        hideMessage(message);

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
            window.location.href = "/dashboard";
        } catch (error) {
            showMessage(message, error.message, "error");
        }
    });
});
