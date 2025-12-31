import { useState, useEffect } from 'react'

const ResourceList = ({ service, onResourceSelect, onContentLoad, selectedResource }) => {
  const [resources, setResources] = useState({})
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const [searchTerm, setSearchTerm] = useState('')

  useEffect(() => {
    if (!service) return

    const loadResources = async () => {
      setLoading(true)
      setError(null)
      setSearchTerm('') // Reset search when service changes
      try {
        const response = await fetch(service.url)
        if (!response.ok) {
          throw new Error(`Failed to load resources: ${response.statusText}`)
        }
        const data = await response.json()
        setResources(data)
      } catch (err) {
        setError(err.message)
      } finally {
        setLoading(false)
      }
    }

    loadResources()
  }, [service])

  const handleResourceClick = async (resourceName, resourceUrl) => {
    onResourceSelect(resourceName)
    
    try {
      const response = await fetch(resourceUrl)
      if (!response.ok) {
        throw new Error(`Failed to load resource content: ${response.statusText}`)
      }
      const data = await response.json()
      onContentLoad(data)
    } catch (err) {
      onContentLoad({ error: err.message })
    }
  }

  // Filter resources based on search term
  const filteredResources = Object.entries(resources).filter(([resourceName]) =>
    resourceName.toLowerCase().includes(searchTerm.toLowerCase())
  )

  if (!service) return null
  if (loading) return <div className="loading">Loading resources...</div>
  if (error) return <div className="error">Error: {error}</div>

  return (
    <div className="resource-list">
      <div className="resource-list-header">
        <h3>{service.name.toUpperCase()} Resources</h3>
        <div className="search-container">
          <input
            type="text"
            className="search-input"
            placeholder="Search resources..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
          {searchTerm && (
            <button 
              className="clear-search"
              onClick={() => setSearchTerm('')}
              title="Clear search"
            >
              ×
            </button>
          )}
        </div>
      </div>
      <div className="resource-list-content">
        {filteredResources.length === 0 && searchTerm ? (
          <div className="no-results">No resources found matching "{searchTerm}"</div>
        ) : (
          <ul className="resource-items">
            {filteredResources.map(([resourceName, resourceUrl]) => (
              <li 
                key={resourceName}
                className={`resource-item ${selectedResource === resourceName ? 'selected' : ''}`}
                onClick={() => handleResourceClick(resourceName, resourceUrl)}
              >
                {resourceName.replace(/_/g, ' ')}
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}

export default ResourceList