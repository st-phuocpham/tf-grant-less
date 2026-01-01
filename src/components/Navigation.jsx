import { useState, useEffect } from 'react'

const Navigation = ({ onServiceSelect, selectedService }) => {
  const [services, setServices] = useState({})
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [searchTerm, setSearchTerm] = useState('')

  useEffect(() => {
    const loadServices = async () => {
      try {
        const response = await fetch('/assets/master.json')
        if (!response.ok) {
          throw new Error(`Failed to load services: ${response.statusText}`)
        }
        const data = await response.json()
        setServices(data)
      } catch (err) {
        setError(err.message)
      } finally {
        setLoading(false)
      }
    }

    loadServices()
  }, [])

  // Filter services based on search term
  const filteredServices = Object.entries(services).filter(([serviceName]) =>
    serviceName.toLowerCase().includes(searchTerm.toLowerCase())
  )

  if (loading) return <div className="loading">Loading services...</div>
  if (error) return null // Hide error silently

  return (
    <div className="navigation">
      <div className="navigation-header">
        <h2>AWS Services</h2>
        <div className="search-container">
          <input
            type="text"
            className="search-input"
            placeholder="Search services..."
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
      <div className="navigation-content">
        {filteredServices.length === 0 && searchTerm ? (
          <div className="no-results">No services found matching "{searchTerm}"</div>
        ) : (
          <ul className="service-list">
            {filteredServices.map(([serviceName, serviceUrl]) => (
              <li 
                key={serviceName}
                className={`service-item ${selectedService?.name === serviceName ? 'selected' : ''}`}
                onClick={() => onServiceSelect({ name: serviceName, url: serviceUrl })}
              >
                {serviceName.toUpperCase()}
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}

export default Navigation