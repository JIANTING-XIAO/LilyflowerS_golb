from __future__ import annotations

import os
from functools import lru_cache
from pathlib import Path

from pydantic import BaseModel, Field

try:
    from dotenv import load_dotenv
except ImportError:  # pragma: no cover
    load_dotenv = None


class Settings(BaseModel):
    input_dir: Path = Field(default=Path("data/input"))
    output_dir: Path = Field(default=Path("data/output"))
    temp_dir: Path = Field(default=Path("data/temp"))
    templates_dir: Path = Field(default=Path("data/templates"))
    api_tasks_dir: Path = Field(default=Path("data/temp/api_tasks"))
    top_n: int = Field(default=10)


@lru_cache(maxsize=1)
def load_settings() -> Settings:
    if load_dotenv is not None:
        load_dotenv()
    return Settings(
        input_dir=Path(os.getenv("PYTOOLS_INPUT_DIR", "data/input")),
        output_dir=Path(os.getenv("PYTOOLS_OUTPUT_DIR", "data/output")),
        temp_dir=Path(os.getenv("PYTOOLS_TEMP_DIR", "data/temp")),
        templates_dir=Path(os.getenv("PYTOOLS_TEMPLATES_DIR", "data/templates")),
        api_tasks_dir=Path(os.getenv("PYTOOLS_API_TASKS_DIR", "data/temp/api_tasks")),
        top_n=int(os.getenv("PYTOOLS_TOP_N", "10")),
    )
