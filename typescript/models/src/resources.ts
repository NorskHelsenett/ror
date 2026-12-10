/* Do not change, this code is generated from Golang structs */

type LabelKey = string;
type AnnotationKey = string;

export enum VulnerabilityStatus {
  NOT_ASSESSED = 0,
  NEEDS_TRIAGE = 1,
  CONFIRMED = 2,
  DISMISSED = 3,
}
export enum VulnerabilityDismissalReason {
  ACCEPTABLE_RISK = 0,
  FALSE_POSITIVE = 1,
  NOT_APPLICABLE = 2,
}
export enum ResourceTagProperties {
  color = 'color',
}
export interface ResourceUnknown {}
export interface SupportedFeature {
  name: string;
}
export interface GatewayClassStatus {
  conditions?: Condition[];
  supportedFeatures?: SupportedFeature[];
}
export interface ParametersReference {
  group: string;
  kind: string;
  name: string;
  namespace?: string;
}
export interface GatewayClassSpec {
  controllerName: string;
  parametersRef?: ParametersReference;
  description?: string;
}
export interface ResourceGatewayClass {
  spec: GatewayClassSpec;
  status: GatewayClassStatus;
}
export interface ListenerStatus {
  name: string;
  supportedKinds: RouteGroupKind[];
  attachedRoutes: number;
  conditions: Condition[];
}
export interface GatewayStatusAddress {
  type?: string;
  value: string;
  routability?: string;
}
export interface GatewayStatus {
  addresses?: GatewayStatusAddress[];
  conditions?: Condition[];
  listeners?: ListenerStatus[];
  attachedListenerSets?: number;
}
export interface TLSPortConfig {
  port: number;
  tls: TLSConfig;
}
export interface ObjectReference {
  group: string;
  kind: string;
  name: string;
  namespace?: string;
}
export interface FrontendTLSValidation {
  caCertificateRefs: ObjectReference[];
  mode?: string;
}
export interface TLSConfig {
  validation?: FrontendTLSValidation;
}
export interface FrontendTLSConfig {
  default: TLSConfig;
  perPort?: TLSPortConfig[];
}
export interface GatewayBackendTLS {
  clientCertificateRef?: SecretObjectReference;
}
export interface GatewayTLSConfig {
  backend?: GatewayBackendTLS;
  frontend?: FrontendTLSConfig;
}
export interface ListenerNamespaces {
  from?: string;
  selector?: LabelSelector;
}
export interface AllowedListeners {
  namespaces?: ListenerNamespaces;
}
export interface LocalParametersReference {
  group: string;
  kind: string;
  name: string;
}
export interface GatewayInfrastructure {
  labels?: { [key: LabelKey]: string };
  annotations?: { [key: AnnotationKey]: string };
  parametersRef?: LocalParametersReference;
}
export interface GatewaySpecAddress {
  type?: string;
  value?: string;
  routability?: string;
}
export interface ListenerFilter {
  type: string;
  externalAuth?: HTTPExternalAuthFilter;
  extensionRef?: LocalObjectReference;
}
export interface ListenerFilters {
  requests?: ListenerFilter[];
}
export interface RouteGroupKind {
  group?: string;
  kind: string;
}
export interface LabelSelectorRequirement {
  key: string;
  operator: string;
  values?: string[];
}
export interface LabelSelector {
  matchLabels?: { [key: string]: string };
  matchExpressions?: LabelSelectorRequirement[];
}
export interface RouteNamespaces {
  from?: string;
  selector?: LabelSelector;
}
export interface AllowedRoutes {
  namespaces?: RouteNamespaces;
  kinds?: RouteGroupKind[];
}
export interface SecretObjectReference {
  group?: string;
  kind?: string;
  name: string;
  namespace?: string;
}
export interface ListenerTLSConfig {
  mode?: string;
  certificateRefs?: SecretObjectReference[];
  options?: { [key: AnnotationKey]: string };
}
export interface Listener {
  name: string;
  hostname?: string;
  port: number;
  protocol: string;
  tls?: ListenerTLSConfig;
  allowedRoutes?: AllowedRoutes;
  filters?: ListenerFilters;
}
export interface GatewaySpec {
  gatewayClassName: string;
  listeners: Listener[];
  addresses?: GatewaySpecAddress[];
  infrastructure?: GatewayInfrastructure;
  allowedListeners?: AllowedListeners;
  tls?: GatewayTLSConfig;
  defaultScope?: string;
}
export interface ResourceGateway {
  spec: GatewaySpec;
  status: GatewayStatus;
}
export interface Condition {
  type: string;
  status: string;
  observedGeneration?: number;
  lastTransitionTime: Time;
  reason: string;
  message: string;
}
export interface RouteParentStatus {
  parentRef: ParentReference;
  controllerName: string;
  conditions?: Condition[];
}
export interface HTTPRouteStatus {
  parents: RouteParentStatus[];
}
export interface HeaderConfig {
  name: string;
}
export interface CookieConfig {
  name?: string;
  path?: string;
  lifetimeType?: string;
}
export interface SessionPersistence {
  absoluteTimeout?: string;
  type?: string;
  cookie?: CookieConfig;
  header?: HeaderConfig;
}
export interface HTTPRouteRetry {
  codes?: number[];
  attempts?: number;
  backoff?: string;
}
export interface HTTPRouteTimeouts {
  request?: string;
  backendRequest?: string;
}
export interface HTTPBackendRef {
  group?: string;
  kind?: string;
  name: string;
  namespace?: string;
  port?: number;
  weight?: number;
  filters?: HTTPRouteFilter[];
}
export interface LocalObjectReference {
  group: string;
  kind: string;
  name: string;
}
export interface ForwardBodyConfig {
  maxSize?: number;
}
export interface HTTPAuthConfig {
  path?: string;
  allowedHeaders?: string[];
  allowedResponseHeaders?: string[];
}
export interface GRPCAuthConfig {
  allowedHeaders?: string[];
}
export interface HTTPExternalAuthFilter {
  protocol?: string;
  backendRef?: BackendObjectReference;
  grpc?: GRPCAuthConfig;
  http?: HTTPAuthConfig;
  forwardBody?: ForwardBodyConfig;
}
export interface HTTPCORSFilter {
  allowOrigins?: string[];
  allowCredentials?: boolean;
  allowMethods?: string[];
  allowHeaders?: string[];
  exposeHeaders?: string[];
  maxAge?: number;
}
export interface HTTPURLRewriteFilter {
  hostname?: string;
  path?: HTTPPathModifier;
}
export interface HTTPPathModifier {
  type: string;
  replaceFullPath?: string;
  replacePrefixMatch?: string;
}
export interface HTTPRequestRedirectFilter {
  scheme?: string;
  hostname?: string;
  path?: HTTPPathModifier;
  port?: number;
  statusCode?: number;
}
export interface Fraction {
  numerator: number;
  denominator?: number;
}
export interface BackendObjectReference {
  group?: string;
  kind?: string;
  name: string;
  namespace?: string;
  port?: number;
}
export interface HTTPRequestMirrorFilter {
  backendRef: BackendObjectReference;
  percent?: number;
  fraction?: Fraction;
}
export interface HTTPHeader {
  name: string;
  value: string;
}
export interface HTTPHeaderFilter {
  set?: HTTPHeader[];
  add?: HTTPHeader[];
  remove?: string[];
}
export interface HTTPRouteFilter {
  type: string;
  requestHeaderModifier?: HTTPHeaderFilter;
  responseHeaderModifier?: HTTPHeaderFilter;
  requestMirror?: HTTPRequestMirrorFilter;
  requestRedirect?: HTTPRequestRedirectFilter;
  urlRewrite?: HTTPURLRewriteFilter;
  cors?: HTTPCORSFilter;
  externalAuth?: HTTPExternalAuthFilter;
  extensionRef?: LocalObjectReference;
}
export interface HTTPQueryParamMatch {
  type?: string;
  name: string;
  value: string;
}
export interface HTTPHeaderMatch {
  type?: string;
  name: string;
  value: string;
}
export interface HTTPPathMatch {
  type?: string;
  value?: string;
}
export interface HTTPRouteMatch {
  path?: HTTPPathMatch;
  headers?: HTTPHeaderMatch[];
  queryParams?: HTTPQueryParamMatch[];
  method?: string;
}
export interface HTTPRouteRule {
  name?: string;
  matches?: HTTPRouteMatch[];
  filters?: HTTPRouteFilter[];
  backendRefs?: HTTPBackendRef[];
  timeouts?: HTTPRouteTimeouts;
  retry?: HTTPRouteRetry;
  sessionPersistence?: SessionPersistence;
}
export interface ParentReference {
  group?: string;
  kind?: string;
  namespace?: string;
  name: string;
  sectionName?: string;
  port?: number;
}
export interface HTTPRouteSpec {
  parentRefs?: ParentReference[];
  useDefaultGateways?: string;
  hostnames?: string[];
  rules?: HTTPRouteRule[];
}
export interface ResourceHTTPRoute {
  spec: HTTPRouteSpec;
  status: HTTPRouteStatus;
}
export interface ResourceOrganizationalUnitStatus {
  name: string;
  type: string;
}
export interface ResourceOrganizationalUnitSpec {
  name: string;
  type: string;
}
export interface ResourceOrganizationalUnit {
  id: string;
  spec?: ResourceOrganizationalUnitSpec;
  status?: ResourceOrganizationalUnitStatus;
}
export interface ResourceConfigSpec {
  filter: string;
  data: { [key: string]: string };
}
export interface ResourceConfig {
  spec: ResourceConfigSpec;
}
export interface ResourceManagedDatabaseStatus {
  name: string;
  engine: string;
}
export interface ResourceManagedDatabaseSpec {
  name: string;
  engine: string;
}
export interface ResourceManagedDatabase {
  id: string;
  provider: string;
  spec?: ResourceManagedDatabaseSpec;
  status?: ResourceManagedDatabaseStatus;
}
export interface MachineCondition {
  type?: string;
  status?: string;
  lastTransitionTime?: Time;
  reason?: string;
  message?: string;
}
export interface NetworkInterfaceStatus {
  name?: string;
  macAddress?: string;
  ipAddresses?: string[];
  ipv6Addresses?: string[];
  state?: string;
  mtu?: number;
  type?: string;
}
export interface MachineStatusDisk {
  name?: string;
  size?: number;
  type?: string;
  mountPoint?: string;
  pvcName?: string;
  volumeMode?: string;
  accessModes?: string[];
  filesystemType?: string;
  uuid?: string;
  label?: string;
  serialNumber?: string;
  device?: string;
  usedBytes?: number;
  availableBytes?: number;
  usagePercent?: string;
}
export interface MachineStatus {
  phase?: string;
  message?: string;
  providerID?: string;
  machineID?: string;
  state?: string;
  lastUpdated?: Time;
  provider?: string;
  region?: string;
  zone?: string;
  ipAddresses?: string[];
  ipv6Addresses?: string[];
  publicIPAddresses?: string[];
  privateIPAddresses?: string[];
  hostname?: string;
  architecture?: string;
  operatingSystem?: string;
  operatingSystemVersion?: string;
  kernelVersion?: string;
  cpus?: number;
  memory?: number;
  disks?: MachineStatusDisk[];
  networkInterfaces?: NetworkInterfaceStatus[];
  conditions?: MachineCondition[];
  bootTime?: Time;
  creationTime?: Time;
  failureReason?: string;
  failureMessage?: string;
}
export interface ResourceMachineStatus {
  providerStatus?: MachineStatus;
}
export interface CloudInitConfigMapRef {
  name: string;
  key?: string;
}
export interface CloudInitSecretRef {
  name: string;
  key?: string;
}
export interface CloudInitConfig {
  type?: string;
  userData?: string;
  userDataBase64?: string;
  networkData?: string;
  networkDataBase64?: string;
  userDataSecretRef?: CloudInitSecretRef;
  networkDataSecretRef?: CloudInitSecretRef;
  userDataConfigMapRef?: CloudInitConfigMapRef;
  networkDataConfigMapRef?: CloudInitConfigMapRef;
}
export interface MachineBackup {
  enabled?: boolean;
  schedule?: string;
  retentionDays?: number;
}
export interface CredentialsReference {
  secretName?: string;
  namespace?: string;
}
export interface CloudProviderConfig {
  name?: string;
  region?: string;
  zone?: string;
  config?: { [key: string]: string };
  credentialsRef?: CredentialsReference;
}
export interface MachineOS {
  family?: string;
  distribution?: string;
  version?: string;
  architecture?: string;
  imageID?: string;
  isoUri?: string;
  imageFamily?: string;
}
export interface NetworkInterface {
  name?: string;
  subnet?: string;
  securityGroups?: string[];
  primary?: boolean;
}
export interface MachineNetwork {
  networkNamespaceName?: string;
  vpc?: string;
  subnet?: string;
  assignPublicIP?: boolean;
  privateIP?: string;
  publicIP?: string;
  interfaces?: NetworkInterface[];
}
export interface MachineSpecDisk {
  name?: string;
  sizeGB?: number;
  type?: string;
  boot?: boolean;
  device?: string;
  encrypted?: boolean;
  iops?: number;
  throughput?: number;
}
export interface MachineCPU {
  cores?: number;
  threadsPerCore?: number;
  sockets?: number;
}
export interface MachineSpec {
  name?: string;
  machineClass?: string;
  machineType?: string;
  cpu?: MachineCPU;
  memory?: number;
  disks?: MachineSpecDisk[];
  network?: MachineNetwork;
  os?: MachineOS;
  provider?: string;
  providerConfig?: CloudProviderConfig;
  sshKeys?: string[];
  userData?: string;
  tags?: { [key: string]: string };
  securityGroups?: string[];
  monitoring?: boolean;
  backup?: MachineBackup;
  cloudInit?: CloudInitConfig;
}
export interface ResourceMachineSpec {
  providerSpec?: MachineSpec;
}
export interface ResourceMachine {
  spec: ResourceMachineSpec;
  status: ResourceMachineStatus;
}
export interface ResourceBackupRunSpec {
  delete: boolean;
}
export interface ResourceBackupRunStatus {
  id: string;
  backupJobId: string;
  backupTargets: ResourceBackupTarget[];
  backupDestinations: ResourceBackupDestination[];
  startTime: Time;
  endTime: Time;
  expiryTime: Time;
  backupStorage: ResourceBackupStorage;
}
export interface ResourceBackupRun {
  id: string;
  provider: string;
  source: string;
  status: ResourceBackupRunStatus;
  spec: ResourceBackupRunSpec;
}
export interface ResourceBackupJobSpec {
  name: string;
  status: string;
  policyId: string;
  schedules: ResourceBackupSchedule[];
  activeTargets: ResourceBackupTarget[];
  indirectBackupTargets: ResourceIndirectBackupTarget[];
}
export interface ResourceIndirectBackupTarget {
  type: string;
  ids: string[];
  keyValues: { [key: string]: string[] };
}
export interface ResourceBackupStorage {
  unit: string;
  sourceSize: number;
  logicalSize: number;
  physicalSize: number;
}
export interface ResourceBackupSource {
  name: string;
  id: string;
  uuid: string;
  type: string;
}
export interface ResourceBackupTarget {
  name: string;
  id: string;
  externalId: string;
  source?: ResourceBackupSource;
  size?: ResourceBackupStorage;
}
export interface ResourceBackupDestination {
  name: string;
  id: string;
  type: string;
  status: string;
}
export interface ResourceBackupScheduleRetention {
  duration: number;
  unit: string;
}
export interface ResourceBackupSchedule {
  startTime: string;
  endTime: string;
  frequency: number;
  unit: string;
  retention: ResourceBackupScheduleRetention;
  destination: ResourceBackupDestination;
}
export interface ResourceBackupJobStatus {
  name: string;
  status: string;
  policyId: string;
  schedules: ResourceBackupSchedule[];
  activeTargets: ResourceBackupTarget[];
  indirectBackupTargets: ResourceIndirectBackupTarget[];
  location: string;
  policyName: string;
  backupRunIds: string[];
}
export interface ResourceBackupJob {
  id: string;
  provider: string;
  source: string;
  status: ResourceBackupJobStatus;
  spec: ResourceBackupJobSpec;
}
export interface Datacenter {
  id: string;
  name: string;
  provider: string;
  location: DatacenterLocation;
  apiEndpoint: string;
}
export interface DatacenterLocation {
  id: string;
  region: string;
  country: string;
}
export interface ResourceDatacenterStatus {
  workspaces: ResourceWorkspace[];
  location: DatacenterLocation;
  apiEndpoint: string;
}
export interface ResourceDatacenterSpec {
  workspaces: ResourceWorkspace[];
}
export interface ResourceDatacenter {
  spec: ResourceDatacenterSpec;
  status: ResourceDatacenterStatus;
  legacy: Datacenter;
}
export interface ResourceNetworkPolicyCondition {
  lastTransitionTime: string;
  message: string;
  observedGeneration: number;
  reason: string;
  status: string;
  type: string;
}
export interface ResourceNetworkPolicyStatus {
  conditions: ResourceNetworkPolicyCondition[];
}
export interface ResourceNetworkPolicyPodSelector {
  matchLabels: { [key: string]: string };
}
export interface ResourceNetworkPolicyIngressRule {
  from: ResourceNetworkPolicyPeer[];
  ports: ResourceNetworkPolicyPort[];
}
export interface ResourceNetworkPolicySelectorExpression {
  key: string;
  operator: string;
  values: string[];
}
export interface ResourceNetworkPolicySelector {
  matchExpressions: ResourceNetworkPolicySelectorExpression[];
  matchLabels: { [key: string]: string };
}
export interface ResourceNetworkPolicyIpBlock {
  cidr: string;
  except: string[];
}
export interface ResourceNetworkPolicyPeer {
  ipBlock?: ResourceNetworkPolicyIpBlock;
  namespaceSelector?: ResourceNetworkPolicySelector;
  podSelector?: ResourceNetworkPolicySelector;
}
export interface ResourceNetworkPolicyPort {
  endPort: number;
  port: IntOrString;
  protocol: string;
}
export interface ResourceNetworkPolicyEgressRule {
  ports: ResourceNetworkPolicyPort[];
  to: ResourceNetworkPolicyPeer[];
}
export interface ResourceNetworkPolicySpec {
  egress: ResourceNetworkPolicyEgressRule[];
  ingress: ResourceNetworkPolicyIngressRule[];
  podSelector: ResourceNetworkPolicyPodSelector;
  policyTypes: string[];
}
export interface ResourceNetworkPolicy {
  spec: ResourceNetworkPolicySpec;
  status: ResourceNetworkPolicyStatus;
}
export interface ResourceEndpointSpecSubsetsPorts {
  appProtocol?: string;
  name?: string;
  port?: number;
  protocol?: string;
}
export interface ResourceEndpointSpecSubsetsNotReadyAddressesTargetRef {
  apiVersion?: string;
  fieldPath?: string;
  kind?: string;
  name?: string;
  namespace?: string;
  resourceVersion?: string;
  uid?: string;
}
export interface ResourceEndpointSpecSubsetsNotReadyAddresses {
  hostname?: string;
  ip?: string;
  nodeName?: string;
  targetRef: ResourceEndpointSpecSubsetsNotReadyAddressesTargetRef;
}
export interface ResourceEndpointSpecSubsetsAddressesTargetRef {
  apiVersion?: string;
  fieldPath?: string;
  kind?: string;
  name?: string;
  namespace?: string;
  resourceVersion?: string;
  uid?: string;
}
export interface ResourceEndpointSpecSubsetsAddresses {
  hostname?: string;
  ip?: string;
  nodeName?: string;
  targetRef: ResourceEndpointSpecSubsetsAddressesTargetRef;
}
export interface ResourceEndpointSpecSubsets {
  addresses?: ResourceEndpointSpecSubsetsAddresses[];
  notReadyAddresses?: ResourceEndpointSpecSubsetsNotReadyAddresses[];
  ports?: ResourceEndpointSpecSubsetsPorts[];
}
export interface ResourceEndpoints {
  subsets?: ResourceEndpointSpecSubsets[];
}
export interface ResourceVirtualMachineVulnerabilitySpec {}
export interface VulnerableVersion {
  version: string;
  packageName: string;
}
export interface CVE {
  id: string;
  cvss: string;
  title: string;
  description: string;
  references: string[];
  vulnerableVersions: VulnerableVersion[];
}
export interface ResourceVirtualMachineVulnerabilityStatus {
  hostSeverity: string;
  severity: string;
  severityScore: number;
  cves: CVE[];
  lastCalculationTime: number;
  lastReportTime: number;
}
export interface ResourceVirtualMachineVulnerabilityInfo {
  id: string;
  hostName: string;
  status: ResourceVirtualMachineVulnerabilityStatus;
  spec: ResourceVirtualMachineVulnerabilitySpec;
}
export interface ResourceVirtualMachineOperatingSystemStatus {
  id: string;
  name: string;
  family: string;
  version: string;
  hostName: string;
  powerState: string;
  toolVersion: string;
  architecture: string;
}
export interface ResourceVirtualMachineNetworkStatus {
  id: string;
  dns: string;
  ipv4: string;
  ipv6: string;
  mask: string;
  gateway: string;
  mac: string;
}
export interface ResourceVirtualMachineMemoryStatus {
  unit: string;
  usage: number;
  sizeBytes: number;
}
export interface ResourceVirtualMachineDiskStatus {
  usageBytes: number;
  isMounted: boolean;
  id: string;
  name: string;
  type: string;
  sizeBytes: number;
}
export interface ResourceVirtualMachineState {
  state: string;
  reason: string;
  time: string;
}
export interface ResourceVirtualMachineTag {
  key: string;
  value: string;
  description: string;
}
export interface ResourceVirtualMachineCpuStatus {
  unit: string;
  usage: number;
  sockets: number;
  coresPerSocket: number;
}
export interface ResourceVirtualMachineStatus {
  lastUpdated: Time;
  location: string;
  cpu: ResourceVirtualMachineCpuStatus;
  tags: { [key: string]: ResourceVirtualMachineTag };
  state: ResourceVirtualMachineState;
  disks: ResourceVirtualMachineDiskStatus[];
  memory: ResourceVirtualMachineMemoryStatus;
  networks: ResourceVirtualMachineNetworkStatus[];
  operatingSystem: ResourceVirtualMachineOperatingSystemStatus;
}
export interface ResourceVirtualMachineMemorySpec {
  sizeBytes: number;
}
export interface ResourceVirtualMachineDiskSpec {
  id: string;
  name: string;
  type: string;
  sizeBytes: number;
}
export interface ResourceVirtualMachineCpuSpec {
  sockets: number;
  coresPerSocket: number;
}
export interface ResourceVirtualMachineSpec {
  cpu: ResourceVirtualMachineCpuSpec;
  name: string;
  disks: ResourceVirtualMachineDiskSpec[];
  memory: ResourceVirtualMachineMemorySpec;
}
export interface ResourceVirtualMachine {
  externalId: string;
  spec: ResourceVirtualMachineSpec;
  status: ResourceVirtualMachineStatus;
  provider: string;
}
export interface ResourceVulnerabilityEventSpec {
  owner: RorResourceOwnerReference;
  message: string;
}
export interface ResourceVulnerabilityEvent {
  spec: ResourceVulnerabilityEventSpec;
}
export interface ResourceSlackMessageStatus {
  result: number;
  timestamp: Time;
  error: any;
}
export interface ResourceSlackMessageSpec {
  channelId: string;
  message: string;
}
export interface ResourceSlackMessage {
  spec: ResourceSlackMessageSpec;
  status: ResourceSlackMessageStatus[];
}
export interface ResourceRouteSlackReceiver {
  channelId: string;
}
export interface ResourceRouteReceiver {
  slack: ResourceRouteSlackReceiver[];
}
export interface ResourceRouteMessageType {
  apiVersion: string;
  kind: string;
}
export interface ResourceRouteSpec {
  messageType: ResourceRouteMessageType;
  receivers: ResourceRouteReceiver;
}
export interface ResourceRoute {
  spec: ResourceRouteSpec;
}
export interface ResourceClusterVulnerabilityReportReportStatus {
  status: VulnerabilityStatus;
  until: Time;
  reason?: VulnerabilityDismissalReason;
  comment?: string;
  riskAssessment?: string;
}
export interface ResourceClusterVulnerabilityReportReportOwner {
  digest: string;
  repository: string;
  tag: string;
  resource: string;
  installedVersion: string;
  fixedVersion: string;
  namespace: string;
  ownerReferences: OwnerReference[];
}
export interface ResourceClusterVulnerabilityReportReport {
  severity: string;
  score: number;
  title: string;
  primaryLink: string;
  firstObserved: Time;
  lastObserved: Time;
  owners: ResourceClusterVulnerabilityReportReportOwner[];
  status: ResourceClusterVulnerabilityReportReportStatus;
}
export interface ResourceClusterVulnerabilityReportSummary {
  critical: number;
  high: number;
  medium: number;
  low: number;
  unknown: number;
}
export interface ResourceClusterVulnerabilityReport {
  summary: ResourceClusterVulnerabilityReportSummary;
  report: { [key: string]: ResourceClusterVulnerabilityReportReport };
}
export interface ResourceClusterComplianceReport {}
export interface ResourceConfigurationSpec {
  type: string;
  b64enc: boolean;
  data: string;
}
export interface ResourceConfiguration {
  spec: ResourceConfigurationSpec;
}
export interface ResourceProjectSpecRole {
  upn: string;
  name: string;
  role: string;
  email: string;
  phone: string;
}
export interface ResourceProjectSpec {
  projectName: string;
  description: string;
  active: boolean;
  createdTime: string;
  updatedTime: string;
  roles: ResourceProjectSpecRole[];
  workorder: string;
  serviceTag: string;
  tags: string[];
}
export interface ResourceProject {
  spec: ResourceProjectSpec;
}
export interface ResourceKubernetesClusterOrderStatusCondition {
  type: string;
  status: string;
  lastTransitionTime: string;
  reason: string;
  message: string;
}
export interface ResourceClusterOrderStatus {
  status: string;
  phase: string;
  conditions: ResourceKubernetesClusterOrderStatusCondition[];
  createdTime: string;
  updatedTime: string;
  lastObservedTime: string;
}
export interface ResourceClusterOrderSpecNodePool {
  name: string;
  machineClass: string;
  count: number;
}
export interface ResourceClusterOrderSpec {
  provider: string;
  clusterName: string;
  projectId: string;
  orderBy: string;
  environment: number;
  criticality: number;
  sensitivity: number;
  highAvailability: boolean;
  nodePools: ResourceClusterOrderSpecNodePool[];
  serviceTags?: { [key: string]: string };
  providerConfig?: { [key: string]: any };
  ownerGroup: string;
}
export interface ResourceClusterOrder {
  spec: ResourceClusterOrderSpec;
  status: ResourceClusterOrderStatus;
}
export interface ResourceKubernetesMachineClassStatus {
  name: string;
  cpu: string;
  memory: string;
  gpu: boolean;
}
export interface ResourceKubernetesMachineClassSpec {
  name: string;
  cpu: string;
  memory: string;
  gpu: boolean;
}
export interface ResourceKubernetesMachineClass {
  spec: ResourceKubernetesMachineClassSpec;
  status: ResourceKubernetesMachineClassStatus;
}
export interface ResourceWorkspaceStatus {
  datacenterId?: string;
  kubernetesClusters: ResourceKubernetesCluster[];
  availableMachineClasses: ResourceWorkspaceMachineClass[];
  defaultMachineClass: ResourceWorkspaceMachineClass;
  availableStorageClasses: ResourceWorkspaceStorageClass[];
  defaultStorageClass: ResourceWorkspaceStorageClass;
}
export interface ResourceWorkspaceStorageClass {
  name: string;
}
export interface ResourceWorkspaceMachineClass {
  name: string;
}
export interface ResourceWorkspaceSpec {
  kubernetesClusters: ResourceKubernetesCluster[];
  availableMachineClasses: ResourceWorkspaceMachineClass[];
  defaultMachineClass: ResourceWorkspaceMachineClass;
  availableStorageClasses: ResourceWorkspaceStorageClass[];
  defaultStorageClass: ResourceWorkspaceStorageClass;
}
export interface ResourceWorkspace {
  spec: ResourceWorkspaceSpec;
  status: ResourceWorkspaceStatus;
}
export interface ResourceProvider {}
export interface Time {}
export interface KubernetesClusterAgentStatusEndpoint {
  apiServer?: string;
  caCert?: string;
  egress?: string;
}
export interface KubernetesClusterAgentStatusNodesNodepools {
  name?: string;
  nodes: KubernetesClusterAgentStatusNodesNodepoolsNodes[];
}
export interface Quantity {
  Format: string;
}
export interface KubernetesClusterAgentStatusNodesNodepoolsNodesResource {
  capacity: Quantity;
  allocated: Quantity;
}
export interface KubernetesClusterAgentStatusNodesNodepoolsNodes {
  name?: string;
  cpu: KubernetesClusterAgentStatusNodesNodepoolsNodesResource;
  memory: KubernetesClusterAgentStatusNodesNodepoolsNodesResource;
  architecture?: string;
  kubernetesVersion?: string;
  osImage?: string;
  kernelVersion?: string;
  operatingSystem?: string;
}
export interface KubernetesClusterAgentStatusNodes {
  controlPlane: KubernetesClusterAgentStatusNodesNodepoolsNodes[];
  nodepools: KubernetesClusterAgentStatusNodesNodepools[];
}
export interface KubernetesClusterAgentStatus {
  clusterId?: string;
  clusterName?: string;
  kubernetesProvider?: string;
  az?: string;
  region?: string;
  country?: string;
  workspaceId?: string;
  environment?: string;
  datacenter?: string;
  nodes: KubernetesClusterAgentStatusNodes;
  versions?: { [key: string]: string };
  urls?: { [key: string]: string };
  endpoint: KubernetesClusterAgentStatusEndpoint;
  createdAt: Time;
  lastSeen: Time;
}
export interface KubernetesClusterCondition {
  type: string;
  status: string;
  lastTransitionTime: string;
  reason: string;
  message: string;
}
export interface KubernetesClusterEndpoint {
  name: string;
  address: string;
}
export interface KubernetesClusterVersion {
  name: string;
  version: string;
  branch: string;
}
export interface KubernetesClusterAutoscalingConfig {
  enabled: boolean;
  minReplicas: number;
  maxReplicas: number;
}
export interface KubernetesClusterNodePoolStatus {
  name: string;
  status: string;
  message: string;
  scale: number;
  machineClass: string;
  autoscaling: KubernetesClusterAutoscalingConfig;
  resources: KubernetesClusterStatusClusterStatusResources;
  nodes: string[];
}
export interface KubernetesClusterControlPlaneStatus {
  status: string;
  message: string;
  scale: number;
  machineClass: string;
  resources: KubernetesClusterStatusClusterStatusResources;
  nodes: string[];
}
export interface KubernetesClusterStatusPrice {
  monthly: number;
  yearly: number;
}
export interface Quantity {
  Format: string;
}
export interface KubernetesClusterStatusClusterStatusResource {
  capacity: Quantity;
  used: Quantity;
  percentage: number;
}
export interface KubernetesClusterStatusClusterStatusResources {
  cpu: KubernetesClusterStatusClusterStatusResource;
  memory: KubernetesClusterStatusClusterStatusResource;
  gpu: KubernetesClusterStatusClusterStatusResource;
  disk: KubernetesClusterStatusClusterStatusResource;
}
export interface KubernetesClusterClusterDetails {
  externalId: string;
  resources: KubernetesClusterStatusClusterStatusResources;
  price: KubernetesClusterStatusPrice;
  controlplane: KubernetesClusterControlPlaneStatus;
  nodepools: KubernetesClusterNodePoolStatus[];
}
export interface KubernetesClusterClusterState {
  cluster: KubernetesClusterClusterDetails;
  versions: KubernetesClusterVersion[];
  endpoints: KubernetesClusterEndpoint[];
  egressIP: string;
  lastUpdated: Time;
  lastUpdatedBy: string;
  created: Time;
}
export interface KubernetesClusterStatus {
  state: KubernetesClusterClusterState;
  phase: string;
  message?: string;
  workers?: number;
  conditions: KubernetesClusterCondition[];
}
export interface ResourceKubernetesClusterStatus {
  providerstatus: KubernetesClusterStatus;
  agentstatus: KubernetesClusterAgentStatus;
}
export interface KubernetesClusterTaint {
  key: string;
  value: string;
  effect: string;
}
export interface KubernetesClusterAutoscalingSpec {
  enabled: boolean;
  minReplicas: number;
  maxReplicas: number;
  scalingRules: string[];
}
export interface KubernetesClusterNodePool {
  machineClass: string;
  provider: string;
  version: string;
  name: string;
  replicas: number;
  autoscaling: KubernetesClusterAutoscalingSpec;
  metadata: KubernetesClusterSpecMetadataDetails;
  taint: KubernetesClusterTaint[];
  storage: KubernetesClusterStorage[];
  architecture?: string;
}
export interface KubernetesClusterWorkers {
  nodePools: KubernetesClusterNodePool[];
}
export interface KubernetesClusterStorage {
  class: string;
  path: string;
  size: string;
}
export interface KubernetesClusterSpecMetadataDetails {
  labels: { [key: string]: string };
  annotations: { [key: string]: string };
}
export interface KubernetesClusterSpecControlPlane {
  replicas: number;
  version: string;
  provider: string;
  machineClass: string;
  metadata: KubernetesClusterSpecMetadataDetails;
  storage: KubernetesClusterStorage[];
  architecture?: string;
}
export interface KubernetesClusterSpecTopology {
  version: string;
  controlplane: KubernetesClusterSpecControlPlane;
  workers: KubernetesClusterWorkers;
}
export interface KubernetesClusterSpecData {
  clusterUid: string;
  clusterId: string;
  provider: string;
  datacenter: string;
  region: string;
  zone: string;
  project: string;
  workspace: string;
  workorder: string;
  environment: string;
  networkNamespaceName: string;
}
export interface KubernetesClusterSpec {
  data: KubernetesClusterSpecData;
  topology: KubernetesClusterSpecTopology;
}
export interface ResourceContact {
  name?: string;
  email?: string;
  phone: string;
  role?: string;
}
export interface ResourceKubernetesClusterSpecMetadataDetails {
  criticality?: string;
  sensitivity?: string;
  description?: string;
  contacts?: ResourceContact[];
  slackChannels: string[];
}
export interface ResourceKubernetesClusterSpec {
  clusterMetadata: ResourceKubernetesClusterSpecMetadataDetails;
  vitiSpec: KubernetesClusterSpec;
}
export interface ResourceKubernetesCluster {
  spec: ResourceKubernetesClusterSpec;
  status: ResourceKubernetesClusterStatus;
}
export interface ResourceVirtualMachineClassSpecHardwareInstanceStorage {
  storageClass: string;
}
export interface ResourceVirtualMachineClassSpecHardware {
  cpus: number;
  instanceStorage: ResourceVirtualMachineClassSpecHardwareInstanceStorage;
}
export interface ResourceVirtualMachineClassSpec {
  description: string;
  hardware: ResourceVirtualMachineClassSpecHardware;
}
export interface ResourceVirtualMachineClass {
  spec: ResourceVirtualMachineClassSpec;
  status: { [key: string]: string };
}
export interface ResourceTanzuKubernetesReleaseStatusCondition {
  lastTransitionTime: string;
  message: string;
  reason: string;
  severity: string;
  status: string;
  type: string;
}
export interface ResourceTanzuKubernetesReleaseStatus {
  conditions: ResourceTanzuKubernetesReleaseStatusCondition[];
}
export interface ResourceTanzuKubernetesReleaseSpecNodeImageRef {
  apiVersion: string;
  fieldPath: string;
  kind: string;
  namespace: string;
  uid: string;
}
export interface ResourceTanzuKubernetesReleaseSpecImage {
  name: string;
  repository: string;
  tag: string;
}
export interface ResourceTanzuKubernetesReleaseSpec {
  images: ResourceTanzuKubernetesReleaseSpecImage[];
  kubernetesVersion: string;
  nodeImageRef: ResourceTanzuKubernetesReleaseSpecNodeImageRef;
  repository: string;
  version: string;
}
export interface ResourceTanzuKubernetesRelease {
  spec: ResourceTanzuKubernetesReleaseSpec;
  status: ResourceTanzuKubernetesReleaseStatus;
}
export interface ResourceTanzuKubernetesClusterStatusConditions {
  lastTransitionTime: string;
  message: string;
  reason: string;
  severity: string;
  status: string;
  type: string;
}
export interface ResourceTanzuKubernetesClusterStatusAPIEndpoints {
  host: string;
  port: number;
}
export interface ResourceTanzuKubernetesClusterStatus {
  apiEndpoints: ResourceTanzuKubernetesClusterStatusAPIEndpoints[];
  conditions: ResourceTanzuKubernetesClusterStatusConditions[];
  phase: string;
  totalWorkerReplicas: number;
  version: string;
}
export interface ResourceTanzuKubernetesClusterSpecTopologyNodePoolsVolumes {
  capasity: { [key: string]: string };
  mountPath: string;
  name: string;
  storageClass: string;
}
export interface ResourceTanzuKubernetesClusterSpecTopologyNodePoolsTkrReference {
  fieldPath: string;
  kind: string;
  name: string;
  namespace: string;
  uid: string;
}
export interface ResourceTanzuKubernetesClusterSpecTopologyNodePoolsTkr {
  reference: ResourceTanzuKubernetesClusterSpecTopologyNodePoolsTkrReference;
}
export interface ResourceTanzuKubernetesClusterSpecTopologyNodePoolsTaints {
  effect: string;
  key: string;
  timeAdded: string;
  value: string;
}
export interface ResourceTanzuKubernetesClusterSpecTopologyNodePools {
  failureDomain: string;
  labels: { [key: string]: string };
  name: string;
  nodeDrainTimeout: string;
  replicas: number;
  storageClass: string;
  taints: ResourceTanzuKubernetesClusterSpecTopologyNodePoolsTaints[];
  tkr: ResourceTanzuKubernetesClusterSpecTopologyNodePoolsTkr;
  vmClass: string;
  volumes: ResourceTanzuKubernetesClusterSpecTopologyNodePoolsVolumes[];
}
export interface ResourceTanzuKubernetesClusterSpecTopologyControlPlaneTkrReference {
  name: string;
  kind: string;
  namespace: string;
  uid: string;
}
export interface ResourceTanzuKubernetesClusterSpecTopologyControlPlaneTkr {
  reference: ResourceTanzuKubernetesClusterSpecTopologyControlPlaneTkrReference;
}
export interface ResourceTanzuKubernetesClusterSpecTopologyControlPlane {
  nodeDrainTimeout: string;
  replicas: number;
  storageClass: string;
  tkr: ResourceTanzuKubernetesClusterSpecTopologyControlPlaneTkr;
  vmClass: string;
}
export interface ResourceTanzuKubernetesClusterSpecTopology {
  controlPlane: ResourceTanzuKubernetesClusterSpecTopologyControlPlane;
  nodePools: ResourceTanzuKubernetesClusterSpecTopologyNodePools[];
}
export interface ResourceTanzuKubernetesClusterSpecSettingsStorage {
  classes: string[];
  defaultClass: string;
}
export interface ResourceTanzuKubernetesClusterSpecSettingsNetworkTrustAdditionalTrustedCA {
  data: string;
  name: string;
}
export interface ResourceTanzuKubernetesClusterSpecSettingsNetworkTrust {
  additionalTrustedCAs: ResourceTanzuKubernetesClusterSpecSettingsNetworkTrustAdditionalTrustedCA[];
}
export interface ResourceTanzuKubernetesClusterSpecSettingsNetworkServices {
  cidrBlocks: string[];
}
export interface ResourceTanzuKubernetesClusterSpecSettingsNetworkProxy {
  httpProxy: string;
  httpsProxy: string;
  noProxy: string;
}
export interface ResourceTanzuKubernetesClusterSpecSettingsNetworkPods {
  cidrBlocks: string[];
}
export interface ResourceTanzuKubernetesClusterSpecSettingsNetworkCni {
  name: string;
}
export interface ResourceTanzuKubernetesClusterSpecSettingsNetwork {
  cni: ResourceTanzuKubernetesClusterSpecSettingsNetworkCni;
  pods: ResourceTanzuKubernetesClusterSpecSettingsNetworkPods;
  proxy: ResourceTanzuKubernetesClusterSpecSettingsNetworkProxy;
  serviceDomain: string;
  services: ResourceTanzuKubernetesClusterSpecSettingsNetworkServices;
  trust: ResourceTanzuKubernetesClusterSpecSettingsNetworkTrust;
}
export interface ResourceTanzuKubernetesClusterSpecSettings {
  network: ResourceTanzuKubernetesClusterSpecSettingsNetwork;
  storage: ResourceTanzuKubernetesClusterSpecSettingsStorage;
}
export interface ResourceTanzuKubernetesClusterSpecDistribution {
  fullVersion: string;
  version: string;
}
export interface ResourceTanuzKuberntesClusterSpec {
  distribution: ResourceTanzuKubernetesClusterSpecDistribution;
  settings: ResourceTanzuKubernetesClusterSpecSettings;
  topology: ResourceTanzuKubernetesClusterSpecTopology;
}
export interface ResourceTanzuKubernetesCluster {
  spec: ResourceTanuzKuberntesClusterSpec;
  status: ResourceTanzuKubernetesClusterStatus;
}
export interface ResourceRbacAssessmentReport {
  report: ResourceVulnerabilityReportReport;
}
export interface ResourceConfigAuditReport {
  report: ResourceVulnerabilityReportReport;
}
export interface ResourceExposedSecretReport {
  report: ResourceVulnerabilityReportReport;
}
export interface ResourceVulnerabilityReportReportVulnerability {
  vulnerabilityID: string;
  severity: string;
  score: number;
  title: string;
  resource: string;
  primaryLink: string;
  installedVersion: string;
  fixedVersion: string;
}
export interface ResourceVulnerabilityReportReportArtifact {
  digest: string;
  repository: string;
  tag: string;
}
export interface AquaReportSummary {
  criticalCount: number;
  highCount: number;
  lowCount: number;
  mediumCount: number;
  total?: number;
}
export interface ResourceVulnerabilityReportReport {
  summary: AquaReportSummary;
  scanner: AquaReportScanner;
  artifact: ResourceVulnerabilityReportReportArtifact;
  updateTimestamp: string;
  vulnerabilities: ResourceVulnerabilityReportReportVulnerability[];
}
export interface ResourceVulnerabilityReport {
  report: ResourceVulnerabilityReportReport;
}
export interface ResourceSbomReportsComponentDep {
  ref?: string;
  dependsOn?: string[];
}
export interface ResourceSbomReportsComponentSupplierContact {
  name?: string;
  email?: string;
  phone?: string;
}
export interface ResourceSbomReportsComponentSupplier {
  name?: string;
  url?: string[];
  contact?: ResourceSbomReportsComponentSupplierContact[];
}
export interface ResourceSbomReportsComponentProperty {
  name?: string;
  value?: string;
}
export interface ResourceSbomReportsComponentLicenseDetails {
  id?: string;
  name?: string;
  url?: string;
}
export interface ResourceSbomReportsComponentLicense {
  expression?: string;
  license: ResourceSbomReportsComponentLicenseDetails;
}
export interface ResourceSbomReportsComponentHash {
  alg?: string;
  content?: string;
}
export interface ResourceSbomReportsComponent {
  bomRef?: string;
  type?: string;
  name?: string;
  group?: string;
  version?: string;
  purl?: string;
  hashes?: ResourceSbomReportsComponentHash[];
  licenses?: ResourceSbomReportsComponentLicense[];
  properties?: ResourceSbomReportsComponentProperty[];
  supplier: ResourceSbomReportsComponentSupplier;
}
export interface ResourceSbomReportsBomMetadataTools {
  components?: ResourceSbomReportsComponent[];
}
export interface ResourceSbomReportsBomMetadata {
  timestamp?: string;
  tools: ResourceSbomReportsBomMetadataTools;
  component: ResourceSbomReportsComponent;
}
export interface ResourceSbomReportsBom {
  bomFormat: string;
  specVersion: string;
  serialNumber?: string;
  version?: number;
  metadata: ResourceSbomReportsBomMetadata;
  components?: ResourceSbomReportsComponent[];
  dependencies?: ResourceSbomReportsComponentDep[];
}
export interface ResourceSbomReportsSummary {
  componentsCount: number;
  dependenciesCount: number;
}
export interface ResourceSbomReportsRegistry {
  server?: string;
}
export interface ResourceSbomReportsArtifact {
  repository?: string;
  tag?: string;
  digest?: string;
  mimeType?: string;
}
export interface AquaReportScanner {
  name: string;
  vendor: string;
  version: string;
}
export interface ResourceSbomReportsReport {
  scanner: AquaReportScanner;
  artifact: ResourceSbomReportsArtifact;
  registry: ResourceSbomReportsRegistry;
  summary: ResourceSbomReportsSummary;
  components: ResourceSbomReportsBom;
  updateTimestamp: string;
}
export interface ResourceSbomReport {
  report: ResourceSbomReportsReport;
}
export interface ResourceIngressClassSpecParameters {
  apiGroup: string;
  kind: string;
  name: string;
  namespace: string;
  scope: string;
}
export interface ResourceIngressClassSpec {
  controller: string;
  parameters: ResourceIngressClassSpecParameters;
}
export interface ResourceIngressClass {
  spec: ResourceIngressClassSpec;
}
export interface ResourceIngressStatusLoadBalancerIngress {
  hostname: string;
  ip: string;
}
export interface ResourceIngressStatusLoadBalancer {
  ingress: ResourceIngressStatusLoadBalancerIngress[];
}
export interface ResourceIngressStatus {
  loadBalancer: ResourceIngressStatusLoadBalancer;
}
export interface ResourceIngressSpecTls {
  hosts: string[];
  secretName: string;
}
export interface ResourceIngressSpecRulesHttpPaths {
  backend: ResourceIngressSpecRulesHttpPathsBackend;
  path: string;
  pathType: string;
}
export interface ResourceIngressSpecRulesHttp {
  paths: ResourceIngressSpecRulesHttpPaths[];
}
export interface ResourceIngressSpecRules {
  apiGroup: string;
  http: ResourceIngressSpecRulesHttp;
}
export interface ResourceIngressSpecBackendServicePort {
  name?: string;
  number?: number;
}
export interface ResourceIngressSpecBackendService {
  name?: string;
  port: ResourceIngressSpecBackendServicePort;
}
export interface ResourceIngressSpecBackendResource {
  apiGroup?: string;
  kind?: string;
  name?: string;
}
export interface ResourceIngressSpecRulesHttpPathsBackend {
  resource: ResourceIngressSpecBackendResource;
  service: ResourceIngressSpecBackendService;
}
export interface ResourceIngressSpec {
  defaultBackend: ResourceIngressSpecRulesHttpPathsBackend;
  ingressClassName: string;
  rules: ResourceIngressSpecRules[];
  tls: ResourceIngressSpecTls[];
}
export interface ResourceIngress {
  spec: ResourceIngressSpec;
  status: ResourceIngressStatus;
}
export interface ResourceDaemonSetStatus {
  numberReady: number;
  numberUnavailable: number;
  currentReplicas: number;
  numberAvailable: number;
  updatedNumberScheduled: number;
  desiredNumberScheduled: number;
  currentNumberScheduled: number;
}
export interface ResourceDaemonSet {
  status: ResourceDaemonSetStatus;
}
export interface ResourceStatefulSetStatus {
  replicas: number;
  availableReplicas: number;
  currentReplicas: number;
  readyReplicas: number;
  updatedReplicas: number;
}
export interface ResourceStatefulSet {
  status: ResourceStatefulSetStatus;
}
export interface ResourceReplicaSetStatus {
  availableReplicas: number;
  readyReplicas: number;
  replicas: number;
}
export interface ResourceReplicaSetSpecSelectorMatchExpressions {
  key: string;
  operator: string;
  values: string[];
}
export interface ResourceReplicaSetSpecSelector {
  matchExpressions: ResourceReplicaSetSpecSelectorMatchExpressions[];
  matchLabels: { [key: string]: string };
}
export interface ResourceReplicaSetSpec {
  replicas: number;
  selector: ResourceReplicaSetSpecSelector;
}
export interface ResourceReplicaSet {
  spec: ResourceReplicaSetSpec;
  status: ResourceReplicaSetStatus;
}
export interface ResourcePodStatus {
  message?: string;
  phase?: string;
  reason?: string;
  startTime?: string;
}
export interface ResourcePodSpecContainersPorts {
  name?: string;
  containerPort?: number;
  protocol?: string;
}
export interface ResourcePodSpecContainers {
  name?: string;
  image?: string;
  ports?: ResourcePodSpecContainersPorts[];
}
export interface ResourcePodSpec {
  containers?: ResourcePodSpecContainers[];
  serviceAccountName?: string;
  nodeName?: string;
}
export interface ResourcePod {
  spec: ResourcePodSpec;
  status: ResourcePodStatus;
}
export interface IntOrString {
  Type: number;
  IntVal: number;
  StrVal: string;
}
export interface ResourceServicePorts {
  appProtocol: string;
  name: string;
  port: number;
  protocol: string;
  targetPort: IntOrString;
}
export interface ResourceServiceSpec {
  type: string;
  selector: { [key: string]: string };
  ports: ResourceServicePorts[];
  clusterIP: string;
  clusterIPs: string[];
  externalIPs?: string[];
  externalName?: string;
  ipFamilies: string[];
  ipFamilyPolicy: string;
  internalTrafficPolicy: string;
  externalTrafficPolicy: string;
}
export interface ResourceService {
  spec: ResourceServiceSpec;
}
export interface ResourceCertificateStatusCondition {
  lastTransitionTime: string;
  observedGeneration: number;
  message: string;
  reason: string;
  status: string;
  type: string;
}
export interface ResourceCertificateStatus {
  notBefore: string;
  notAfter: string;
  renewalTime: string;
  conditions: ResourceCertificateStatusCondition[];
}
export interface ResourceCertificateSpecIssuerref {
  group: string;
  kind: string;
  name: string;
}
export interface ResourceCertificateSpec {
  dnsNames: string[];
  secretName: string;
  issuerRef: ResourceCertificateSpecIssuerref;
  usages?: string[];
}
export interface ResourceCertificate {
  spec: ResourceCertificateSpec;
  status: ResourceCertificateStatus;
}
export interface ResourceAppProjectSpec {
  description: string;
  sourceRepos: string[];
  destinations: ResourceApplicationSpecDestination[];
}
export interface ResourceAppProject {
  spec: ResourceAppProjectSpec;
}
export interface ResourceApplicationStatusSync {
  revision: string;
  status: string;
}
export interface ResourceApplicationStatusHealth {
  message: string;
  status: string;
}
export interface ResourceApplicationStatusOperationstate {
  startedAt: string;
  finishedAt: string;
  phase: string;
  status: string;
  message: string;
}
export interface ResourceApplicationStatus {
  sourceType: string;
  reconciledAt: string;
  operationState: ResourceApplicationStatusOperationstate;
  health: ResourceApplicationStatusHealth;
  sync: ResourceApplicationStatusSync;
}
export interface ResourceApplicationSpecSyncpolicyRetryBackoff {
  duration: string;
  factor: number;
  maxDuration: string;
}
export interface ResourceApplicationSpecSyncpolicyRetry {
  backoff?: ResourceApplicationSpecSyncpolicyRetryBackoff;
  limit: number;
}
export interface ResourceApplicationSpecSyncpolicyAutomated {
  allowEmpty: boolean;
  prune: boolean;
  selfHeal: boolean;
}
export interface ResourceApplicationSpecSyncpolicy {
  automated?: ResourceApplicationSpecSyncpolicyAutomated;
  retry?: ResourceApplicationSpecSyncpolicyRetry;
  syncOptions: string[];
}
export interface ResourceApplicationSpecSource {
  chart?: string;
  path?: string;
  repoURL: string;
  targetRevision: string;
}
export interface ResourceApplicationSpecDestination {
  name: string;
  namespace: string;
  server: string;
}
export interface ResourceApplicationSpec {
  destination: ResourceApplicationSpecDestination;
  project: string;
  source: ResourceApplicationSpecSource;
  syncPolicy: ResourceApplicationSpecSyncpolicy;
}
export interface ResourceApplication {
  spec: ResourceApplicationSpec;
  status: ResourceApplicationStatus;
}
export interface ResourcePolicyReportSummary {
  error: number;
  fail: number;
  pass: number;
  skip: number;
  warn: number;
}
export interface ResourcePolicyReportResultsResources {
  uid: string;
  apiVersion: string;
  kind: string;
  name: string;
}
export interface ResourcePolicyReportResults {
  policy: string;
  message: string;
  category: string;
  properties: { [key: string]: string };
  severity: string;
  result: string;
  resources: ResourcePolicyReportResultsResources[];
}
export interface ResourcePolicyReport {
  results: ResourcePolicyReportResults[];
  summary: ResourcePolicyReportSummary;
  lastReported?: string;
}
export interface ResourceStorageClass {
  allowVolumeExpansion: boolean;
  provisioner: string;
  reclaimPolicy: string;
  volumeBindingMode: string;
}
export interface ResourceDeploymentStatus {
  replicas: number;
  availableReplicas: number;
  readyReplicas: number;
  updatedReplicas: number;
}
export interface ResourceDeployment {
  status: ResourceDeploymentStatus;
}
export interface ResourcePersistentVolumeClaimStatus {
  accessModes: string[];
  capacity: { [key: string]: string };
  phase: string;
}
export interface ResourcePersistentVolumeClaimSpecResources {
  limits?: { [key: string]: string };
  requests: { [key: string]: string };
}
export interface ResourcePersistentVolumeClaimSpec {
  accessModes: string[];
  resources: ResourcePersistentVolumeClaimSpecResources;
  storageClassName: string;
  volumeMode: string;
  volumeName: string;
}
export interface ResourcePersistentVolumeClaim {
  spec: ResourcePersistentVolumeClaimSpec;
  status: ResourcePersistentVolumeClaimStatus;
}
export interface ResourceNodeStatusNodeinfo {
  architecture: string;
  bootID: string;
  containerRuntimeVersion: string;
  kernelVersion: string;
  kubeProxyVersion: string;
  kubeletVersion: string;
  machineID: string;
  operatingSystem: string;
  osImage: string;
  systemUUID: string;
}
export interface ResourceNodeStatusConditions {
  lastHeartbeatTime: string;
  lastTransitionTime: string;
  message: string;
  reason: string;
  status: string;
  type: string;
}
export interface ResourceNodeStatusCapacity {
  cpu: string;
  ephemeralStorage: string;
  memory: string;
  pods: string;
}
export interface ResourceNodeStatusAddresses {
  address: string;
  type: string;
}
export interface ResourceNodeStatus {
  addresses: ResourceNodeStatusAddresses[];
  capacity: ResourceNodeStatusCapacity;
  conditions: ResourceNodeStatusConditions[];
  nodeInfo: ResourceNodeStatusNodeinfo;
}
export interface ResourceNodeSpecTaints {
  effect: string;
  key: string;
}
export interface ResourceNodeSpec {
  podCIDR?: string;
  podCIDRs?: string[];
  providerID?: string;
  taints?: ResourceNodeSpecTaints[];
}
export interface ResourceNode {
  spec: ResourceNodeSpec;
  status: ResourceNodeStatus;
}
export interface ResourceNamespace {}
export interface ResourceTag {
  properties: { [key: string]: string };
  key: string;
  value: string;
}
export interface RorResourceOwnerReference {
  scope: string;
  subject: string;
}
export interface ResourceRorMeta {
  version?: string;
  lastReported?: string;
  internal?: boolean;
  hash?: string;
  ownerref: RorResourceOwnerReference;
  action?: string;
  tags?: ResourceTag[];
}
export interface FieldsV1 {}
export interface ManagedFieldsEntry {
  manager?: string;
  operation?: string;
  apiVersion?: string;
  time?: Time;
  fieldsType?: string;
  fieldsV1?: FieldsV1;
  subresource?: string;
}
export interface OwnerReference {
  apiVersion: string;
  kind: string;
  name: string;
  uid: string;
  controller?: boolean;
  blockOwnerDeletion?: boolean;
}
export interface Time {}
export interface ObjectMeta {
  name?: string;
  generateName?: string;
  namespace?: string;
  selfLink?: string;
  uid?: string;
  resourceVersion?: string;
  generation?: number;
  creationTimestamp?: Time;
  deletionTimestamp?: Time;
  deletionGracePeriodSeconds?: number;
  labels?: { [key: string]: string };
  annotations?: { [key: string]: string };
  ownerReferences?: OwnerReference[];
  finalizers?: string[];
  managedFields?: ManagedFieldsEntry[];
}
export interface Resource {
  kind?: string;
  apiVersion?: string;
  metadata: ObjectMeta;
  rormeta: ResourceRorMeta;
  namespace?: ResourceNamespace;
  node?: ResourceNode;
  persistentvolumeclaim?: ResourcePersistentVolumeClaim;
  deployment?: ResourceDeployment;
  storageclass?: ResourceStorageClass;
  policyreport?: ResourcePolicyReport;
  application?: ResourceApplication;
  appproject?: ResourceAppProject;
  certificate?: ResourceCertificate;
  service?: ResourceService;
  pod?: ResourcePod;
  replicaset?: ResourceReplicaSet;
  statefulset?: ResourceStatefulSet;
  daemonset?: ResourceDaemonSet;
  ingress?: ResourceIngress;
  ingressclass?: ResourceIngressClass;
  sbomreport?: ResourceSbomReport;
  vulnerabilityreport?: ResourceVulnerabilityReport;
  exposedsecretreport?: ResourceExposedSecretReport;
  configauditreport?: ResourceConfigAuditReport;
  rbacassessmentreport?: ResourceRbacAssessmentReport;
  tanzukubernetescluster?: ResourceTanzuKubernetesCluster;
  tanzukubernetesrelease?: ResourceTanzuKubernetesRelease;
  virtualmachineclass?: ResourceVirtualMachineClass;
  kubernetescluster?: ResourceKubernetesCluster;
  provider?: ResourceProvider;
  workspace?: ResourceWorkspace;
  kubernetesmachineclass?: ResourceKubernetesMachineClass;
  clusterorder?: ResourceClusterOrder;
  project?: ResourceProject;
  configuration?: ResourceConfiguration;
  clustercompliancereport?: ResourceClusterComplianceReport;
  clustervulnerabilityreport?: ResourceClusterVulnerabilityReport;
  route?: ResourceRoute;
  slackmessage?: ResourceSlackMessage;
  vulnerabilityevent?: ResourceVulnerabilityEvent;
  virtualmachine?: ResourceVirtualMachine;
  virtualmachinevulnerabilityinfo?: ResourceVirtualMachineVulnerabilityInfo;
  endpoints?: ResourceEndpoints;
  networkpolicy?: ResourceNetworkPolicy;
  datacenter?: ResourceDatacenter;
  backupjob?: ResourceBackupJob;
  backuprun?: ResourceBackupRun;
  machine?: ResourceMachine;
  manageddatabase?: ResourceManagedDatabase;
  config?: ResourceConfig;
  organizationalunit?: ResourceOrganizationalUnit;
  httproute?: ResourceHTTPRoute;
  gateway?: ResourceGateway;
  gatewayclass?: ResourceGatewayClass;
  unknown?: ResourceUnknown;
}
export interface ResourceSet {
  resources?: Resource[];
}
export interface ResourceQueryFilter {
  field?: string;
  value?: string;
  type?: string;
  operator?: string;
}
export interface ResourceQueryOrder {
  field?: string;
  descending?: boolean;
  index?: number;
}
export interface GroupVersionKind {
  Group: string;
  Version: string;
  Kind: string;
}
export interface ResourceQuery {
  versionkind: GroupVersionKind;
  uids?: string[];
  ownerrefs?: RorResourceOwnerReference[];
  fields?: string[];
  order?: ResourceQueryOrder[];
  filters?: ResourceQueryFilter[];
  offset?: number;
  limit?: number;
  relatedresources?: ResourceQuery[];
}
