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
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/rs/zerolog"
	ax "github.com/rshade/ax-go"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/registry"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const (
	manifestServiceName = "CostSourceService"
	manifestPackageName = "finfocus.v1"
	settingTypePrefix   = "PLUGIN_SETTING_TYPE_"
)

type infoView struct {
	Name                string        `json:"name"`
	Version             string        `json:"version"`
	SpecVersion         string        `json:"spec_version"`
	Providers           []string      `json:"providers"`
	Capabilities        []string      `json:"capabilities"`
	Settings            []settingView `json:"settings"`
	SupportsRefreshData bool          `json:"refresh_data"`
}

type settingView struct {
	Key          string   `json:"key"`
	Type         string   `json:"type"`
	Required     bool     `json:"required"`
	Secret       bool     `json:"secret"`
	Env          string   `json:"env"`
	Description  string   `json:"description,omitempty"`
	EnumValues   []string `json:"enum_values,omitempty"`
	DefaultValue string   `json:"default_value,omitempty"`
}

type configCheckView struct {
	OK      bool `json:"ok"`
	Checked int  `json:"checked"`
}

func newInfoCommand(config ServeConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   cliCommandInfo,
		Short: "Print plugin name, capabilities, and settings",
		Long: "Print the plugin info a host would see. Secret defaults are omitted. " +
			"The environment is not read.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return failCLI(cmd.Context(), runInfo(cmd, config))
		},
	}
	return cmd
}

func newValidateConfigCommand(config ServeConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   cliCommandValidateConfig,
		Short: "Check advertised settings against the environment",
		Long: "Check each advertised setting against its environment variable. " +
			"Errors name the key and the rule, not the value.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return failCLI(cmd.Context(), runValidateConfig(cmd, config))
		},
	}
	return cmd
}

func runInfo(cmd *cobra.Command, config ServeConfig) error {
	format, err := inspectionFormat(cmd)
	if err != nil {
		return err
	}
	info, err := loadReportedInfo(cmd.Context(), config)
	if err != nil {
		return err
	}
	view, err := infoViewFrom(info, config.RefreshData != nil)
	if err != nil {
		return err
	}
	if format == formatHuman {
		return writeHumanInfo(cmd.OutOrStdout(), view)
	}
	return ax.WriteJSON(cmd.OutOrStdout(), ax.NewEnvelope(cmd.Context(), view))
}

func runValidateConfig(cmd *cobra.Command, config ServeConfig) error {
	format, err := inspectionFormat(cmd)
	if err != nil {
		return err
	}
	info, err := loadReportedInfo(cmd.Context(), config)
	if err != nil {
		return err
	}
	if checkErr := checkAdvertisedSettings(info.GetSettings()); checkErr != nil {
		return checkErr
	}
	view := configCheckView{OK: true, Checked: len(info.GetSettings())}
	if format == formatHuman {
		_, writeErr := fmt.Fprintf(cmd.OutOrStdout(), "ok\nchecked: %d\n", view.Checked)
		if writeErr != nil {
			return internalf("writing config check: %s", writeErr.Error())
		}
		return nil
	}
	return ax.WriteJSON(cmd.OutOrStdout(), ax.NewEnvelope(cmd.Context(), view))
}

func inspectionFormat(cmd *cobra.Command) (string, error) {
	switch format := commandFormat(cmd); format {
	case "", formatJSON, formatHuman:
		return format, nil
	default:
		return "", validationf("unsupported format %q", format)
	}
}

func commandFormat(cmd *cobra.Command) string {
	if cmd == nil {
		return ""
	}
	if format, ok := changedFormat(cmd.Flags()); ok {
		return format
	}
	format, _ := changedFormat(cmd.InheritedFlags())
	return format
}

func changedFormat(flags *pflag.FlagSet) (string, bool) {
	if flags == nil {
		return "", false
	}
	flag := flags.Lookup("format")
	if flag == nil || !flag.Changed {
		return "", false
	}
	return strings.ToLower(strings.TrimSpace(flag.Value.String())), true
}

func loadReportedInfo(ctx context.Context, config ServeConfig) (*pbc.GetPluginInfoResponse, error) {
	if config.Plugin == nil {
		return nil, validationf("plugin is required")
	}
	if err := validateStaticPluginInfo(config.PluginInfo); err != nil {
		return nil, err
	}
	resp, err := reportedInfoFromServer(ctx, config)
	if err != nil {
		return nil, classifyPluginInfoError(err)
	}
	return resp, nil
}

func validateStaticPluginInfo(info *PluginInfo) error {
	if info == nil {
		return nil
	}
	if err := info.Validate(); err != nil {
		return validationf("%s", err.Error())
	}
	return nil
}

func reportedInfoFromServer(ctx context.Context, config ServeConfig) (*pbc.GetPluginInfoResponse, error) {
	logger := zerolog.Nop()
	server := NewServerWithOptions(config.Plugin, config.Registry, &logger, config.PluginInfo)
	explicit := config.PluginInfo != nil && len(config.PluginInfo.Capabilities) > 0
	server.setTypeRegistry(config.TypeRegistry, explicit)
	return server.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
}

func classifyPluginInfoError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return internalf("%s", err.Error())
	}
	msg := st.Message()
	switch st.Code() { //nolint:exhaustive // Unimplemented and InvalidArgument are the only special cases.
	case codes.Unimplemented:
		return validationf("plugin info is not configured; set PluginInfo or implement PluginInfoProvider")
	case codes.InvalidArgument:
		return validationf("%s", msg)
	default:
		if strings.Contains(strings.ToLower(msg), "invalid") {
			return validationf("%s", msg)
		}
		return internalf("%s", msg)
	}
}

type refreshDataPreview struct {
	Action string `json:"action"`
	Plugin string `json:"plugin"`
}

func newRefreshDataCommand(config ServeConfig) *cobra.Command {
	return &cobra.Command{
		Use:   cliCommandRefreshData,
		Short: "Download or refresh local plugin data",
		Long: "Run the plugin's data refresh hook without starting the gRPC server. " +
			"Progress is written to stderr. Interrupt and SIGTERM cancel the hook context. " +
			"With --dry-run, print the planned action without running the hook.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runRefreshData(cmd, config)
		},
	}
}

func runRefreshData(cmd *cobra.Command, config ServeConfig) error {
	ctx := cmd.Context()
	if ax.DryRunFromContext(ctx) {
		return ax.WriteJSON(cmd.OutOrStdout(), ax.NewEnvelope(ctx, refreshDataPreview{
			Action: cliCommandRefreshData,
			Plugin: pluginCLIName(config),
		}))
	}
	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := config.RefreshData(runCtx); err != nil {
		return refreshDataError(ctx, err)
	}
	return nil
}

// refreshDataError keeps the code, exit status, and hints of an *ax.Error from
// the hook. It copies the error, which the plugin owns, so that the message can
// include any text the plugin wrapped around it.
func refreshDataError(ctx context.Context, err error) error {
	var axErr *ax.Error
	if errors.As(err, &axErr) && axErr != nil {
		structured := *axErr
		structured.Message = err.Error()
		return &structured
	}
	return dryRunError(ctx, errCodeInternal, err.Error(), ax.ExitInternal, ax.WithErrorCause(err))
}

func infoViewFrom(info *pbc.GetPluginInfoResponse, supportsRefreshData bool) (infoView, error) {
	names, err := manifestCapabilityNames(info.GetCapabilities())
	if err != nil {
		return infoView{}, err
	}
	return infoView{
		Name:                info.GetName(),
		Version:             info.GetVersion(),
		SpecVersion:         info.GetSpecVersion(),
		Providers:           nonNilStrings(info.GetProviders()),
		Capabilities:        nonNilStrings(names),
		Settings:            settingViews(info.GetSettings()),
		SupportsRefreshData: supportsRefreshData,
	}, nil
}

func settingViews(settings []*pbc.PluginSetting) []settingView {
	out := make([]settingView, 0, len(settings))
	for _, setting := range settings {
		if setting == nil {
			continue
		}
		out = append(out, settingViewFrom(setting))
	}
	return out
}

func settingViewFrom(setting *pbc.PluginSetting) settingView {
	view := settingView{
		Key:         setting.GetKey(),
		Type:        settingTypeName(setting.GetType()),
		Required:    setting.GetRequired(),
		Secret:      setting.GetSecret(),
		Env:         setting.GetEnv(),
		Description: setting.GetDescription(),
	}
	if values := setting.GetEnumValues(); len(values) > 0 {
		view.EnumValues = append([]string(nil), values...)
	}
	if !setting.GetSecret() {
		view.DefaultValue = setting.GetDefaultValue()
	}
	return view
}

func settingTypeName(typ pbc.PluginSettingType) string {
	if typ == pbc.PluginSettingType_PLUGIN_SETTING_TYPE_UNSPECIFIED {
		return "unspecified"
	}
	value := typ.Descriptor().Values().ByNumber(typ.Number())
	if value == nil {
		return "unknown"
	}
	return strings.ToLower(strings.TrimPrefix(string(value.Name()), settingTypePrefix))
}

func writeHumanInfo(w io.Writer, view infoView) error {
	var b strings.Builder
	fmt.Fprintf(&b, "name: %s\n", view.Name)
	fmt.Fprintf(&b, "version: %s\n", view.Version)
	fmt.Fprintf(&b, "spec_version: %s\n", view.SpecVersion)
	fmt.Fprintf(&b, "providers: %s\n", strings.Join(view.Providers, ", "))
	fmt.Fprintf(&b, "capabilities: %s\n", strings.Join(view.Capabilities, ", "))
	fmt.Fprintf(&b, "refresh_data: %t\n", view.SupportsRefreshData)
	b.WriteString("settings:\n")
	for _, setting := range view.Settings {
		writeHumanSetting(&b, setting)
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return internalf("writing info: %s", err.Error())
	}
	return nil
}

func writeHumanSetting(b *strings.Builder, setting settingView) {
	fmt.Fprintf(b, "  - key: %s\n", setting.Key)
	fmt.Fprintf(b, "    type: %s\n", setting.Type)
	fmt.Fprintf(b, "    required: %t\n", setting.Required)
	fmt.Fprintf(b, "    secret: %t\n", setting.Secret)
	fmt.Fprintf(b, "    env: %s\n", setting.Env)
	if setting.Description != "" {
		fmt.Fprintf(b, "    description: %s\n", setting.Description)
	}
	if len(setting.EnumValues) > 0 {
		fmt.Fprintf(b, "    enum_values: %s\n", strings.Join(setting.EnumValues, ", "))
	}
	if setting.DefaultValue != "" {
		fmt.Fprintf(b, "    default_value: %s\n", setting.DefaultValue)
	}
}

func checkAdvertisedSettings(settings []*pbc.PluginSetting) error {
	problems := make([]string, 0)
	for _, setting := range settings {
		if problem := settingProblem(setting); problem != "" {
			problems = append(problems, problem)
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return validationf("%s", strings.Join(problems, "; "))
}

func settingProblem(setting *pbc.PluginSetting) string {
	if setting == nil {
		return "setting is nil"
	}
	value := os.Getenv(setting.GetEnv())
	if value == "" {
		if setting.GetRequired() && setting.GetDefaultValue() == "" {
			return fmt.Sprintf("required setting %q (env %s) is unset", setting.GetKey(), setting.GetEnv())
		}
		return ""
	}
	err := plugintesting.CheckPluginSettingValue(setting, value)
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%s (env %s)", err.Error(), setting.GetEnv())
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// costSourceMethods returns CostSourceService RPC names this process serves,
// in proto declaration order. BatchCost is always included because the server
// has a fallback. Other optional methods are included only when implemented.
func costSourceMethods(plugin Plugin, hasTypeRegistry bool) []string {
	have := alwaysServedCostMethods()
	addOptionalCostMethods(plugin, hasTypeRegistry, have)
	all := registry.AllServiceMethods()
	out := make([]string, 0, len(all))
	for _, name := range all {
		if have[name] {
			out = append(out, name)
		}
	}
	return out
}

func alwaysServedCostMethods() map[string]bool {
	return map[string]bool{
		"Name":             true,
		"Supports":         true,
		"GetActualCost":    true,
		"GetProjectedCost": true,
		"GetPricingSpec":   true,
		"EstimateCost":     true,
		"GetPluginInfo":    true,
		"BatchCost":        true,
	}
}

func addOptionalCostMethods(plugin Plugin, hasTypeRegistry bool, have map[string]bool) {
	if plugin == nil {
		markResolve(hasTypeRegistry, have)
		return
	}
	markMethod(have, "GetRecommendations", hasInterface[RecommendationsProvider](plugin))
	markMethod(have, "DismissRecommendation", hasInterface[DismissProvider](plugin))
	markMethod(have, "GetRecommendationHistory", hasInterface[RecommendationHistoryProvider](plugin))
	markMethod(have, "GetBudgets", hasInterface[BudgetsProvider](plugin))
	markMethod(have, "GetCarbonEmissions", hasInterface[HistoricalCarbonProvider](plugin))
	markMethod(have, "DryRun", hasInterface[DryRunHandler](plugin))
	markMethod(have, "BatchCost", hasInterface[BatchCostHandler](plugin))
	markMethod(have, "ResolveResourceTypes", hasInterface[ResolveResourceTypesProvider](plugin) || hasTypeRegistry)
}

func markResolve(hasTypeRegistry bool, have map[string]bool) {
	if hasTypeRegistry {
		have["ResolveResourceTypes"] = true
	}
}

func markMethod(have map[string]bool, name string, present bool) {
	if present {
		have[name] = true
	}
}

func hasInterface[T any](plugin Plugin) bool {
	_, ok := plugin.(T)
	return ok
}
