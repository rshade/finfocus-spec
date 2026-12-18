import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class DiscoverySource(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    DISCOVERY_SOURCE_UNSPECIFIED: _ClassVar[DiscoverySource]
    DISCOVERY_SOURCE_FILESYSTEM: _ClassVar[DiscoverySource]
    DISCOVERY_SOURCE_REGISTRY: _ClassVar[DiscoverySource]
    DISCOVERY_SOURCE_URL: _ClassVar[DiscoverySource]
    DISCOVERY_SOURCE_GIT: _ClassVar[DiscoverySource]

class PluginStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PLUGIN_STATUS_UNSPECIFIED: _ClassVar[PluginStatus]
    PLUGIN_STATUS_AVAILABLE: _ClassVar[PluginStatus]
    PLUGIN_STATUS_INSTALLED: _ClassVar[PluginStatus]
    PLUGIN_STATUS_ACTIVE: _ClassVar[PluginStatus]
    PLUGIN_STATUS_INACTIVE: _ClassVar[PluginStatus]
    PLUGIN_STATUS_ERROR: _ClassVar[PluginStatus]
    PLUGIN_STATUS_UPDATING: _ClassVar[PluginStatus]

class SecurityLevel(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SECURITY_LEVEL_UNSPECIFIED: _ClassVar[SecurityLevel]
    SECURITY_LEVEL_UNTRUSTED: _ClassVar[SecurityLevel]
    SECURITY_LEVEL_COMMUNITY: _ClassVar[SecurityLevel]
    SECURITY_LEVEL_VERIFIED: _ClassVar[SecurityLevel]
    SECURITY_LEVEL_OFFICIAL: _ClassVar[SecurityLevel]

class InstallationMethod(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    INSTALLATION_METHOD_UNSPECIFIED: _ClassVar[InstallationMethod]
    INSTALLATION_METHOD_BINARY: _ClassVar[InstallationMethod]
    INSTALLATION_METHOD_CONTAINER: _ClassVar[InstallationMethod]
    INSTALLATION_METHOD_SCRIPT: _ClassVar[InstallationMethod]
    INSTALLATION_METHOD_PACKAGE: _ClassVar[InstallationMethod]

class ErrorSeverity(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ERROR_SEVERITY_UNSPECIFIED: _ClassVar[ErrorSeverity]
    ERROR_SEVERITY_INFO: _ClassVar[ErrorSeverity]
    ERROR_SEVERITY_WARNING: _ClassVar[ErrorSeverity]
    ERROR_SEVERITY_ERROR: _ClassVar[ErrorSeverity]
    ERROR_SEVERITY_CRITICAL: _ClassVar[ErrorSeverity]
DISCOVERY_SOURCE_UNSPECIFIED: DiscoverySource
DISCOVERY_SOURCE_FILESYSTEM: DiscoverySource
DISCOVERY_SOURCE_REGISTRY: DiscoverySource
DISCOVERY_SOURCE_URL: DiscoverySource
DISCOVERY_SOURCE_GIT: DiscoverySource
PLUGIN_STATUS_UNSPECIFIED: PluginStatus
PLUGIN_STATUS_AVAILABLE: PluginStatus
PLUGIN_STATUS_INSTALLED: PluginStatus
PLUGIN_STATUS_ACTIVE: PluginStatus
PLUGIN_STATUS_INACTIVE: PluginStatus
PLUGIN_STATUS_ERROR: PluginStatus
PLUGIN_STATUS_UPDATING: PluginStatus
SECURITY_LEVEL_UNSPECIFIED: SecurityLevel
SECURITY_LEVEL_UNTRUSTED: SecurityLevel
SECURITY_LEVEL_COMMUNITY: SecurityLevel
SECURITY_LEVEL_VERIFIED: SecurityLevel
SECURITY_LEVEL_OFFICIAL: SecurityLevel
INSTALLATION_METHOD_UNSPECIFIED: InstallationMethod
INSTALLATION_METHOD_BINARY: InstallationMethod
INSTALLATION_METHOD_CONTAINER: InstallationMethod
INSTALLATION_METHOD_SCRIPT: InstallationMethod
INSTALLATION_METHOD_PACKAGE: InstallationMethod
ERROR_SEVERITY_UNSPECIFIED: ErrorSeverity
ERROR_SEVERITY_INFO: ErrorSeverity
ERROR_SEVERITY_WARNING: ErrorSeverity
ERROR_SEVERITY_ERROR: ErrorSeverity
ERROR_SEVERITY_CRITICAL: ErrorSeverity

class DiscoverPluginsRequest(_message.Message):
    __slots__ = ("sources", "filter", "include_installed")
    SOURCES_FIELD_NUMBER: _ClassVar[int]
    FILTER_FIELD_NUMBER: _ClassVar[int]
    INCLUDE_INSTALLED_FIELD_NUMBER: _ClassVar[int]
    sources: _containers.RepeatedScalarFieldContainer[DiscoverySource]
    filter: str
    include_installed: bool
    def __init__(self, sources: _Optional[_Iterable[_Union[DiscoverySource, str]]] = ..., filter: _Optional[str] = ..., include_installed: _Optional[bool] = ...) -> None: ...

class DiscoverPluginsResponse(_message.Message):
    __slots__ = ("plugins", "discovery_errors")
    PLUGINS_FIELD_NUMBER: _ClassVar[int]
    DISCOVERY_ERRORS_FIELD_NUMBER: _ClassVar[int]
    plugins: _containers.RepeatedCompositeFieldContainer[PluginInfo]
    discovery_errors: _containers.RepeatedCompositeFieldContainer[DiscoveryError]
    def __init__(self, plugins: _Optional[_Iterable[_Union[PluginInfo, _Mapping]]] = ..., discovery_errors: _Optional[_Iterable[_Union[DiscoveryError, _Mapping]]] = ...) -> None: ...

class PluginInfo(_message.Message):
    __slots__ = ("name", "version", "description", "author", "source", "location", "status", "security_level", "capabilities", "requirements", "manifest_hash", "last_updated")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    AUTHOR_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    LOCATION_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    SECURITY_LEVEL_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_FIELD_NUMBER: _ClassVar[int]
    REQUIREMENTS_FIELD_NUMBER: _ClassVar[int]
    MANIFEST_HASH_FIELD_NUMBER: _ClassVar[int]
    LAST_UPDATED_FIELD_NUMBER: _ClassVar[int]
    name: str
    version: str
    description: str
    author: str
    source: DiscoverySource
    location: str
    status: PluginStatus
    security_level: SecurityLevel
    capabilities: _containers.RepeatedScalarFieldContainer[str]
    requirements: PluginRequirements
    manifest_hash: str
    last_updated: _timestamp_pb2.Timestamp
    def __init__(self, name: _Optional[str] = ..., version: _Optional[str] = ..., description: _Optional[str] = ..., author: _Optional[str] = ..., source: _Optional[_Union[DiscoverySource, str]] = ..., location: _Optional[str] = ..., status: _Optional[_Union[PluginStatus, str]] = ..., security_level: _Optional[_Union[SecurityLevel, str]] = ..., capabilities: _Optional[_Iterable[str]] = ..., requirements: _Optional[_Union[PluginRequirements, _Mapping]] = ..., manifest_hash: _Optional[str] = ..., last_updated: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class PluginRequirements(_message.Message):
    __slots__ = ("min_spec_version", "max_spec_version", "dependencies", "system_requirements", "runtime_requirements")
    MIN_SPEC_VERSION_FIELD_NUMBER: _ClassVar[int]
    MAX_SPEC_VERSION_FIELD_NUMBER: _ClassVar[int]
    DEPENDENCIES_FIELD_NUMBER: _ClassVar[int]
    SYSTEM_REQUIREMENTS_FIELD_NUMBER: _ClassVar[int]
    RUNTIME_REQUIREMENTS_FIELD_NUMBER: _ClassVar[int]
    min_spec_version: str
    max_spec_version: str
    dependencies: _containers.RepeatedCompositeFieldContainer[PluginDependency]
    system_requirements: SystemRequirements
    runtime_requirements: RuntimeRequirements
    def __init__(self, min_spec_version: _Optional[str] = ..., max_spec_version: _Optional[str] = ..., dependencies: _Optional[_Iterable[_Union[PluginDependency, _Mapping]]] = ..., system_requirements: _Optional[_Union[SystemRequirements, _Mapping]] = ..., runtime_requirements: _Optional[_Union[RuntimeRequirements, _Mapping]] = ...) -> None: ...

class PluginDependency(_message.Message):
    __slots__ = ("name", "version_constraint", "optional")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VERSION_CONSTRAINT_FIELD_NUMBER: _ClassVar[int]
    OPTIONAL_FIELD_NUMBER: _ClassVar[int]
    name: str
    version_constraint: str
    optional: bool
    def __init__(self, name: _Optional[str] = ..., version_constraint: _Optional[str] = ..., optional: _Optional[bool] = ...) -> None: ...

class SystemRequirements(_message.Message):
    __slots__ = ("min_memory_mb", "min_disk_mb", "supported_architectures", "supported_os")
    MIN_MEMORY_MB_FIELD_NUMBER: _ClassVar[int]
    MIN_DISK_MB_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_ARCHITECTURES_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_OS_FIELD_NUMBER: _ClassVar[int]
    min_memory_mb: int
    min_disk_mb: int
    supported_architectures: _containers.RepeatedScalarFieldContainer[str]
    supported_os: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, min_memory_mb: _Optional[int] = ..., min_disk_mb: _Optional[int] = ..., supported_architectures: _Optional[_Iterable[str]] = ..., supported_os: _Optional[_Iterable[str]] = ...) -> None: ...

class RuntimeRequirements(_message.Message):
    __slots__ = ("grpc_version", "tls_required", "auth_methods", "timeout_seconds")
    GRPC_VERSION_FIELD_NUMBER: _ClassVar[int]
    TLS_REQUIRED_FIELD_NUMBER: _ClassVar[int]
    AUTH_METHODS_FIELD_NUMBER: _ClassVar[int]
    TIMEOUT_SECONDS_FIELD_NUMBER: _ClassVar[int]
    grpc_version: str
    tls_required: bool
    auth_methods: _containers.RepeatedScalarFieldContainer[str]
    timeout_seconds: int
    def __init__(self, grpc_version: _Optional[str] = ..., tls_required: _Optional[bool] = ..., auth_methods: _Optional[_Iterable[str]] = ..., timeout_seconds: _Optional[int] = ...) -> None: ...

class GetPluginManifestRequest(_message.Message):
    __slots__ = ("name", "version", "source", "location")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    LOCATION_FIELD_NUMBER: _ClassVar[int]
    name: str
    version: str
    source: DiscoverySource
    location: str
    def __init__(self, name: _Optional[str] = ..., version: _Optional[str] = ..., source: _Optional[_Union[DiscoverySource, str]] = ..., location: _Optional[str] = ...) -> None: ...

class GetPluginManifestResponse(_message.Message):
    __slots__ = ("manifest",)
    MANIFEST_FIELD_NUMBER: _ClassVar[int]
    manifest: PluginManifest
    def __init__(self, manifest: _Optional[_Union[PluginManifest, _Mapping]] = ...) -> None: ...

class PluginManifest(_message.Message):
    __slots__ = ("metadata", "specification", "security", "installation", "configuration")
    METADATA_FIELD_NUMBER: _ClassVar[int]
    SPECIFICATION_FIELD_NUMBER: _ClassVar[int]
    SECURITY_FIELD_NUMBER: _ClassVar[int]
    INSTALLATION_FIELD_NUMBER: _ClassVar[int]
    CONFIGURATION_FIELD_NUMBER: _ClassVar[int]
    metadata: PluginMetadata
    specification: PluginSpecification
    security: PluginSecurity
    installation: InstallationSpec
    configuration: ConfigurationSpec
    def __init__(self, metadata: _Optional[_Union[PluginMetadata, _Mapping]] = ..., specification: _Optional[_Union[PluginSpecification, _Mapping]] = ..., security: _Optional[_Union[PluginSecurity, _Mapping]] = ..., installation: _Optional[_Union[InstallationSpec, _Mapping]] = ..., configuration: _Optional[_Union[ConfigurationSpec, _Mapping]] = ...) -> None: ...

class PluginMetadata(_message.Message):
    __slots__ = ("name", "version", "description", "author", "homepage", "repository", "license", "keywords", "created_at", "updated_at")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    AUTHOR_FIELD_NUMBER: _ClassVar[int]
    HOMEPAGE_FIELD_NUMBER: _ClassVar[int]
    REPOSITORY_FIELD_NUMBER: _ClassVar[int]
    LICENSE_FIELD_NUMBER: _ClassVar[int]
    KEYWORDS_FIELD_NUMBER: _ClassVar[int]
    CREATED_AT_FIELD_NUMBER: _ClassVar[int]
    UPDATED_AT_FIELD_NUMBER: _ClassVar[int]
    name: str
    version: str
    description: str
    author: str
    homepage: str
    repository: str
    license: str
    keywords: _containers.RepeatedScalarFieldContainer[str]
    created_at: _timestamp_pb2.Timestamp
    updated_at: _timestamp_pb2.Timestamp
    def __init__(self, name: _Optional[str] = ..., version: _Optional[str] = ..., description: _Optional[str] = ..., author: _Optional[str] = ..., homepage: _Optional[str] = ..., repository: _Optional[str] = ..., license: _Optional[str] = ..., keywords: _Optional[_Iterable[str]] = ..., created_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., updated_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class PluginSpecification(_message.Message):
    __slots__ = ("spec_version", "supported_providers", "supported_resources", "capabilities", "service_definition", "observability_support")
    class SupportedResourcesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: ProviderResources
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[ProviderResources, _Mapping]] = ...) -> None: ...
    SPEC_VERSION_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_PROVIDERS_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_RESOURCES_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_FIELD_NUMBER: _ClassVar[int]
    SERVICE_DEFINITION_FIELD_NUMBER: _ClassVar[int]
    OBSERVABILITY_SUPPORT_FIELD_NUMBER: _ClassVar[int]
    spec_version: str
    supported_providers: _containers.RepeatedScalarFieldContainer[str]
    supported_resources: _containers.MessageMap[str, ProviderResources]
    capabilities: _containers.RepeatedScalarFieldContainer[str]
    service_definition: ServiceDefinition
    observability_support: ObservabilitySupport
    def __init__(self, spec_version: _Optional[str] = ..., supported_providers: _Optional[_Iterable[str]] = ..., supported_resources: _Optional[_Mapping[str, ProviderResources]] = ..., capabilities: _Optional[_Iterable[str]] = ..., service_definition: _Optional[_Union[ServiceDefinition, _Mapping]] = ..., observability_support: _Optional[_Union[ObservabilitySupport, _Mapping]] = ...) -> None: ...

class ProviderResources(_message.Message):
    __slots__ = ("resource_types", "billing_modes", "regions")
    RESOURCE_TYPES_FIELD_NUMBER: _ClassVar[int]
    BILLING_MODES_FIELD_NUMBER: _ClassVar[int]
    REGIONS_FIELD_NUMBER: _ClassVar[int]
    resource_types: _containers.RepeatedScalarFieldContainer[str]
    billing_modes: _containers.RepeatedScalarFieldContainer[str]
    regions: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, resource_types: _Optional[_Iterable[str]] = ..., billing_modes: _Optional[_Iterable[str]] = ..., regions: _Optional[_Iterable[str]] = ...) -> None: ...

class ServiceDefinition(_message.Message):
    __slots__ = ("service_name", "package_name", "methods", "port", "health_check_path")
    SERVICE_NAME_FIELD_NUMBER: _ClassVar[int]
    PACKAGE_NAME_FIELD_NUMBER: _ClassVar[int]
    METHODS_FIELD_NUMBER: _ClassVar[int]
    PORT_FIELD_NUMBER: _ClassVar[int]
    HEALTH_CHECK_PATH_FIELD_NUMBER: _ClassVar[int]
    service_name: str
    package_name: str
    methods: _containers.RepeatedScalarFieldContainer[str]
    port: int
    health_check_path: str
    def __init__(self, service_name: _Optional[str] = ..., package_name: _Optional[str] = ..., methods: _Optional[_Iterable[str]] = ..., port: _Optional[int] = ..., health_check_path: _Optional[str] = ...) -> None: ...

class ObservabilitySupport(_message.Message):
    __slots__ = ("metrics_enabled", "tracing_enabled", "logging_enabled", "health_checks_enabled", "sli_support")
    METRICS_ENABLED_FIELD_NUMBER: _ClassVar[int]
    TRACING_ENABLED_FIELD_NUMBER: _ClassVar[int]
    LOGGING_ENABLED_FIELD_NUMBER: _ClassVar[int]
    HEALTH_CHECKS_ENABLED_FIELD_NUMBER: _ClassVar[int]
    SLI_SUPPORT_FIELD_NUMBER: _ClassVar[int]
    metrics_enabled: bool
    tracing_enabled: bool
    logging_enabled: bool
    health_checks_enabled: bool
    sli_support: bool
    def __init__(self, metrics_enabled: _Optional[bool] = ..., tracing_enabled: _Optional[bool] = ..., logging_enabled: _Optional[bool] = ..., health_checks_enabled: _Optional[bool] = ..., sli_support: _Optional[bool] = ...) -> None: ...

class PluginSecurity(_message.Message):
    __slots__ = ("signature", "public_key", "certificate_chain", "security_level", "permissions", "sandbox_required")
    SIGNATURE_FIELD_NUMBER: _ClassVar[int]
    PUBLIC_KEY_FIELD_NUMBER: _ClassVar[int]
    CERTIFICATE_CHAIN_FIELD_NUMBER: _ClassVar[int]
    SECURITY_LEVEL_FIELD_NUMBER: _ClassVar[int]
    PERMISSIONS_FIELD_NUMBER: _ClassVar[int]
    SANDBOX_REQUIRED_FIELD_NUMBER: _ClassVar[int]
    signature: str
    public_key: str
    certificate_chain: _containers.RepeatedScalarFieldContainer[str]
    security_level: SecurityLevel
    permissions: _containers.RepeatedScalarFieldContainer[str]
    sandbox_required: bool
    def __init__(self, signature: _Optional[str] = ..., public_key: _Optional[str] = ..., certificate_chain: _Optional[_Iterable[str]] = ..., security_level: _Optional[_Union[SecurityLevel, str]] = ..., permissions: _Optional[_Iterable[str]] = ..., sandbox_required: _Optional[bool] = ...) -> None: ...

class InstallationSpec(_message.Message):
    __slots__ = ("installation_method", "download_url", "checksum", "checksum_algorithm", "install_script", "pre_install_checks", "post_install_steps")
    INSTALLATION_METHOD_FIELD_NUMBER: _ClassVar[int]
    DOWNLOAD_URL_FIELD_NUMBER: _ClassVar[int]
    CHECKSUM_FIELD_NUMBER: _ClassVar[int]
    CHECKSUM_ALGORITHM_FIELD_NUMBER: _ClassVar[int]
    INSTALL_SCRIPT_FIELD_NUMBER: _ClassVar[int]
    PRE_INSTALL_CHECKS_FIELD_NUMBER: _ClassVar[int]
    POST_INSTALL_STEPS_FIELD_NUMBER: _ClassVar[int]
    installation_method: InstallationMethod
    download_url: str
    checksum: str
    checksum_algorithm: str
    install_script: str
    pre_install_checks: _containers.RepeatedScalarFieldContainer[str]
    post_install_steps: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, installation_method: _Optional[_Union[InstallationMethod, str]] = ..., download_url: _Optional[str] = ..., checksum: _Optional[str] = ..., checksum_algorithm: _Optional[str] = ..., install_script: _Optional[str] = ..., pre_install_checks: _Optional[_Iterable[str]] = ..., post_install_steps: _Optional[_Iterable[str]] = ...) -> None: ...

class ConfigurationSpec(_message.Message):
    __slots__ = ("schema", "default_config", "required_fields", "examples")
    SCHEMA_FIELD_NUMBER: _ClassVar[int]
    DEFAULT_CONFIG_FIELD_NUMBER: _ClassVar[int]
    REQUIRED_FIELDS_FIELD_NUMBER: _ClassVar[int]
    EXAMPLES_FIELD_NUMBER: _ClassVar[int]
    schema: str
    default_config: str
    required_fields: _containers.RepeatedScalarFieldContainer[str]
    examples: _containers.RepeatedCompositeFieldContainer[ConfigurationExample]
    def __init__(self, schema: _Optional[str] = ..., default_config: _Optional[str] = ..., required_fields: _Optional[_Iterable[str]] = ..., examples: _Optional[_Iterable[_Union[ConfigurationExample, _Mapping]]] = ...) -> None: ...

class ConfigurationExample(_message.Message):
    __slots__ = ("name", "description", "config")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    name: str
    description: str
    config: str
    def __init__(self, name: _Optional[str] = ..., description: _Optional[str] = ..., config: _Optional[str] = ...) -> None: ...

class ValidatePluginRequest(_message.Message):
    __slots__ = ("manifest", "check_dependencies", "check_system_requirements")
    MANIFEST_FIELD_NUMBER: _ClassVar[int]
    CHECK_DEPENDENCIES_FIELD_NUMBER: _ClassVar[int]
    CHECK_SYSTEM_REQUIREMENTS_FIELD_NUMBER: _ClassVar[int]
    manifest: PluginManifest
    check_dependencies: bool
    check_system_requirements: bool
    def __init__(self, manifest: _Optional[_Union[PluginManifest, _Mapping]] = ..., check_dependencies: _Optional[bool] = ..., check_system_requirements: _Optional[bool] = ...) -> None: ...

class ValidatePluginResponse(_message.Message):
    __slots__ = ("valid", "validation_errors", "warnings")
    VALID_FIELD_NUMBER: _ClassVar[int]
    VALIDATION_ERRORS_FIELD_NUMBER: _ClassVar[int]
    WARNINGS_FIELD_NUMBER: _ClassVar[int]
    valid: bool
    validation_errors: _containers.RepeatedCompositeFieldContainer[ValidationError]
    warnings: _containers.RepeatedCompositeFieldContainer[ValidationWarning]
    def __init__(self, valid: _Optional[bool] = ..., validation_errors: _Optional[_Iterable[_Union[ValidationError, _Mapping]]] = ..., warnings: _Optional[_Iterable[_Union[ValidationWarning, _Mapping]]] = ...) -> None: ...

class ValidationError(_message.Message):
    __slots__ = ("code", "message", "field", "severity")
    CODE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    FIELD_FIELD_NUMBER: _ClassVar[int]
    SEVERITY_FIELD_NUMBER: _ClassVar[int]
    code: str
    message: str
    field: str
    severity: ErrorSeverity
    def __init__(self, code: _Optional[str] = ..., message: _Optional[str] = ..., field: _Optional[str] = ..., severity: _Optional[_Union[ErrorSeverity, str]] = ...) -> None: ...

class ValidationWarning(_message.Message):
    __slots__ = ("code", "message", "field", "recommendation")
    CODE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    FIELD_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDATION_FIELD_NUMBER: _ClassVar[int]
    code: str
    message: str
    field: str
    recommendation: str
    def __init__(self, code: _Optional[str] = ..., message: _Optional[str] = ..., field: _Optional[str] = ..., recommendation: _Optional[str] = ...) -> None: ...

class InstallPluginRequest(_message.Message):
    __slots__ = ("name", "version", "source", "location", "force_install", "verify_signature")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    LOCATION_FIELD_NUMBER: _ClassVar[int]
    FORCE_INSTALL_FIELD_NUMBER: _ClassVar[int]
    VERIFY_SIGNATURE_FIELD_NUMBER: _ClassVar[int]
    name: str
    version: str
    source: DiscoverySource
    location: str
    force_install: bool
    verify_signature: bool
    def __init__(self, name: _Optional[str] = ..., version: _Optional[str] = ..., source: _Optional[_Union[DiscoverySource, str]] = ..., location: _Optional[str] = ..., force_install: _Optional[bool] = ..., verify_signature: _Optional[bool] = ...) -> None: ...

class InstallPluginResponse(_message.Message):
    __slots__ = ("success", "installed_version", "install_path", "installation_errors")
    SUCCESS_FIELD_NUMBER: _ClassVar[int]
    INSTALLED_VERSION_FIELD_NUMBER: _ClassVar[int]
    INSTALL_PATH_FIELD_NUMBER: _ClassVar[int]
    INSTALLATION_ERRORS_FIELD_NUMBER: _ClassVar[int]
    success: bool
    installed_version: str
    install_path: str
    installation_errors: _containers.RepeatedCompositeFieldContainer[InstallationError]
    def __init__(self, success: _Optional[bool] = ..., installed_version: _Optional[str] = ..., install_path: _Optional[str] = ..., installation_errors: _Optional[_Iterable[_Union[InstallationError, _Mapping]]] = ...) -> None: ...

class InstallationError(_message.Message):
    __slots__ = ("code", "message", "step", "recoverable")
    CODE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    STEP_FIELD_NUMBER: _ClassVar[int]
    RECOVERABLE_FIELD_NUMBER: _ClassVar[int]
    code: str
    message: str
    step: str
    recoverable: bool
    def __init__(self, code: _Optional[str] = ..., message: _Optional[str] = ..., step: _Optional[str] = ..., recoverable: _Optional[bool] = ...) -> None: ...

class UpdatePluginRequest(_message.Message):
    __slots__ = ("name", "target_version", "allow_downgrade", "backup_current")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TARGET_VERSION_FIELD_NUMBER: _ClassVar[int]
    ALLOW_DOWNGRADE_FIELD_NUMBER: _ClassVar[int]
    BACKUP_CURRENT_FIELD_NUMBER: _ClassVar[int]
    name: str
    target_version: str
    allow_downgrade: bool
    backup_current: bool
    def __init__(self, name: _Optional[str] = ..., target_version: _Optional[str] = ..., allow_downgrade: _Optional[bool] = ..., backup_current: _Optional[bool] = ...) -> None: ...

class UpdatePluginResponse(_message.Message):
    __slots__ = ("success", "previous_version", "updated_version", "backup_path", "update_errors")
    SUCCESS_FIELD_NUMBER: _ClassVar[int]
    PREVIOUS_VERSION_FIELD_NUMBER: _ClassVar[int]
    UPDATED_VERSION_FIELD_NUMBER: _ClassVar[int]
    BACKUP_PATH_FIELD_NUMBER: _ClassVar[int]
    UPDATE_ERRORS_FIELD_NUMBER: _ClassVar[int]
    success: bool
    previous_version: str
    updated_version: str
    backup_path: str
    update_errors: _containers.RepeatedCompositeFieldContainer[InstallationError]
    def __init__(self, success: _Optional[bool] = ..., previous_version: _Optional[str] = ..., updated_version: _Optional[str] = ..., backup_path: _Optional[str] = ..., update_errors: _Optional[_Iterable[_Union[InstallationError, _Mapping]]] = ...) -> None: ...

class RemovePluginRequest(_message.Message):
    __slots__ = ("name", "cleanup_data", "force_remove")
    NAME_FIELD_NUMBER: _ClassVar[int]
    CLEANUP_DATA_FIELD_NUMBER: _ClassVar[int]
    FORCE_REMOVE_FIELD_NUMBER: _ClassVar[int]
    name: str
    cleanup_data: bool
    force_remove: bool
    def __init__(self, name: _Optional[str] = ..., cleanup_data: _Optional[bool] = ..., force_remove: _Optional[bool] = ...) -> None: ...

class RemovePluginResponse(_message.Message):
    __slots__ = ("success", "removed_version", "cleanup_paths", "removal_errors")
    SUCCESS_FIELD_NUMBER: _ClassVar[int]
    REMOVED_VERSION_FIELD_NUMBER: _ClassVar[int]
    CLEANUP_PATHS_FIELD_NUMBER: _ClassVar[int]
    REMOVAL_ERRORS_FIELD_NUMBER: _ClassVar[int]
    success: bool
    removed_version: str
    cleanup_paths: _containers.RepeatedScalarFieldContainer[str]
    removal_errors: _containers.RepeatedCompositeFieldContainer[InstallationError]
    def __init__(self, success: _Optional[bool] = ..., removed_version: _Optional[str] = ..., cleanup_paths: _Optional[_Iterable[str]] = ..., removal_errors: _Optional[_Iterable[_Union[InstallationError, _Mapping]]] = ...) -> None: ...

class ListInstalledPluginsRequest(_message.Message):
    __slots__ = ("filter", "include_inactive")
    FILTER_FIELD_NUMBER: _ClassVar[int]
    INCLUDE_INACTIVE_FIELD_NUMBER: _ClassVar[int]
    filter: str
    include_inactive: bool
    def __init__(self, filter: _Optional[str] = ..., include_inactive: _Optional[bool] = ...) -> None: ...

class ListInstalledPluginsResponse(_message.Message):
    __slots__ = ("plugins",)
    PLUGINS_FIELD_NUMBER: _ClassVar[int]
    plugins: _containers.RepeatedCompositeFieldContainer[PluginInfo]
    def __init__(self, plugins: _Optional[_Iterable[_Union[PluginInfo, _Mapping]]] = ...) -> None: ...

class CheckPluginHealthRequest(_message.Message):
    __slots__ = ("name", "timeout_seconds")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TIMEOUT_SECONDS_FIELD_NUMBER: _ClassVar[int]
    name: str
    timeout_seconds: int
    def __init__(self, name: _Optional[str] = ..., timeout_seconds: _Optional[int] = ...) -> None: ...

class CheckPluginHealthResponse(_message.Message):
    __slots__ = ("healthy", "status", "last_check_time", "health_errors")
    HEALTHY_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    LAST_CHECK_TIME_FIELD_NUMBER: _ClassVar[int]
    HEALTH_ERRORS_FIELD_NUMBER: _ClassVar[int]
    healthy: bool
    status: str
    last_check_time: _timestamp_pb2.Timestamp
    health_errors: _containers.RepeatedCompositeFieldContainer[HealthCheckError]
    def __init__(self, healthy: _Optional[bool] = ..., status: _Optional[str] = ..., last_check_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., health_errors: _Optional[_Iterable[_Union[HealthCheckError, _Mapping]]] = ...) -> None: ...

class HealthCheckError(_message.Message):
    __slots__ = ("code", "message", "component", "severity")
    CODE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    COMPONENT_FIELD_NUMBER: _ClassVar[int]
    SEVERITY_FIELD_NUMBER: _ClassVar[int]
    code: str
    message: str
    component: str
    severity: ErrorSeverity
    def __init__(self, code: _Optional[str] = ..., message: _Optional[str] = ..., component: _Optional[str] = ..., severity: _Optional[_Union[ErrorSeverity, str]] = ...) -> None: ...

class DiscoveryError(_message.Message):
    __slots__ = ("source", "location", "error_code", "error_message")
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    LOCATION_FIELD_NUMBER: _ClassVar[int]
    ERROR_CODE_FIELD_NUMBER: _ClassVar[int]
    ERROR_MESSAGE_FIELD_NUMBER: _ClassVar[int]
    source: DiscoverySource
    location: str
    error_code: str
    error_message: str
    def __init__(self, source: _Optional[_Union[DiscoverySource, str]] = ..., location: _Optional[str] = ..., error_code: _Optional[str] = ..., error_message: _Optional[str] = ...) -> None: ...
