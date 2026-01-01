const ContentViewer = ({ data }) => {
  if (!data) {
    return (
      <div className="content-viewer">
        <div className="placeholder">
          <h2>TF Grant Less</h2>
          <p>This site will help you identify the permissions required for your Terraform resources</p>
          <p>No more AdministratorAccess.</p>
          <p>Least privilege principle applied.</p>
          <p>Choose a resource to view its permission details.</p>
        </div>
      </div>
    )
  }

  if (data.error) {
    return (
      <div className="content-viewer">
        <div className="error-content">
          <h3>Error Loading Content</h3>
          <p>{data.error}</p>
        </div>
      </div>
    )
  }

  const formatPermissions = (permissions) => {
    if (Array.isArray(permissions)) {
      return permissions.map((permission, index) => (
        <span key={index} className="permission-tag">
          {permission}
        </span>
      ))
    }
    return <span className="permission-tag">{permissions}</span>
  }

  return (
    <div className="content-viewer">
      <div className="content-header">
        <h2>Resource Permissions</h2>
      </div>
      <div className="content-body">
        {Object.entries(data).map(([resourceKey, resourceData]) => (
          <div key={resourceKey} className="resource-section">
            <h3 className="resource-title">{resourceKey.replace(/_/g, ' ')}</h3>
            {typeof resourceData === 'object' && resourceData !== null ? (
              <div className="permissions-grid">
                {Object.entries(resourceData).map(([operation, permissions]) => (
                  <div key={operation} className="permission-row">
                    <div className="operation-label">
                      <strong>{operation.toUpperCase()}</strong>
                    </div>
                    <div className="permissions-list">
                      {Array.isArray(permissions) && permissions.length > 0 
                        ? formatPermissions(permissions)
                        : <span className="no-permissions">No permissions required</span>
                      }
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div className="raw-content">
                <pre>{JSON.stringify(resourceData, null, 2)}</pre>
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  )
}

export default ContentViewer