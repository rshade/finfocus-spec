# Contract: Black-Box Conformance Runner Go API (`sdk/go/testing` & `sdk/go/pluginsdk`)

## Core Harness & Suite Extensions (`sdk/go/testing`)

```go
func NewTestHarnessWithConn(conn grpc.ClientConnInterface) *TestHarness

func (s *ConformanceSuite) RunConn(conn grpc.ClientConnInterface) (*ConformanceResult, error)
func (s *ConformanceSuite) RunCategoryConn(conn grpc.ClientConnInterface, category TestCategory) (*CategoryResult, error)

func RunConformanceWithConn(conn grpc.ClientConnInterface, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
func RunConformanceOnAddress(address string, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
func RunConformanceOnAddressContext(ctx context.Context, address string, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
```

## Transport & Binary Lifecycle (`sdk/go/testing`)

```go
func ParsePortAnnouncement(line string) (int, error)
func DialTCP(ctx context.Context, address string, dialOpts ...grpc.DialOption) (*grpc.ClientConn, error)

func NewBinaryHarness(cfg BinaryConfig) *BinaryHarness
func (h *BinaryHarness) Start(ctx context.Context) error
func (h *BinaryHarness) Stop() error
func (h *BinaryHarness) Conn() *grpc.ClientConn
func (h *BinaryHarness) Client() pbc.CostSourceServiceClient
func (h *BinaryHarness) Address() string
func (h *BinaryHarness) Port() int
func (h *BinaryHarness) Stderr() string

func RunBinaryConformance(cfg BinaryConfig, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
func RunBinaryConformanceContext(ctx context.Context, cfg BinaryConfig, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
```

## Optional Service `*WithConn` Entry Points (`sdk/go/testing`)

```go
func RunAllocatorConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunContractCommitmentConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunCostEventSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunInvoiceDatasetConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunLicenseEntitlementConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunCostParseConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface, config CostParseConformanceConfig)
func RunPolicySourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunScorerConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunSupportLifecycleSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunUsageSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
func RunVulnerabilitySourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface)
```

## `sdk/go/pluginsdk` Re-exports

```go
type BinaryConfig = plugintesting.BinaryConfig

func RunConformanceWithConn(conn grpc.ClientConnInterface, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
func RunConformanceOnAddress(address string, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
func RunBinaryConformance(cfg BinaryConfig, level ConformanceLevel, opts ...ConformanceOption) (*ConformanceResult, error)
```
