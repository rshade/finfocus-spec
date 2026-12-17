// Copyright 2026 The FinFocus Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package pluginsdk

import (
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/registry"
)

const (
	metaManifestAuthor             = "manifest_author"
	metaManifestDescription        = "manifest_description"
	metaManifestInstallationMethod = "manifest_installation_method"
	metaManifestDownloadURL        = "manifest_download_url"
	metaManifestLicense            = "manifest_license"
	metaManifestHomepage           = "manifest_homepage"
	metaManifestRepository         = "manifest_repository"
	maxInstallationMethodBytes     = 64
	installMethodBinary            = "binary"
	installMethodContainer         = "container"
	installMethodScript            = "script"
	installMethodPackage           = "package"
)

type manifestFlags struct {
	output             string
	template           string
	author             string
	description        string
	installationMethod string
	downloadURL        string
	license            string
	homepage           string
	repository         string
}

func newManifestCommand(config ServeConfig) *cobra.Command {
	var flags manifestFlags
	cmd := &cobra.Command{
		Use:   cliCommandManifest,
		Short: "Write a plugin manifest from reported plugin info",
		Long: "Write canonical plugin manifest JSON or YAML. Name, version, spec version, " +
			"providers, capabilities, and cost-service methods come from the binary.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return failCLI(cmd.Context(), runManifest(cmd, config, flags))
		},
	}
	cmd.Flags().StringVar(&flags.output, "output", "", "write the manifest to this .json, .yaml, or .yml path")
	cmd.Flags().StringVar(&flags.template, "template", "", "manifest whose author-owned fields are kept")
	cmd.Flags().StringVar(
		&flags.author, "author", "", "author; a template or metadata may supply it",
	)
	cmd.Flags().StringVar(&flags.description, "description", "", "manifest description")
	cmd.Flags().StringVar(&flags.installationMethod, "installation-method", "", "binary, container, script, or package")
	cmd.Flags().StringVar(&flags.downloadURL, "download-url", "", "optional download URL")
	cmd.Flags().StringVar(&flags.license, "license", "", "SPDX license; a template or metadata may supply it")
	cmd.Flags().StringVar(&flags.homepage, "homepage", "", "homepage URL; a template or metadata may supply it")
	cmd.Flags().StringVar(&flags.repository, "repository", "", "repository URL; a template or metadata may supply it")
	return cmd
}

func runManifest(cmd *cobra.Command, config ServeConfig, flags manifestFlags) error {
	asYAML, err := resolveManifestEncoding(commandFormat(cmd), flags.output)
	if err != nil {
		return err
	}
	tmpl, err := loadManifestTemplate(flags.template)
	if err != nil {
		return err
	}
	info, err := loadReportedInfo(cmd.Context(), config)
	if err != nil {
		return err
	}
	manifest, err := assembleManifest(info, tmpl, flags, config.Plugin, config.TypeRegistry != nil)
	if err != nil {
		return err
	}
	return writeManifest(cmd, manifest, flags.output, asYAML)
}

func loadManifestTemplate(path string) (*pbc.PluginManifest, error) {
	if strings.TrimSpace(path) == "" {
		return &pbc.PluginManifest{}, nil
	}
	manifest, err := LoadManifest(path)
	if err != nil {
		return nil, validationf("%s", err.Error())
	}
	return manifest, nil
}

func assembleManifest(
	info *pbc.GetPluginInfoResponse,
	tmpl *pbc.PluginManifest,
	flags manifestFlags,
	plugin Plugin,
	hasTypeRegistry bool,
) (*pbc.PluginManifest, error) {
	out := cloneManifest(tmpl)
	if err := applyReportedMetadata(out, info); err != nil {
		return nil, err
	}
	if err := applyReportedSpecification(out, info, plugin, hasTypeRegistry); err != nil {
		return nil, err
	}
	if err := applySupplements(out, flags, info.GetMetadata()); err != nil {
		return nil, err
	}
	return out, nil
}

func cloneManifest(tmpl *pbc.PluginManifest) *pbc.PluginManifest {
	if tmpl == nil {
		return &pbc.PluginManifest{}
	}
	if cloned := proto.CloneOf(tmpl); cloned != nil {
		return cloned
	}
	return &pbc.PluginManifest{}
}

func applyReportedMetadata(out *pbc.PluginManifest, info *pbc.GetPluginInfoResponse) error {
	version := stripManifestVersionPrefix(info.GetVersion())
	if info.GetName() == "" || version == "" {
		return validationf("plugin name and version are required")
	}
	ensureMetadata(out)
	out.Metadata.Name = info.GetName()
	out.Metadata.Version = version
	return nil
}

func applyReportedSpecification(
	out *pbc.PluginManifest,
	info *pbc.GetPluginInfoResponse,
	plugin Plugin,
	hasTypeRegistry bool,
) error {
	spec := stripManifestVersionPrefix(info.GetSpecVersion())
	if !isStrictSpecVersion(spec) {
		return validationf("spec_version must be major.minor.patch after removing a leading v")
	}
	if len(info.GetProviders()) == 0 {
		return validationf("supported providers are empty")
	}
	capabilities, err := manifestCapabilityNames(info.GetCapabilities())
	if err != nil {
		return err
	}
	resources, err := mergeSupportedResources(
		info.GetSupportedResources(),
		out.GetSpecification().GetSupportedResources(),
	)
	if err != nil {
		return err
	}
	ensureSpecification(out)
	out.Specification.SpecVersion = spec
	out.Specification.SupportedProviders = append([]string(nil), info.GetProviders()...)
	out.Specification.Capabilities = capabilities
	out.Specification.SupportedResources = resources
	applyServiceDefinition(out, plugin, hasTypeRegistry)
	return nil
}

func applyServiceDefinition(out *pbc.PluginManifest, plugin Plugin, hasTypeRegistry bool) {
	ensureSpecification(out)
	if out.GetSpecification().GetServiceDefinition() == nil {
		out.Specification.ServiceDefinition = &pbc.ServiceDefinition{}
	}
	service := out.GetSpecification().GetServiceDefinition()
	service.ServiceName = manifestServiceName
	service.PackageName = manifestPackageName
	service.Methods = costSourceMethods(plugin, hasTypeRegistry)
}

func applySupplements(out *pbc.PluginManifest, flags manifestFlags, meta map[string]string) error {
	author := firstNonEmpty(flags.author, out.GetMetadata().GetAuthor(), meta[metaManifestAuthor])
	if author == "" {
		return validationf("author is required")
	}
	description := firstNonEmpty(flags.description, out.GetMetadata().GetDescription(), meta[metaManifestDescription])
	if description == "" {
		return validationf("description is required")
	}
	methodRaw := supplementMethod(out, flags.installationMethod, meta)
	if methodRaw == "" {
		return validationf("installation method is required")
	}
	method, err := parseInstallationMethod(methodRaw)
	if err != nil {
		return err
	}
	ensureMetadata(out)
	out.Metadata.Author = author
	out.Metadata.Description = description
	applyOptionalMetadata(out, flags, meta)
	ensureInstallation(out)
	out.Installation.InstallationMethod = method
	url := firstNonEmpty(
		flags.downloadURL, out.GetInstallation().GetDownloadUrl(), meta[metaManifestDownloadURL],
	)
	if url != "" {
		out.Installation.DownloadUrl = url
	}
	return nil
}

func supplementMethod(out *pbc.PluginManifest, flag string, meta map[string]string) string {
	current := installationMethodLabel(out.GetInstallation().GetInstallationMethod())
	return firstNonEmpty(flag, current, meta[metaManifestInstallationMethod])
}

func applyOptionalMetadata(out *pbc.PluginManifest, flags manifestFlags, meta map[string]string) {
	license := firstNonEmpty(flags.license, out.GetMetadata().GetLicense(), meta[metaManifestLicense])
	if license != "" {
		out.Metadata.License = license
	}
	homepage := firstNonEmpty(flags.homepage, out.GetMetadata().GetHomepage(), meta[metaManifestHomepage])
	if homepage != "" {
		out.Metadata.Homepage = homepage
	}
	repo := firstNonEmpty(flags.repository, out.GetMetadata().GetRepository(), meta[metaManifestRepository])
	if repo != "" {
		out.Metadata.Repository = repo
	}
}

func mergeSupportedResources(
	info, template map[string]*pbc.ProviderResources,
) (map[string]*pbc.ProviderResources, error) {
	if len(info) == 0 {
		return template, nil
	}
	out := make(map[string]*pbc.ProviderResources, len(info))
	for provider, entry := range info {
		merged, err := mergeOneProvider(provider, entry, template[provider])
		if err != nil {
			return nil, err
		}
		out[provider] = merged
	}
	return out, nil
}

func mergeOneProvider(provider string, entry, template *pbc.ProviderResources) (*pbc.ProviderResources, error) {
	if entry == nil {
		return nil, validationf("supported_resources[%q] is nil", provider)
	}
	if len(entry.GetResourceTypes()) == 0 {
		return nil, validationf("supported_resources[%q] has no resource types", provider)
	}
	merged := proto.CloneOf(entry)
	merged.BillingModes = nonEmptyOrCopy(merged.GetBillingModes(), template.GetBillingModes())
	merged.Regions = nonEmptyOrCopy(merged.GetRegions(), template.GetRegions())
	return merged, nil
}

// nonEmptyOrCopy keeps a cloned binary list when it names something. An absent
// list is a fresh copy of the template list, so the result does not alias either
// input. An empty fallback is nil.
func nonEmptyOrCopy(primary, fallback []string) []string {
	if len(primary) > 0 {
		return primary
	}
	return append([]string(nil), fallback...)
}

func manifestCapabilityNames(capabilities []pbc.PluginCapability) ([]string, error) {
	out := make([]string, 0, len(capabilities))
	seen := make(map[string]struct{}, len(capabilities))
	for _, capability := range capabilities {
		name := registry.ManifestCapabilityName(capability)
		if name == "" {
			return nil, validationf("capability %d has no manifest name", capability)
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return out, nil
}

func writeManifest(cmd *cobra.Command, manifest *pbc.PluginManifest, output string, asYAML bool) error {
	if !isStrictSpecVersion(manifest.GetSpecification().GetSpecVersion()) {
		return validationf("spec_version must be major.minor.patch after removing a leading v")
	}
	raw, err := MarshalManifestJSON(manifest)
	if err != nil {
		return internalf("marshaling manifest: %s", err.Error())
	}
	if validateErr := registry.ValidatePluginManifest(raw); validateErr != nil {
		return validationf("%s", validateErr.Error())
	}
	if output != "" {
		if saveErr := SaveManifest(output, manifest); saveErr != nil {
			return validationf("%s", saveErr.Error())
		}
		return nil
	}
	return writeManifestStdout(cmd, manifest, raw, asYAML)
}

func writeManifestStdout(cmd *cobra.Command, manifest *pbc.PluginManifest, raw []byte, asYAML bool) error {
	payload := raw
	if asYAML {
		encoded, err := MarshalManifestYAML(manifest)
		if err != nil {
			return internalf("marshaling manifest yaml: %s", err.Error())
		}
		payload = encoded
	}
	if _, err := cmd.OutOrStdout().Write(payload); err != nil {
		return internalf("writing manifest: %s", err.Error())
	}
	return nil
}

func resolveManifestEncoding(format, path string) (bool, error) {
	flagKind, err := manifestFormatKind(format)
	if err != nil {
		return false, err
	}
	extKind, err := outputFormatKind(path)
	if err != nil {
		return false, err
	}
	if flagKind != "" && extKind != "" && flagKind != extKind {
		return false, validationf("format %q does not match output extension %q", format, filepath.Ext(path))
	}
	return flagKind == formatYAML || (flagKind == "" && extKind == formatYAML), nil
}

func manifestFormatKind(format string) (string, error) {
	switch format {
	case "":
		return "", nil
	case formatJSON:
		return formatJSON, nil
	case formatYAML, formatYML, formatHuman:
		return formatYAML, nil
	default:
		return "", validationf("unsupported format %q", format)
	}
}

func outputFormatKind(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case extJSON:
		return formatJSON, nil
	case extYAML, extYML:
		return formatYAML, nil
	default:
		return "", validationf("unsupported manifest file extension %q", filepath.Ext(path))
	}
}

func parseInstallationMethod(raw string) (pbc.InstallationMethod, error) {
	value := strings.TrimSpace(raw)
	if len(value) > maxInstallationMethodBytes {
		return 0, validationf("installation method is not one of binary, container, script, package")
	}
	switch strings.ToLower(value) {
	case installMethodBinary, "installation_method_binary":
		return pbc.InstallationMethod_INSTALLATION_METHOD_BINARY, nil
	case installMethodContainer, "installation_method_container":
		return pbc.InstallationMethod_INSTALLATION_METHOD_CONTAINER, nil
	case installMethodScript, "installation_method_script":
		return pbc.InstallationMethod_INSTALLATION_METHOD_SCRIPT, nil
	case installMethodPackage, "installation_method_package":
		return pbc.InstallationMethod_INSTALLATION_METHOD_PACKAGE, nil
	default:
		return 0, validationf("installation method %q is not one of binary, container, script, package", value)
	}
}

func installationMethodLabel(method pbc.InstallationMethod) string {
	switch method {
	case pbc.InstallationMethod_INSTALLATION_METHOD_BINARY:
		return installMethodBinary
	case pbc.InstallationMethod_INSTALLATION_METHOD_CONTAINER:
		return installMethodContainer
	case pbc.InstallationMethod_INSTALLATION_METHOD_SCRIPT:
		return installMethodScript
	case pbc.InstallationMethod_INSTALLATION_METHOD_PACKAGE:
		return installMethodPackage
	case pbc.InstallationMethod_INSTALLATION_METHOD_UNSPECIFIED:
		return ""
	default:
		return ""
	}
}

func stripManifestVersionPrefix(raw string) string {
	value := strings.TrimSpace(raw)
	if strings.HasPrefix(value, "v") || strings.HasPrefix(value, "V") {
		return value[1:]
	}
	return value
}

func isStrictSpecVersion(value string) bool {
	major, rest, ok := strings.Cut(value, ".")
	if !ok || !isSpecVersionPart(major) {
		return false
	}
	minor, patch, ok := strings.Cut(rest, ".")
	if !ok || strings.Contains(patch, ".") {
		return false
	}
	return isSpecVersionPart(minor) && isSpecVersionPart(patch)
}

func isSpecVersionPart(part string) bool {
	if part == "" || (part[0] == '0' && len(part) > 1) {
		return false
	}
	for i := range len(part) {
		if part[i] < '0' || part[i] > '9' {
			return false
		}
	}
	return true
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func ensureMetadata(manifest *pbc.PluginManifest) {
	if manifest.GetMetadata() == nil {
		manifest.Metadata = &pbc.PluginMetadata{}
	}
}

func ensureSpecification(manifest *pbc.PluginManifest) {
	if manifest.GetSpecification() == nil {
		manifest.Specification = &pbc.PluginSpecification{}
	}
}

func ensureInstallation(manifest *pbc.PluginManifest) {
	if manifest.GetInstallation() == nil {
		manifest.Installation = &pbc.InstallationSpec{}
	}
}
