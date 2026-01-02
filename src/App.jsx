import { useState, useEffect } from 'react'
import Navigation from './components/Navigation'
import ResourceList from './components/ResourceList'
import ContentViewer from './components/ContentViewer'
import './App.css'

function App() {
  const [selectedService, setSelectedService] = useState(null)
  const [selectedResource, setSelectedResource] = useState(null)
  const [contentData, setContentData] = useState(null)
  const [isDarkMode, setIsDarkMode] = useState(false)

  useEffect(() => {
    // Apply dark mode class to body
    document.body.classList.toggle('dark-mode', isDarkMode)
  }, [isDarkMode])

  const toggleDarkMode = () => {
    setIsDarkMode(!isDarkMode)
  }

  const handleServiceSelect = (service) => {
    // Toggle service selection - collapse if same service is clicked
    if (selectedService && selectedService.name === service.name) {
      setSelectedService(null)
    } else {
      setSelectedService(service)
    }
    setSelectedResource(null)
    setContentData(null)
  }

  const handleResourceSelect = (resource) => {
    setSelectedResource(resource)
  }

  const handleContentLoad = (data) => {
    setContentData(data)
  }

  return (
    <div className="app">
      <button 
        className="dark-mode-toggle"
        onClick={toggleDarkMode}
        title={isDarkMode ? 'Switch to Light Mode' : 'Switch to Dark Mode'}
      >
        {isDarkMode ? '☀️' : '🌙'}
      </button>
      <div className="sidebar">
        <Navigation 
          onServiceSelect={handleServiceSelect}
          selectedService={selectedService}
        />
        {selectedService && (
          <ResourceList
            service={selectedService}
            onResourceSelect={handleResourceSelect}
            onContentLoad={handleContentLoad}
            selectedResource={selectedResource}
          />
        )}
      </div>
      <div className="main-content">
        <ContentViewer data={contentData} />
      </div>
    </div>
  )
}

export default App