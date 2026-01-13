import { useState, useEffect, useMemo } from 'react'

const ContentViewer = ({ selectedService, selectedResource, onResourceSelect }) => {
  const [resources, setResources] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const [searchQuery, setSearchQuery] = useState('')
  const [expandedResource, setExpandedResource] = useState(null)
  const [permissionData, setPermissionData] = useState(null)
  const [permissionLoading, setPermissionLoading] = useState(false)

  // Load resources when service changes
  useEffect(() => {
    if (!selectedService) {
      setResources([])
      setError(null)
      setSearchQuery('')
      setExpandedResource(null)
      setPermissionData(null)
      return
    }

    const loadResources = async () => {
      setLoading(true)
      setError(null)
      setSearchQuery('')
      setExpandedResource(null)
      setPermissionData(null)

      try {
        const response = await fetch(selectedService.path)
        if (!response.ok) {
          // If 404, it means the service has no resources file
          if (response.status === 404) {
            setResources([])
            setLoading(false)
            return
          }
          throw new Error(`Failed to load resources: ${response.statusText}`)
        }

        // Check if response is JSON
        const contentType = response.headers.get('content-type')
        if (!contentType || !contentType.includes('application/json')) {
          // Not a JSON response, likely a 404 HTML page
          setResources([])
          setLoading(false)
          return
        }

        const data = await response.json()

        // Check if data is empty or not an object
        if (!data || typeof data !== 'object' || Object.keys(data).length === 0) {
          setResources([])
          setLoading(false)
          return
        }

        // Transform the flat structure into array format
        // The JSON is a flat object where keys are resource names and values are paths
        const resourceList = []

        Object.entries(data).forEach(([name, path]) => {
          // Determine type based on the name suffix
          let type = 'resource'
          let displayName = name

          if (name.includes('-datasource-permissions')) {
            type = 'datasource'
            displayName = name.replace('-datasource-permissions', '')
          } else if (name.includes('-resource-permissions')) {
            type = 'resource'
            displayName = name.replace('-resource-permissions', '')
          }

          resourceList.push({ name, displayName, path, type })
        })

        // Sort by display name
        resourceList.sort((a, b) => a.displayName.localeCompare(b.displayName))

        setResources(resourceList)
      } catch (err) {
        // Handle JSON parse errors gracefully
        if (err instanceof SyntaxError || err.message.includes('JSON')) {
          // Likely a 404 HTML page or invalid JSON
          setResources([])
        } else {
          setError(err.message)
        }
      } finally {
        setLoading(false)
      }
    }

    loadResources()
  }, [selectedService])

  // Filter resources based on search query
  const filteredResources = useMemo(() => {
    if (!searchQuery.trim()) {
      return resources
    }

    const query = searchQuery.toLowerCase()
    return resources.filter(
      (resource) =>
        resource.displayName.toLowerCase().includes(query) ||
        resource.type.toLowerCase().includes(query)
    )
  }, [resources, searchQuery])

  // Handle resource click - toggle accordion behavior
  const handleResourceClick = async (resource) => {
    // If same resource clicked, collapse it
    if (expandedResource === resource.name) {
      setExpandedResource(null)
      setPermissionData(null)
      onResourceSelect(null)
      return
    }

    // Expand new resource
    setExpandedResource(resource.name)
    setPermissionLoading(true)
    setPermissionData(null)

    try {
      const response = await fetch(resource.path)
      if (!response.ok) {
        throw new Error(`Failed to load permissions: ${response.statusText}`)
      }
      const data = await response.json()
      setPermissionData(data)
      onResourceSelect(resource)
    } catch (err) {
      setPermissionData({ error: err.message })
    } finally {
      setPermissionLoading(false)
    }
  }

  // Welcome message when no service selected
  if (!selectedService) {
    return (
      <div className="flex items-center justify-center min-h-screen p-8">
        <div className="hero">
          <div className="hero-content text-center">
            <div className="max-w-2xl">
              <h1 className="text-5xl font-bold bg-gradient-to-r from-primary to-secondary bg-clip-text text-transparent">
                TF Grant Less
              </h1>
              <p className="py-6 text-lg">
                This site will help you identify the permissions required for your Terraform
                resources
              </p>
              <div className="space-y-2">
                <p className="text-sm opacity-80">✨ No more AdministratorAccess.</p>
                <p className="text-sm opacity-80">🔒 Least privilege principle applied.</p>
                <p className="text-sm opacity-80">
                  📋 Browse services to explore resources and permissions.
                </p>
              </div>
              <div className="mt-8">
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  fill="none"
                  viewBox="0 0 24 24"
                  className="inline-block w-16 h-16 stroke-current text-primary animate-bounce"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth="2"
                    d="M7 16l-4-4m0 0l4-4m-4 4h18"
                  ></path>
                </svg>
                <p className="mt-2 text-sm opacity-60">
                  Select a service from the sidebar to get started
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    )
  }

  // Loading state
  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-screen p-8">
        <div className="text-center">
          <span className="loading loading-spinner loading-lg text-primary"></span>
          <p className="mt-4 text-base-content/70">Loading resources...</p>
        </div>
      </div>
    )
  }

  // Error state
  if (error) {
    return (
      <div className="flex items-center justify-center min-h-screen p-8">
        <div className="alert alert-error shadow-lg max-w-md">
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
            <h3 className="font-bold">Error Loading Resources</h3>
            <div className="text-sm">{error}</div>
          </div>
          <button className="btn btn-sm btn-ghost" onClick={() => window.location.reload()}>
            Retry
          </button>
        </div>
      </div>
    )
  }

  // Empty state - no resources
  if (resources.length === 0) {
    return (
      <div className="flex items-center justify-center min-h-screen p-8">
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
          <span>No resources available for {selectedService.displayName}</span>
        </div>
      </div>
    )
  }

  return (
    <div className="p-6 space-y-6">
      {/* Header with service name and search */}
      <div className="space-y-4">
        <div className="flex items-center gap-3">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            className="h-8 w-8 text-primary"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={2}
              d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
            />
          </svg>
          <h2 className="text-3xl font-bold">{selectedService.displayName} Resources</h2>
        </div>

        {/* Search Input */}
        <div className="form-control max-w-md">
          <div className="relative">
            <span className="absolute left-3 top-1/2 -translate-y-1/2 text-base-content/50">
              <svg
                xmlns="http://www.w3.org/2000/svg"
                className="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
                />
              </svg>
            </span>
            <input
              type="text"
              placeholder="Search resources..."
              className="input input-bordered w-full pl-10 pr-10"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              aria-label="Search resources"
            />
            {searchQuery && (
              <button
                className="btn btn-ghost btn-sm btn-circle absolute right-2 top-1/2 -translate-y-1/2"
                onClick={() => setSearchQuery('')}
                aria-label="Clear search"
              >
                ✕
              </button>
            )}
          </div>
        </div>

        {/* Resource count badge */}
        <div>
          <span className="badge badge-primary badge-sm">
            {filteredResources.length} of {resources.length} resources
          </span>
        </div>
      </div>

      {/* Resource List */}
      {filteredResources.length === 0 ? (
        <div className="alert alert-info shadow-lg">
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
          <span>No resources found matching "{searchQuery}"</span>
        </div>
      ) : (
        <div className="space-y-2">
          {filteredResources.map((resource) => {
            const isExpanded = expandedResource === resource.name

            return (
              <div
                key={resource.name}
                className="border border-base-300 rounded-lg overflow-hidden"
              >
                {/* Resource Item - Clickable */}
                <button
                  type="button"
                  className={`w-full text-left p-4 hover:bg-base-200 transition-all duration-200 flex items-center justify-between gap-2 ${
                    isExpanded ? 'bg-base-100 border-l-4 border-primary' : ''
                  }`}
                  onClick={() => handleResourceClick(resource)}
                  aria-expanded={isExpanded}
                  aria-label={`${isExpanded ? 'Collapse' : 'Expand'} ${resource.displayName} permissions`}
                >
                  <div className="flex items-center gap-3 flex-1 min-w-0">
                    {/* Expand/Collapse Icon */}
                    <span className="text-base-content/50">{isExpanded ? '▼' : '▶'}</span>

                    {/* Resource Name */}
                    <span className="font-mono text-sm truncate flex-1">
                      {resource.displayName}
                    </span>

                    {/* Type Badge */}
                    <span
                      className={`badge badge-sm ${resource.type === 'datasource' ? 'badge-secondary' : 'badge-primary'}`}
                    >
                      {resource.type === 'datasource' ? 'Data Source' : 'Resource'}
                    </span>
                  </div>
                </button>

                {/* Permission Display - Inline Accordion */}
                {isExpanded && (
                  <div className="border-t border-base-300 bg-base-50">
                    {permissionLoading ? (
                      <div className="p-6 text-center">
                        <span className="loading loading-spinner loading-md text-primary"></span>
                        <p className="mt-2 text-sm text-base-content/70">Loading permissions...</p>
                      </div>
                    ) : permissionData?.error ? (
                      <div className="p-6">
                        <div className="alert alert-error">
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
                          <span>{permissionData.error}</span>
                        </div>
                      </div>
                    ) : permissionData ? (
                      <PermissionDisplay data={permissionData} resourceName={resource.name} />
                    ) : null}
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}

// Permission Display Component
const PermissionDisplay = ({ data, resourceName }) => {
  // Helper to format permissions array
  const formatPermissions = (permissions) => {
    if (Array.isArray(permissions)) {
      return permissions.map((permission, index) => (
        <span key={index} className="badge badge-sm badge-outline gap-1 font-mono">
          {permission}
        </span>
      ))
    }
    return <span className="badge badge-sm badge-ghost font-mono">{permissions}</span>
  }

  // Group permissions by operation type
  const operationTypes = ['Create', 'Read', 'Update', 'Delete', 'List', 'Tagging']

  return (
    <div className="p-6 pl-10 space-y-4">
      <h4 className="font-semibold text-lg flex items-center gap-2">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          className="h-5 w-5 text-secondary"
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeWidth={2}
            d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"
          />
        </svg>
        Required Permissions
      </h4>

      {/* Render permissions grouped by operation */}
      {Object.entries(data).map(([key, value]) => {
        // Check if this is an operation-based structure
        if (typeof value === 'object' && value !== null && !Array.isArray(value)) {
          return (
            <div key={key} className="space-y-3">
              {Object.entries(value).map(([operation, permissions]) => {
                if (!permissions || (Array.isArray(permissions) && permissions.length === 0)) {
                  return null
                }

                return (
                  <div key={operation} className="border-l-4 border-primary pl-4">
                    <div className="mb-2">
                      <span className="badge badge-secondary">{operation}</span>
                    </div>
                    <div className="flex flex-wrap gap-2">{formatPermissions(permissions)}</div>
                  </div>
                )
              })}
            </div>
          )
        }

        // Direct permission list
        return (
          <div key={key} className="border-l-4 border-primary pl-4">
            <div className="mb-2">
              <span className="badge badge-secondary">{key}</span>
            </div>
            <div className="flex flex-wrap gap-2">{formatPermissions(value)}</div>
          </div>
        )
      })}
    </div>
  )
}

export default ContentViewer
