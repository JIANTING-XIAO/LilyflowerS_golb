from __future__ import annotations

import re

import pandas as pd


def normalize_columns(frame: pd.DataFrame, mapping: dict[str, str]) -> pd.DataFrame:
    rename_map: dict[str, str] = {}
    for column in frame.columns:
        normalized = str(column).strip()
        rename_map[column] = mapping.get(normalized, mapping.get(normalized.lower(), normalized))
    current = frame.rename(columns=rename_map)
    current.columns = [str(col).strip() for col in current.columns]
    return current


def normalize_string_column(series: pd.Series) -> pd.Series:
    return series.fillna("").astype(str).str.strip()


def normalize_number_column(series: pd.Series) -> pd.Series:
    cleaned = (
        series.fillna("")
        .astype(str)
        .str.replace(",", "", regex=False)
        .str.replace("元", "", regex=False)
        .str.replace("¥", "", regex=False)
        .str.replace(r"[^\d\.\-]", "", regex=True)
    )
    return pd.to_numeric(cleaned, errors="coerce")


def normalize_datetime_column(series: pd.Series) -> pd.Series:
    return pd.to_datetime(series, errors="coerce")
