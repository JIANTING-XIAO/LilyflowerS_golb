from __future__ import annotations

from dataclasses import dataclass

import pandas as pd

from app.processors.order_processor import build_order_metrics, build_sales_by_day
from app.processors.refund_processor import build_refund_metrics
from app.processors.sku_processor import build_sku_summary
from app.services.clean_service import CleanedData


@dataclass
class AnalyzedData:
    clean_orders: pd.DataFrame
    clean_refunds: pd.DataFrame
    error_rows: pd.DataFrame
    sales_summary: pd.DataFrame
    daily_report: pd.DataFrame
    sku_summary: pd.DataFrame
    refund_summary: pd.DataFrame
    metrics: dict


class AnalyzeService:
    def __init__(self, top_n: int = 10) -> None:
        self.top_n = top_n

    def run(self, cleaned: CleanedData) -> AnalyzedData:
        sales_summary, order_metrics = build_order_metrics(cleaned.orders)
        daily_report = build_sales_by_day(cleaned.orders)
        sku_summary = build_sku_summary(cleaned.orders, self.top_n)
        refund_summary, refund_metrics = build_refund_metrics(cleaned.refunds, cleaned.orders, self.top_n)

        metrics = {
            **order_metrics,
            **refund_metrics,
        }
        return AnalyzedData(
            clean_orders=cleaned.orders,
            clean_refunds=cleaned.refunds,
            error_rows=cleaned.errors,
            sales_summary=sales_summary,
            daily_report=daily_report,
            sku_summary=sku_summary,
            refund_summary=refund_summary,
            metrics=metrics,
        )
