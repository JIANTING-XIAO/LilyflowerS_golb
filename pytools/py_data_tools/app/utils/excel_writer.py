from __future__ import annotations

from pathlib import Path

import pandas as pd


def write_excel(path: Path, sheets: dict[str, pd.DataFrame]) -> None:
    with pd.ExcelWriter(path, engine="openpyxl") as writer:
        for sheet_name, frame in sheets.items():
            data = frame.copy()
            data.to_excel(writer, sheet_name=sheet_name[:31], index=False)
