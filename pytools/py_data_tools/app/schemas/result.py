from __future__ import annotations

from typing import Any

from pydantic import BaseModel, Field


class GeneratedFile(BaseModel):
    name: str
    path: str


class ProcessingResult(BaseModel):
    orders_count: int = 0
    refunds_count: int = 0
    errors_count: int = 0
    generated_files: list[GeneratedFile] = Field(default_factory=list)
    metrics: dict[str, Any] = Field(default_factory=dict)
