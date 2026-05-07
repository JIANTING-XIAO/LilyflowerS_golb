from __future__ import annotations

from dataclasses import dataclass, field
from pathlib import Path

import pandas as pd

from app.repositories.file_repository import FileRepository
from app.utils.excel_reader import read_excel_file


@dataclass
class ImportedData:
    orders: list[pd.DataFrame] = field(default_factory=list)
    refunds: list[pd.DataFrame] = field(default_factory=list)
    errors: list[dict] = field(default_factory=list)
    order_sources: list[str] = field(default_factory=list)
    refund_sources: list[str] = field(default_factory=list)


class ImportService:
    def __init__(self) -> None:
        self.file_repository = FileRepository()

    def run(self, input_dir: Path) -> ImportedData:
        imported = ImportedData()
        files = self.file_repository.list_excel_files(input_dir)
        if not files:
            raise FileNotFoundError(f"输入目录中没有找到 Excel 文件：{input_dir}")

        for file_path in files:
            try:
                frame = read_excel_file(file_path)
                lower_columns = {str(col).lower() for col in frame.columns}
                if {"退款金额", "退款金额(元)", "退款原因", "售后状态"} & set(frame.columns):
                    imported.refunds.append(frame)
                    imported.refund_sources.append(file_path.name)
                elif {"refund_amount", "refund_reason", "after_sale_status"} & lower_columns:
                    imported.refunds.append(frame)
                    imported.refund_sources.append(file_path.name)
                else:
                    imported.orders.append(frame)
                    imported.order_sources.append(file_path.name)
            except Exception as exc:  # pragma: no cover
                imported.errors.append({"file": file_path.name, "reason": str(exc)})
        return imported
