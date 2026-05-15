from __future__ import annotations

from pydantic import BaseModel


class EnrollResponse(BaseModel):
    template_id: int
    person_id: str


class Candidate(BaseModel):
    template_id: int
    person_id: str
    score: float


class IdentifyResponse(BaseModel):
    decision: str
    threshold: float
    best_match: Candidate | None
    candidates: list[Candidate]


class VerifyResponse(BaseModel):
    decision: str
    threshold: float
    person_id: str
    score: float | None


class HealthResponse(BaseModel):
    status: str
