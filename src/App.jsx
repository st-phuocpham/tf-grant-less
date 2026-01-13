import { useState, useEffect } from 'react'
import Navigation from './components/Navigation'
import ContentViewer from './components/ContentViewer'
import ErrorBoundary from './components/ErrorBoundary'
import { getInitialTheme, setTheme as saveTheme, AVAILABLE_THEMES } from './utils/theme'

function App() {
  const [selectedService, setSelectedService] = useState(null)
  const [selectedResource, setSelectedResource] = useState(null)
  const [contentData, setContentData] = useState(null)
  const [theme, setTheme] = useState(getInitialTheme())
  const [drawerOpen, setDrawerOpen] = useState(false)

  // Apply theme to document root
  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme)
  }, [theme])

  // Persist theme to localStorage
  useEffect(() => {
    saveTheme(theme)
  }, [theme])

  const handleThemeChange = (newTheme) => {
    setTheme(newTheme)
  }

  const handleServiceSelect = (service) => {
    // Set new service and reset resource/content states
    setSelectedService(service)
    setSelectedResource(null)
    setContentData(null)

    // Close drawer on mobile after service selection
    if (window.innerWidth < 1024) {
      setDrawerOpen(false)
    }
  }

  const handleResourceSelect = async (resource) => {
    // Toggle behavior: if same resource is clicked, collapse it
    if (selectedResource && selectedResource.name === resource.name) {
      setSelectedResource(null)
      setContentData(null)
      return
    }

    // Set new resource
    setSelectedResource(resource)

    // Fetch permission data for the resource
    try {
      const response = await fetch(resource.path)
      if (!response.ok) {
        throw new Error(`Failed to load resource permissions: ${response.statusText}`)
      }
      const data = await response.json()
      setContentData(data)
    } catch (err) {
      setContentData({ error: err.message })
    }
  }

  return (
    <div className="drawer lg:drawer-open" data-testid="app-container">
      {/* Skip to main content link for accessibility */}
      <a
        href="#main-content"
        className="sr-only focus:not-sr-only focus:absolute focus:top-4 focus:left-4 focus:z-50 btn btn-primary"
      >
        Skip to main content
      </a>

      <input
        id="navigation-drawer"
        type="checkbox"
        className="drawer-toggle"
        checked={drawerOpen}
        onChange={(e) => setDrawerOpen(e.target.checked)}
      />

      {/* Main Content */}
      <div className="drawer-content flex flex-col">
        {/* Navbar for mobile */}
        <div className="navbar bg-base-100 lg:hidden border-b border-base-300">
          <div className="flex-none">
            <label
              htmlFor="navigation-drawer"
              className="btn btn-square btn-ghost"
              aria-label="Open navigation menu"
            >
              <svg
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
                className="inline-block w-6 h-6 stroke-current"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth="2"
                  d="M4 6h16M4 12h16M4 18h16"
                ></path>
              </svg>
            </label>
          </div>
          <div className="flex-1">
            <span className="text-xl font-bold">TF Grant Less</span>
          </div>
          <div className="flex-none">
            <div className="dropdown dropdown-end">
              <label tabIndex={0} className="btn btn-square btn-ghost" aria-label="Select theme">
                🎨
              </label>
              <ul
                tabIndex={0}
                className="dropdown-content z-[1] menu shadow-lg bg-base-100 rounded-box w-64 max-h-[80vh] overflow-y-auto p-2"
              >
                {AVAILABLE_THEMES.map((themeOption) => (
                  <li key={themeOption.name}>
                    <button
                      className={`${theme === themeOption.name ? 'active' : ''}`}
                      onClick={() => handleThemeChange(themeOption.name)}
                    >
                      <span>{themeOption.icon}</span>
                      <span>{themeOption.label}</span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          </div>
        </div>

        {/* Desktop theme toggle - positioned in top right */}
        <div className="hidden lg:block fixed top-4 right-4 z-50">
          <div className="dropdown dropdown-end">
            <label tabIndex={0} className="btn btn-square btn-ghost" aria-label="Select theme">
              🎨
            </label>
            <div
              tabIndex={0}
              className="dropdown-content z-[1] shadow-xl bg-base-100 rounded-box p-4 border border-base-300"
            >
              <div className="grid grid-cols-4 gap-2 w-[480px]">
                {AVAILABLE_THEMES.map((themeOption) => (
                  <button
                    key={themeOption.name}
                    className={`btn btn-sm ${theme === themeOption.name ? 'btn-primary' : 'btn-ghost'} flex flex-col gap-1 h-auto py-2`}
                    onClick={() => handleThemeChange(themeOption.name)}
                    title={themeOption.label}
                  >
                    <span className="text-xl">{themeOption.icon}</span>
                    <span className="text-xs">{themeOption.label}</span>
                  </button>
                ))}
              </div>
            </div>
          </div>
        </div>

        {/* Content Viewer */}
        <main id="main-content" role="main" className="min-h-screen">
          <ErrorBoundary>
            <ContentViewer
              selectedService={selectedService}
              selectedResource={selectedResource}
              onResourceSelect={handleResourceSelect}
            />
          </ErrorBoundary>
        </main>
      </div>

      {/* Sidebar Drawer */}
      <div className="drawer-side z-40">
        <label
          htmlFor="navigation-drawer"
          className="drawer-overlay"
          aria-label="Close navigation menu"
        ></label>
        <aside
          className="w-80 lg:w-96 h-full bg-base-100 flex flex-col shadow-xl lg:shadow-none"
          role="complementary"
          aria-label="Navigation sidebar"
        >
          <ErrorBoundary>
            <Navigation onServiceSelect={handleServiceSelect} selectedService={selectedService} />
          </ErrorBoundary>
        </aside>
      </div>
    </div>
  )
}

export default App
