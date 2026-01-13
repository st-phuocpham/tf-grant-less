import { useState, useEffect } from 'react'

// Function to format resource names for display and determine type
const formatResourceName = (resourceName) => {
  if (resourceName.endsWith('-resource-permissions')) {
    const baseName = resourceName.replace('-resource-permissions', '')
    return {
      displayName: baseName,
      type: 'resource',
    }
  }

  if (resourceName.endsWith('-datasource-permissions')) {
    const baseName = resourceName.replace('-datasource-permissions', '')
    return {
      displayName: baseName,
      type: 'datasource',
    }
  }

  return {
    displayName: resourceName,
    type: 'resource',
  }
}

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

  // Filter and sort resources based on search term
  const filteredResources = Object.entries(resources)
    .filter(([resourceName]) => resourceName.toLowerCase().includes(searchTerm.toLowerCase()))
    .sort(([a], [b]) => a.localeCompare(b))

  if (!service) return null

  if (loading) {
    return (
      <div className="flex items-center justify-center p-8">
        <span className="loading loading-spinner loading-lg text-primary"></span>
      </div>
    )
  }

  if (error) return null

  return (
    <div className="flex flex-col h-full">
      {/* Header with service name */}
      <div className="px-4 py-3 border-b border-base-300 bg-base-200">
        <h3 className="text-lg font-semibold">{service.name.toUpperCase()} Resources</h3>
      </div>

      {/* Search box */}
      <div className="p-4 border-b border-base-300">
        <div className="form-control">
          <div className="input-group">
            <input
              type="text"
              placeholder="Search resources..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="input input-bordered w-full"
              aria-label="Search resources"
            />
            {searchTerm && (
              <button
                className="btn btn-square"
                onClick={() => setSearchTerm('')}
                aria-label="Clear search"
              >
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  className="h-6 w-6"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M6 18L18 6M6 6l12 12"
                  />
                </svg>
              </button>
            )}
          </div>
        </div>
      </div>

      {/* Resource count badge */}
      <div className="px-4 py-3 border-b border-base-300">
        <span className="badge badge-primary badge-sm">
          {filteredResources.length} {filteredResources.length === 1 ? 'resource' : 'resources'}
        </span>
      </div>

      {/* Resource list or empty state */}
      <div className="flex-1 overflow-y-auto">
        {filteredResources.length === 0 && searchTerm ? (
          <div className="flex items-center justify-center p-8">
            <div className="alert alert-info shadow-lg max-w-md">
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
              <span>No resources found matching "{searchTerm}"</span>
            </div>
          </div>
        ) : (
          <ul className="menu menu-lg" role="navigation">
            {filteredResources.map(([resourceName, resourceUrl]) => {
              const { displayName, type } = formatResourceName(resourceName)
              const isActive = selectedResource === resourceName

              return (
                <li key={resourceName}>
                  <a
                    className={isActive ? 'active' : ''}
                    onClick={() => handleResourceClick(resourceName, resourceUrl)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') {
                        handleResourceClick(resourceName, resourceUrl)
                      }
                    }}
                    tabIndex={0}
                  >
                    <div className="flex items-center justify-between w-full gap-2">
                      <span className="flex-1 truncate">{displayName}</span>
                      <span
                        className={`badge badge-sm ${type === 'datasource' ? 'badge-accent' : 'badge-secondary'}`}
                      >
                        {type === 'datasource' ? 'Datasource' : 'Resource'}
                      </span>
                    </div>
                  </a>
                </li>
              )
            })}
          </ul>
        )}
      </div>
    </div>
  )
}

export default ResourceList
