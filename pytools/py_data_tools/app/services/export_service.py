from __future__ import annotations

from pathlib import Path

from app.repositories.report_repository import ReportRepository
from app.services.analyze_service import AnalyzedData
from app.utils.excel_writer import write_excel


class ExportService:
    def __init__(self) -> None:
        self.report_repository = ReportRepository()

    def run(self, analyzed: AnalyzedData, output_dir: Path) -> list[dict[str, str]]:
        self.report_repository.prepare_output_dirs(output_dir)
        files: list[dict[str, str]] = []

        export_map = {
            "clean_orders.xlsx": {"订单明细": analyzed.clean_orders},
            "clean_refunds.xlsx": {"退款明细": analyzed.clean_refunds},
            "sales_summary.xlsx": {"销售汇总": analyzed.sales_summary},
            "sku_summary.xlsx": {"SKU汇总": analyzed.sku_summary},
            "refund_summary.xlsx": {"退款汇总": analyzed.refund_summary},
            "daily_report.xlsx": {
                "日报": analyzed.daily_report,
                "销售汇总": analyzed.sales_summary,
                "SKU汇总": analyzed.sku_summary,
                "退款汇总": analyzed.refund_summary,
            },
            "error_rows.xlsx": {"异常数据": analyzed.error_rows},
        }

        for filename, sheets in export_map.items():
            path = output_dir / filename
            write_excel(path, sheets)
            files.append({"name": filename, "path": str(path)})
        return files
