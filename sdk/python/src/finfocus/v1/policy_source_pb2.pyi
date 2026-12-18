from finfocus.v1 import costsource_pb2 as _costsource_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class PolicyOutcome(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    POLICY_OUTCOME_UNSPECIFIED: _ClassVar[PolicyOutcome]
    POLICY_OUTCOME_PASS: _ClassVar[PolicyOutcome]
    POLICY_OUTCOME_FAIL: _ClassVar[PolicyOutcome]
    POLICY_OUTCOME_NOT_APPLICABLE: _ClassVar[PolicyOutcome]

class PolicySeverity(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    POLICY_SEVERITY_UNSPECIFIED: _ClassVar[PolicySeverity]
    POLICY_SEVERITY_ADVISORY: _ClassVar[PolicySeverity]
    POLICY_SEVERITY_MANDATORY: _ClassVar[PolicySeverity]
POLICY_OUTCOME_UNSPECIFIED: PolicyOutcome
POLICY_OUTCOME_PASS: PolicyOutcome
POLICY_OUTCOME_FAIL: PolicyOutcome
POLICY_OUTCOME_NOT_APPLICABLE: PolicyOutcome
POLICY_SEVERITY_UNSPECIFIED: PolicySeverity
POLICY_SEVERITY_ADVISORY: PolicySeverity
POLICY_SEVERITY_MANDATORY: PolicySeverity

class EvaluatePoliciesRequest(_message.Message):
    __slots__ = ("resources",)
    RESOURCES_FIELD_NUMBER: _ClassVar[int]
    resources: _containers.RepeatedCompositeFieldContainer[_costsource_pb2.ResourceDescriptor]
    def __init__(self, resources: _Optional[_Iterable[_Union[_costsource_pb2.ResourceDescriptor, _Mapping]]] = ...) -> None: ...

class EvaluatePoliciesResponse(_message.Message):
    __slots__ = ("results",)
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    results: _containers.RepeatedCompositeFieldContainer[PolicyResult]
    def __init__(self, results: _Optional[_Iterable[_Union[PolicyResult, _Mapping]]] = ...) -> None: ...

class PolicyResult(_message.Message):
    __slots__ = ("evaluation", "error")
    EVALUATION_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    evaluation: PolicyEvaluation
    error: _costsource_pb2.ResourceError
    def __init__(self, evaluation: _Optional[_Union[PolicyEvaluation, _Mapping]] = ..., error: _Optional[_Union[_costsource_pb2.ResourceError, _Mapping]] = ...) -> None: ...

class PolicyEvaluation(_message.Message):
    __slots__ = ("outcomes",)
    OUTCOMES_FIELD_NUMBER: _ClassVar[int]
    outcomes: _containers.RepeatedCompositeFieldContainer[PolicyRuleOutcome]
    def __init__(self, outcomes: _Optional[_Iterable[_Union[PolicyRuleOutcome, _Mapping]]] = ...) -> None: ...

class PolicyRuleOutcome(_message.Message):
    __slots__ = ("rule_id", "outcome", "severity", "message")
    RULE_ID_FIELD_NUMBER: _ClassVar[int]
    OUTCOME_FIELD_NUMBER: _ClassVar[int]
    SEVERITY_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    rule_id: str
    outcome: PolicyOutcome
    severity: PolicySeverity
    message: str
    def __init__(self, rule_id: _Optional[str] = ..., outcome: _Optional[_Union[PolicyOutcome, str]] = ..., severity: _Optional[_Union[PolicySeverity, str]] = ..., message: _Optional[str] = ...) -> None: ...
