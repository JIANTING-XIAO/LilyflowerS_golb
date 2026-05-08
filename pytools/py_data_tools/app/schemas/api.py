from __future__ import annotations

from typing import Any

from pydantic import BaseModel, Field


class GeneratedFileInfo(BaseModel):
    name: str
    path: str
    download_url: str


class AnalyzeResponse(BaseModel):
    task_id: str
    status: str = "completed"
    orders: int
    refunds: int
    errors: int
    top_n: int
    metrics: dict[str, Any] = Field(default_factory=dict)
    generated_files: list[GeneratedFileInfo] = Field(default_factory=list)


class HealthResponse(BaseModel):
    status: str
    service: str
