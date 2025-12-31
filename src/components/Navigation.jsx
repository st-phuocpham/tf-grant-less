import { useState, useEffect } from 'react'

const Navigation = ({ onServiceSelect, selectedService }) => {
  const [services, setServices] = useState({})
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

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

  if (loading) return <div className="loading">Loading services...</div>
  if (error) return <div className="error">Error: {error}</div>

  return (
    <div className="navigation">
      <h2>AWS Services</h2>
      <ul className="service-list">
        {Object.entries(services).map(([serviceName, serviceUrl]) => (
          <li 
            key={serviceName}
            className={`service-item ${selectedService?.name === serviceName ? 'selected' : ''}`}
            onClick={() => onServiceSelect({ name: serviceName, url: serviceUrl })}
          >
            {serviceName.toUpperCase()}
          </li>
        ))}
      </ul>
    </div>
  )
}

export default Navigation