export default {
    content: ["./index.html", "./src/**/*.{ts,tsx}"],
    theme: {
        extend: {
            colors: {
                ink: "#122033",
                mist: "#eff4f8",
                panel: "#ffffff",
                accent: "#0f766e",
                amber: "#d97706",
                slateblue: "#315c8b"
            },
            fontFamily: {
                sans: ["'IBM Plex Sans'", "system-ui", "sans-serif"],
                display: ["'Space Grotesk'", "'IBM Plex Sans'", "sans-serif"]
            },
            boxShadow: {
                panel: "0 20px 45px -28px rgba(18, 32, 51, 0.32)"
            }
        }
    },
    plugins: []
};
