from __future__ import annotations

from pathlib import Path


class ReportRepository:
    def prepare_output_dirs(self, output_dir: Path) -> None:
        output_dir.mkdir(parents=True, exist_ok=True)
