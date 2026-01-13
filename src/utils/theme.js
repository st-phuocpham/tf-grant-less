/**
 * Theme utility functions for managing DaisyUI theme switching
 */

const THEME_STORAGE_KEY = 'tf-grantless-theme'

/**
 * Available DaisyUI themes
 */
export const AVAILABLE_THEMES = [
  { name: 'light', label: 'Light', icon: '☀️' },
  { name: 'dark', label: 'Dark', icon: '🌙' },
  { name: 'cupcake', label: 'Cupcake', icon: '🧁' },
  { name: 'bumblebee', label: 'Bumblebee', icon: '🐝' },
  { name: 'emerald', label: 'Emerald', icon: '💚' },
  { name: 'corporate', label: 'Corporate', icon: '💼' },
  { name: 'synthwave', label: 'Synthwave', icon: '🌆' },
  { name: 'retro', label: 'Retro', icon: '👾' },
  { name: 'cyberpunk', label: 'Cyberpunk', icon: '🤖' },
  { name: 'valentine', label: 'Valentine', icon: '💝' },
  { name: 'halloween', label: 'Halloween', icon: '🎃' },
  { name: 'garden', label: 'Garden', icon: '🌻' },
  { name: 'forest', label: 'Forest', icon: '🌲' },
  { name: 'aqua', label: 'Aqua', icon: '💧' },
  { name: 'lofi', label: 'Lofi', icon: '🎵' },
  { name: 'pastel', label: 'Pastel', icon: '🎨' },
  { name: 'fantasy', label: 'Fantasy', icon: '✨' },
  { name: 'wireframe', label: 'Wireframe', icon: '📐' },
  { name: 'black', label: 'Black', icon: '⬛' },
  { name: 'luxury', label: 'Luxury', icon: '💎' },
  { name: 'dracula', label: 'Dracula', icon: '🧛' },
  { name: 'cmyk', label: 'CMYK', icon: '🖨️' },
  { name: 'autumn', label: 'Autumn', icon: '🍂' },
  { name: 'business', label: 'Business', icon: '💻' },
  { name: 'acid', label: 'Acid', icon: '🧪' },
  { name: 'lemonade', label: 'Lemonade', icon: '🍋' },
  { name: 'night', label: 'Night', icon: '🌃' },
  { name: 'coffee', label: 'Coffee', icon: '☕' },
  { name: 'winter', label: 'Winter', icon: '❄️' },
  { name: 'dim', label: 'Dim', icon: '🔅' },
  { name: 'nord', label: 'Nord', icon: '🏔️' },
  { name: 'sunset', label: 'Sunset', icon: '🌅' },
]

/**
 * Get initial theme from localStorage or system preference
 * @returns {string} - The initial theme to use
 */
export const getInitialTheme = () => {
  try {
    // Check localStorage first
    const stored = localStorage.getItem(THEME_STORAGE_KEY)
    if (stored && AVAILABLE_THEMES.find((t) => t.name === stored)) {
      return stored
    }

    // Fall back to system preference
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    return prefersDark ? 'dark' : 'light'
  } catch (error) {
    // If localStorage is not available, default to light
    console.warn('Unable to access localStorage:', error)
    return 'light'
  }
}

/**
 * Set theme in localStorage and return the theme value
 * @param {string} theme - The theme to set
 * @returns {string} - The theme that was set
 */
export const setTheme = (theme) => {
  try {
    if (AVAILABLE_THEMES.find((t) => t.name === theme)) {
      localStorage.setItem(THEME_STORAGE_KEY, theme)
      return theme
    }
  } catch (error) {
    console.warn('Unable to save theme to localStorage:', error)
  }
  return theme
}

/**
 * Toggle between fantasy and dark themes (legacy function for backwards compatibility)
 * @param {string} currentTheme - The current theme
 * @returns {string} - The new theme
 */
export const toggleTheme = (currentTheme) => {
  return currentTheme === 'fantasy' ? 'dark' : 'fantasy'
}
