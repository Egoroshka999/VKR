from __future__ import annotations

from dataclasses import dataclass

from app.exceptions import NotFoundError
from app.face_engine import FaceEngine
from app.schemas import Candidate, IdentifyResponse, VerifyResponse
from app.vector_store import VectorStore


@dataclass(slots=True)
class FaceIdService:
    vector_store: VectorStore
    engine: FaceEngine
    threshold: float

    def enroll(self, person_id: str, image_bytes: bytes) -> int:
        embedding = self.engine.extract_embedding(image_bytes)
        template_id = self.vector_store.upsert_person(person_id=person_id, embedding=embedding)
        return template_id

    def identify(self, image_bytes: bytes, top_k: int) -> IdentifyResponse:
        embedding = self.engine.extract_embedding(image_bytes)
        neighbors = self.vector_store.search(embedding=embedding, top_k=top_k)
        if not neighbors:
            return IdentifyResponse(
                decision="unknown",
                threshold=self.threshold,
                best_match=None,
                candidates=[],
            )

        candidates: list[Candidate] = []
        for neighbor in neighbors:
            person_id = neighbor.person_id
            if person_id is None:
                continue
            candidates.append(
                Candidate(
                    template_id=neighbor.template_id,
                    person_id=person_id,
                    score=neighbor.score,
                )
            )

        if not candidates:
            return IdentifyResponse(
                decision="unknown",
                threshold=self.threshold,
                best_match=None,
                candidates=[],
            )

        best = candidates[0]
        decision = "match" if best.score >= self.threshold else "unknown"
        return IdentifyResponse(
            decision=decision,
            threshold=self.threshold,
            best_match=best if decision == "match" else None,
            candidates=candidates,
        )

    def verify(self, person_id: str, image_bytes: bytes) -> VerifyResponse:
        embedding = self.engine.extract_embedding(image_bytes)
        score = self.vector_store.score_for_person(person_id=person_id, embedding=embedding)
        if score is None:
            return VerifyResponse(
                decision="unknown",
                threshold=self.threshold,
                person_id=person_id,
                score=None,
            )
        decision = "match" if score >= self.threshold else "unknown"
        return VerifyResponse(
            decision=decision,
            threshold=self.threshold,
            person_id=person_id,
            score=score,
        )

    def delete_template(self, template_id: int) -> None:
        deleted = self.vector_store.delete_template(template_id)
        if not deleted:
            raise NotFoundError(f"Template {template_id} not found")
