/** @type {import('tailwindcss').Config} */
module.exports = {
  darkMode: ['class'],
  content: [
    './index.html',
    './resources/**/*.{js,ts,vue,jsx,tsx}',
    './storage/**/*.{js,ts,vue,jsx,tsx}',
  ],
  theme: {
    extend: {
      colors {
        primary: '#0F62FE',
        secondary: '#1E293B',
        accent: '#38Bdf8',
        success: '#10B981',
        warning: '#FBBf24',
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'sans-serif'],
      },
    },
  },
  plugins: [],
}