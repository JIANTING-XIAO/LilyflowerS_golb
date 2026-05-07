from __future__ import annotations

from pathlib import Path

from pydantic import BaseModel, Field


class ProcessingTask(BaseModel):
    input_dir: Path
    output_dir: Path
    top_n: int = Field(default=10, ge=1, le=100)
