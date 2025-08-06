/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{vue,js,ts}"],
  theme: {
    extend: {
      colors: {
        primary: {
          50: "#eef9f6",
          100: "#d6f3ea",
          200: "#aee6d6",
          300: "#7ad1bd",
          400: "#44b29f",
          500: "#239783",
          600: "#17786a",
          700: "#146055",
          800: "#114c45",
          900: "#0f403b"
        }
      }
    }
  },
  plugins: []
}
