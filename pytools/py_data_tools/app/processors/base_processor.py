from __future__ import annotations

import pandas as pd


class BaseProcessor:
    def process(self, frame: pd.DataFrame) -> pd.DataFrame:  # pragma: no cover
        raise NotImplementedError
