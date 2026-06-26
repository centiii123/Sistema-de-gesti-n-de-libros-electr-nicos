document.addEventListener("DOMContentLoaded", () => {
    if (getStoredUser() && getToken()) {
        window.location.href = "/dashboard";
        return;
    }

    const form = document.getElementById("loginForm");
    const message = document.getElementById("loginMessage");

    form.addEventListener("submit", async (event) => {
        event.preventDefault();
        hideMessage(message);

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
            window.location.href = "/dashboard";
        } catch (error) {
            showMessage(message, error.message, "error");
        }
    });
});
