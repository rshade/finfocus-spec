import datetime

from finfocus.v1 import costsource_pb2 as _costsource_pb2
from google.protobuf import duration_pb2 as _duration_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ScoreSignal(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SCORE_SIGNAL_UNSPECIFIED: _ClassVar[ScoreSignal]
    SCORE_SIGNAL_RISK: _ClassVar[ScoreSignal]
    SCORE_SIGNAL_FALSE_POSITIVE: _ClassVar[ScoreSignal]
    SCORE_SIGNAL_WORTH_ACTING: _ClassVar[ScoreSignal]
    SCORE_SIGNAL_PRIORITY: _ClassVar[ScoreSignal]
    SCORE_SIGNAL_INSUFFICIENT_EVIDENCE: _ClassVar[ScoreSignal]
    SCORE_SIGNAL_DUPLICATE_GROUP: _ClassVar[ScoreSignal]

class ScoreCalibration(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SCORE_CALIBRATION_UNSPECIFIED: _ClassVar[ScoreCalibration]
    SCORE_CALIBRATION_RANKING_ONLY: _ClassVar[ScoreCalibration]
    SCORE_CALIBRATION_PROBABILITY: _ClassVar[ScoreCalibration]

class IdentifierMode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    IDENTIFIER_MODE_UNSPECIFIED: _ClassVar[IdentifierMode]
    IDENTIFIER_MODE_RAW: _ClassVar[IdentifierMode]
    IDENTIFIER_MODE_PSEUDONYMIZED: _ClassVar[IdentifierMode]
    IDENTIFIER_MODE_OMITTED: _ClassVar[IdentifierMode]
SCORE_SIGNAL_UNSPECIFIED: ScoreSignal
SCORE_SIGNAL_RISK: ScoreSignal
SCORE_SIGNAL_FALSE_POSITIVE: ScoreSignal
SCORE_SIGNAL_WORTH_ACTING: ScoreSignal
SCORE_SIGNAL_PRIORITY: ScoreSignal
SCORE_SIGNAL_INSUFFICIENT_EVIDENCE: ScoreSignal
SCORE_SIGNAL_DUPLICATE_GROUP: ScoreSignal
SCORE_CALIBRATION_UNSPECIFIED: ScoreCalibration
SCORE_CALIBRATION_RANKING_ONLY: ScoreCalibration
SCORE_CALIBRATION_PROBABILITY: ScoreCalibration
IDENTIFIER_MODE_UNSPECIFIED: IdentifierMode
IDENTIFIER_MODE_RAW: IdentifierMode
IDENTIFIER_MODE_PSEUDONYMIZED: IdentifierMode
IDENTIFIER_MODE_OMITTED: IdentifierMode

class ScoreRecommendationsRequest(_message.Message):
    __slots__ = ("recommendations", "signals", "identifier_mode", "session_id", "omitted_fields")
    RECOMMENDATIONS_FIELD_NUMBER: _ClassVar[int]
    SIGNALS_FIELD_NUMBER: _ClassVar[int]
    IDENTIFIER_MODE_FIELD_NUMBER: _ClassVar[int]
    SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    OMITTED_FIELDS_FIELD_NUMBER: _ClassVar[int]
    recommendations: _containers.RepeatedCompositeFieldContainer[_costsource_pb2.Recommendation]
    signals: _containers.RepeatedScalarFieldContainer[ScoreSignal]
    identifier_mode: IdentifierMode
    session_id: str
    omitted_fields: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, recommendations: _Optional[_Iterable[_Union[_costsource_pb2.Recommendation, _Mapping]]] = ..., signals: _Optional[_Iterable[_Union[ScoreSignal, str]]] = ..., identifier_mode: _Optional[_Union[IdentifierMode, str]] = ..., session_id: _Optional[str] = ..., omitted_fields: _Optional[_Iterable[str]] = ...) -> None: ...

class ScoreRecommendationsResponse(_message.Message):
    __slots__ = ("results", "max_batch_size", "scorer", "supported_signals", "session_id")
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    MAX_BATCH_SIZE_FIELD_NUMBER: _ClassVar[int]
    SCORER_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_SIGNALS_FIELD_NUMBER: _ClassVar[int]
    SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    results: _containers.RepeatedCompositeFieldContainer[RecommendationScoreResult]
    max_batch_size: int
    scorer: ScorerInfo
    supported_signals: _containers.RepeatedScalarFieldContainer[ScoreSignal]
    session_id: str
    def __init__(self, results: _Optional[_Iterable[_Union[RecommendationScoreResult, _Mapping]]] = ..., max_batch_size: _Optional[int] = ..., scorer: _Optional[_Union[ScorerInfo, _Mapping]] = ..., supported_signals: _Optional[_Iterable[_Union[ScoreSignal, str]]] = ..., session_id: _Optional[str] = ...) -> None: ...

class RecommendationScoreResult(_message.Message):
    __slots__ = ("recommendation_id", "scores", "error")
    RECOMMENDATION_ID_FIELD_NUMBER: _ClassVar[int]
    SCORES_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    recommendation_id: str
    scores: RecommendationScores
    error: _costsource_pb2.ResourceError
    def __init__(self, recommendation_id: _Optional[str] = ..., scores: _Optional[_Union[RecommendationScores, _Mapping]] = ..., error: _Optional[_Union[_costsource_pb2.ResourceError, _Mapping]] = ...) -> None: ...

class RecommendationScores(_message.Message):
    __slots__ = ("risk", "false_positive", "worth_acting", "priority", "insufficient_evidence", "duplicate_group_id")
    RISK_FIELD_NUMBER: _ClassVar[int]
    FALSE_POSITIVE_FIELD_NUMBER: _ClassVar[int]
    WORTH_ACTING_FIELD_NUMBER: _ClassVar[int]
    PRIORITY_FIELD_NUMBER: _ClassVar[int]
    INSUFFICIENT_EVIDENCE_FIELD_NUMBER: _ClassVar[int]
    DUPLICATE_GROUP_ID_FIELD_NUMBER: _ClassVar[int]
    risk: float
    false_positive: float
    worth_acting: float
    priority: float
    insufficient_evidence: float
    duplicate_group_id: str
    def __init__(self, risk: _Optional[float] = ..., false_positive: _Optional[float] = ..., worth_acting: _Optional[float] = ..., priority: _Optional[float] = ..., insufficient_evidence: _Optional[float] = ..., duplicate_group_id: _Optional[str] = ...) -> None: ...

class ScorerInfo(_message.Message):
    __slots__ = ("name", "model", "calibration", "provider_request_id", "provider_request_ids", "models", "valid_for")
    NAME_FIELD_NUMBER: _ClassVar[int]
    MODEL_FIELD_NUMBER: _ClassVar[int]
    CALIBRATION_FIELD_NUMBER: _ClassVar[int]
    PROVIDER_REQUEST_ID_FIELD_NUMBER: _ClassVar[int]
    PROVIDER_REQUEST_IDS_FIELD_NUMBER: _ClassVar[int]
    MODELS_FIELD_NUMBER: _ClassVar[int]
    VALID_FOR_FIELD_NUMBER: _ClassVar[int]
    name: str
    model: str
    calibration: ScoreCalibration
    provider_request_id: str
    provider_request_ids: _containers.RepeatedScalarFieldContainer[str]
    models: _containers.RepeatedScalarFieldContainer[str]
    valid_for: _duration_pb2.Duration
    def __init__(self, name: _Optional[str] = ..., model: _Optional[str] = ..., calibration: _Optional[_Union[ScoreCalibration, str]] = ..., provider_request_id: _Optional[str] = ..., provider_request_ids: _Optional[_Iterable[str]] = ..., models: _Optional[_Iterable[str]] = ..., valid_for: _Optional[_Union[datetime.timedelta, _duration_pb2.Duration, _Mapping]] = ...) -> None: ...
