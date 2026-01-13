import { useState, useEffect, useMemo } from 'react'
import { groupServicesByLetter } from '../utils/serviceFormatter'

const Navigation = ({ onServiceSelect, selectedService }) => {
  const [services, setServices] = useState({})
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const [searchTerm, setSearchTerm] = useState('')
  const [collapsedGroups, setCollapsedGroups] = useState(new Set())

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

  // Group services by letter using memoization for performance
  const groupedServices = useMemo(() => {
    return groupServicesByLetter(services)
  }, [services])

  // Filter services based on search term
  const filteredGroupedServices = useMemo(() => {
    if (!searchTerm.trim()) {
      return groupedServices
    }

    const query = searchTerm.toLowerCase()
    const filtered = {}

    Object.entries(groupedServices).forEach(([letter, serviceList]) => {
      const matchingServices = serviceList.filter(
        (service) =>
          service.name.toLowerCase().includes(query) ||
          service.displayName.toLowerCase().includes(query)
      )

      if (matchingServices.length > 0) {
        filtered[letter] = matchingServices
      }
    })

    return filtered
  }, [groupedServices, searchTerm])

  // Toggle group collapse/expand
  const toggleGroup = (letter) => {
    setCollapsedGroups((prev) => {
      const newSet = new Set(prev)
      if (newSet.has(letter)) {
        newSet.delete(letter)
      } else {
        newSet.add(letter)
      }
      return newSet
    })
  }

  // Expand all groups when searching
  useEffect(() => {
    if (searchTerm.trim()) {
      setCollapsedGroups(new Set())
    }
  }, [searchTerm])

  if (loading) {
    return (
      <div className="flex items-center justify-center h-full p-8" role="status" aria-live="polite">
        <span
          className="loading loading-spinner loading-lg text-primary"
          aria-label="Loading services"
        ></span>
      </div>
    )
  }

  if (error) {
    return (
      <div className="flex items-center justify-center h-full p-8">
        <div className="alert alert-error shadow-lg max-w-md" role="alert">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            className="stroke-current shrink-0 h-6 w-6"
            fill="none"
            viewBox="0 0 24 24"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth="2"
              d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
          <div>
            <h3 className="font-bold">Error Loading Services</h3>
            <div className="text-sm">{error}</div>
          </div>
        </div>
      </div>
    )
  }

  // Get sorted letter keys for consistent rendering
  const sortedLetters = Object.keys(filteredGroupedServices).sort()
  const totalServices = Object.values(filteredGroupedServices).reduce(
    (sum, services) => sum + services.length,
    0
  )
  const allServicesCount = Object.values(groupedServices).reduce(
    (sum, services) => sum + services.length,
    0
  )

  return (
    <nav className="h-full flex flex-col bg-base-100" aria-label="AWS Services Navigation">
      {/* Header */}
      <div className="p-4 border-b border-base-300">
        <h2 className="text-2xl font-bold mb-3 text-base-content">AWS Services</h2>

        {/* Search Input */}
        <div className="form-control">
          <div className="relative">
            <input
              type="text"
              placeholder="Search services..."
              className="input input-bordered w-full input-sm pr-8"
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              aria-label="Search services"
            />
            {searchTerm && (
              <button
                className="btn btn-ghost btn-xs btn-circle absolute right-2 top-1/2 -translate-y-1/2"
                onClick={() => setSearchTerm('')}
                aria-label="Clear search"
              >
                ✕
              </button>
            )}
          </div>
        </div>

        {/* Service Count Badge */}
        <div className="mt-2">
          <span className="badge badge-primary badge-sm">
            {searchTerm ? `${totalServices} of ${allServicesCount}` : `${totalServices}`} services
          </span>
        </div>
      </div>

      {/* Service List - Grouped by Letter */}
      <div className="flex-1 overflow-y-auto">
        {sortedLetters.length === 0 ? (
          <div className="alert alert-info m-4">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
              className="stroke-current shrink-0 w-6 h-6"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              ></path>
            </svg>
            <span>
              {searchTerm ? `No services found matching "${searchTerm}"` : 'No services available'}
            </span>
          </div>
        ) : (
          <ul className="menu" role="list">
            {sortedLetters.map((letter, letterIndex) => {
              const isCollapsed = collapsedGroups.has(letter)
              const servicesInGroup = filteredGroupedServices[letter]

              return (
                <li key={letter}>
                  {/* Letter Header - Clickable to collapse/expand */}
                  <button
                    type="button"
                    className={`text-xs font-bold text-base-content/50 px-4 py-2 uppercase bg-base-200/50 hover:bg-base-200 transition-colors flex items-center justify-between w-full ${letterIndex === 0 ? '' : 'mt-2'}`}
                    onClick={() => toggleGroup(letter)}
                    aria-expanded={!isCollapsed}
                    aria-label={`${isCollapsed ? 'Expand' : 'Collapse'} services starting with ${letter}`}
                  >
                    <span className="flex items-center gap-2">
                      <span
                        className={`transform transition-transform ${isCollapsed ? '' : 'rotate-90'}`}
                      >
                        ▶
                      </span>
                      {letter}
                    </span>
                    <span className="badge badge-xs badge-ghost">{servicesInGroup.length}</span>
                  </button>

                  {/* Services under this letter - Collapsible */}
                  {!isCollapsed &&
                    servicesInGroup.map((service) => {
                      const isSelected = selectedService?.name === service.name
                      return (
                        <button
                          key={service.name}
                          type="button"
                          className={`w-full text-left px-4 py-2 hover:bg-base-200 transition-colors duration-200 ${
                            isSelected
                              ? 'bg-primary/10 border-l-4 border-primary font-semibold'
                              : ''
                          }`}
                          onClick={() => onServiceSelect(service)}
                          title={service.displayName}
                          aria-label={`Select ${service.displayName} service`}
                          aria-current={isSelected ? 'true' : 'false'}
                        >
                          {service.displayName}
                        </button>
                      )
                    })}
                </li>
              )
            })}
          </ul>
        )}
      </div>
    </nav>
  )
}

export default Navigation
