from __future__ import annotations

from pathlib import Path


class FileRepository:
    def list_excel_files(self, input_dir: Path) -> list[Path]:
        input_dir.mkdir(parents=True, exist_ok=True)
        files = [path for path in input_dir.iterdir() if path.is_file() and path.suffix.lower() in {".xlsx", ".xls"}]
        return sorted(files)
