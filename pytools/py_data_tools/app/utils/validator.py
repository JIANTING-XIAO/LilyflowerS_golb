from __future__ import annotations

import pandas as pd


def find_missing_columns(frame: pd.DataFrame, required_columns: list[str]) -> list[str]:
    existing = set(frame.columns)
    return [column for column in required_columns if column not in existing]
