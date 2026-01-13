/**
 * Utility functions for formatting and grouping AWS service names
 */

/**
 * Formats a service name for display
 * Transforms service identifiers into human-readable names
 *
 * @param {string} serviceName - The raw service name (e.g., "s3", "apigateway")
 * @returns {string} The formatted display name (e.g., "S3", "API Gateway")
 *
 * @example
 * formatServiceName("s3") // returns "S3"
 * formatServiceName("apigateway") // returns "API Gateway"
 * formatServiceName("ec2") // returns "EC2"
 */
export const formatServiceName = (serviceName) => {
  if (!serviceName || typeof serviceName !== 'string') {
    return serviceName
  }

  // Special cases - all uppercase
  const allUppercaseServices = [
    's3',
    'ec2',
    'rds',
    'iam',
    'vpc',
    'ami',
    'efs',
    'eks',
    'ecs',
    'ecr',
    'acm',
    'kms',
    'ssm',
    'sns',
    'sqs',
    'api',
    'cdn',
    'waf',
    'dlm',
    'dms',
    'drs',
    'fsx',
    'mq',
    'ram',
    'iot',
    'oam',
    'pcs',
    'cur',
    'fis',
    'fms',
    'ds',
    'ce',
  ]

  // Check if it's an all-uppercase service
  if (allUppercaseServices.includes(serviceName.toLowerCase())) {
    return serviceName.toUpperCase()
  }

  // Special multi-word transformations
  const specialCases = {
    apigateway: 'API Gateway',
    apigatewayv2: 'API Gateway V2',
    appautoscaling: 'App Autoscaling',
    appconfig: 'AppConfig',
    appfabric: 'AppFabric',
    appflow: 'AppFlow',
    appintegrations: 'App Integrations',
    applicationinsights: 'Application Insights',
    appmesh: 'App Mesh',
    apprunner: 'App Runner',
    appstream: 'AppStream',
    appsync: 'AppSync',
    auditmanager: 'Audit Manager',
    autoscaling: 'Auto Scaling',
    bedrock: 'Bedrock',
    bedrockagent: 'Bedrock Agent',
    bedrockagentcore: 'Bedrock Agent Core',
    cloudcontrol: 'Cloud Control',
    cloudformation: 'CloudFormation',
    cloudfront: 'CloudFront',
    cloudfrontkeyvaluestore: 'CloudFront Key Value Store',
    cloudhsmv2: 'CloudHSM V2',
    cloudsearch: 'CloudSearch',
    cloudtrail: 'CloudTrail',
    cloudwatch: 'CloudWatch',
    codeartifact: 'CodeArtifact',
    codebuild: 'CodeBuild',
    codecommit: 'CodeCommit',
    codeconnections: 'Code Connections',
    codeguruprofiler: 'CodeGuru Profiler',
    codegurureviewer: 'CodeGuru Reviewer',
    codepipeline: 'CodePipeline',
    codestarconnections: 'CodeStar Connections',
    codestarnotifications: 'CodeStar Notifications',
    cognitoidentity: 'Cognito Identity',
    cognitoidp: 'Cognito IDP',
    computeoptimizer: 'Compute Optimizer',
    configservice: 'Config Service',
    controltower: 'Control Tower',
    costoptimizationhub: 'Cost Optimization Hub',
    customerprofiles: 'Customer Profiles',
    dataexchange: 'Data Exchange',
    datapipeline: 'Data Pipeline',
    datasync: 'DataSync',
    datazone: 'DataZone',
    devicefarm: 'Device Farm',
    devopsguru: 'DevOps Guru',
    directconnect: 'Direct Connect',
    docdbelastic: 'DocumentDB Elastic',
    dynamodb: 'DynamoDB',
    elasticache: 'ElastiCache',
    elasticbeanstalk: 'Elastic Beanstalk',
    elasticsearch: 'Elasticsearch',
    emrcontainers: 'EMR Containers',
    emrserverless: 'EMR Serverless',
    gamelift: 'GameLift',
    globalaccelerator: 'Global Accelerator',
    guardduty: 'GuardDuty',
    identitystore: 'Identity Store',
    imagebuilder: 'Image Builder',
    internetmonitor: 'Internet Monitor',
    kafkaconnect: 'Kafka Connect',
    kinesisanalytics: 'Kinesis Analytics',
    kinesisanalyticsv2: 'Kinesis Analytics V2',
    kinesisvideo: 'Kinesis Video',
    lexmodels: 'Lex Models',
    lexv2models: 'Lex V2 Models',
    licensemanager: 'License Manager',
    mediaconvert: 'Media Convert',
    medialive: 'MediaLive',
    mediapackage: 'Media Package',
    mediapackagev2: 'Media Package V2',
    memorydb: 'MemoryDB',
    neptunegraph: 'Neptune Graph',
    networkfirewall: 'Network Firewall',
    networkflowmonitor: 'Network Flow Monitor',
    networkmanager: 'Network Manager',
    networkmonitor: 'Network Monitor',
    opensearch: 'OpenSearch',
    opensearchserverless: 'OpenSearch Serverless',
    pcaconnectorad: 'PCA Connector AD',
    redshift: 'Redshift',
    redshiftserverless: 'Redshift Serverless',
    resourceexplorer2: 'Resource Explorer 2',
    resourcegroups: 'Resource Groups',
    route53: 'Route 53',
    route53domains: 'Route 53 Domains',
    route53profiles: 'Route 53 Profiles',
    route53recoverycontrolconfig: 'Route 53 Recovery Control Config',
    route53recoveryreadiness: 'Route 53 Recovery Readiness',
    route53resolver: 'Route 53 Resolver',
    secretsmanager: 'Secrets Manager',
    securityhub: 'Security Hub',
    securitylake: 'Security Lake',
    serverlessrepo: 'Serverless Repo',
    servicecatalog: 'Service Catalog',
    servicequotas: 'Service Quotas',
    sesv2: 'SES V2',
    ssmcontacts: 'SSM Contacts',
    ssmincidents: 'SSM Incidents',
    timestreamwrite: 'Timestream Write',
    timestreaminfluxdb: 'Timestream InfluxDB',
    verifiedpermissions: 'Verified Permissions',
    vpclattice: 'VPC Lattice',
    wafregional: 'WAF Regional',
    wafv2: 'WAF V2',
    workspaces: 'WorkSpaces',
    workspacesweb: 'WorkSpaces Web',
    xray: 'X-Ray',
  }

  // Check if we have a special case
  const lowerName = serviceName.toLowerCase()
  if (specialCases[lowerName]) {
    return specialCases[lowerName]
  }

  // Default: capitalize first letter
  return serviceName.charAt(0).toUpperCase() + serviceName.slice(1)
}

/**
 * Groups services by their first letter for alphabetical navigation
 * Creates a structure suitable for rendering grouped lists with letter headers
 *
 * @param {Object} services - Object where keys are service names and values are paths
 * @returns {Object} Object grouped by first letter, sorted alphabetically
 *
 * @example
 * groupServicesByLetter({ "s3": "/path", "ec2": "/path" })
 * // returns { "E": [{name: "ec2", displayName: "EC2", path: "/path", letter: "E"}], "S": [...] }
 */
export const groupServicesByLetter = (services) => {
  if (!services || typeof services !== 'object') {
    return {}
  }

  const grouped = {}

  // Process each service
  Object.entries(services).forEach(([serviceName, servicePath]) => {
    const displayName = formatServiceName(serviceName)
    const firstLetter = displayName.charAt(0).toUpperCase()

    // Initialize array for this letter if it doesn't exist
    if (!grouped[firstLetter]) {
      grouped[firstLetter] = []
    }

    // Add service to the appropriate letter group
    grouped[firstLetter].push({
      name: serviceName,
      displayName,
      path: servicePath,
      letter: firstLetter,
    })
  })

  // Sort services within each letter group
  Object.keys(grouped).forEach((letter) => {
    grouped[letter].sort((a, b) => a.displayName.localeCompare(b.displayName))
  })

  return grouped
}
