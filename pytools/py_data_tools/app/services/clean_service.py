from __future__ import annotations

from dataclasses import dataclass

import pandas as pd

from app.constants import (
    AFTER_SALE_STATUS_NORMALIZATION,
    ORDER_COLUMN_MAPPING,
    ORDER_REQUIRED_COLUMNS,
    ORDER_STATUS_NORMALIZATION,
    REFUND_COLUMN_MAPPING,
    REFUND_REQUIRED_COLUMNS,
)
from app.services.import_service import ImportedData
from app.utils.dataframe_helper import (
    normalize_columns,
    normalize_datetime_column,
    normalize_number_column,
    normalize_string_column,
)
from app.utils.validator import find_missing_columns


@dataclass
class CleanedData:
    orders: pd.DataFrame
    refunds: pd.DataFrame
    errors: pd.DataFrame


class CleanService:
    def run(self, imported: ImportedData) -> CleanedData:
        errors = list(imported.errors)
        order_frames: list[pd.DataFrame] = []
        refund_frames: list[pd.DataFrame] = []

        for idx, frame in enumerate(imported.orders):
            current = normalize_columns(frame, ORDER_COLUMN_MAPPING)
            missing = find_missing_columns(current, ORDER_REQUIRED_COLUMNS)
            if missing:
                errors.append({"file": imported.order_sources[idx], "reason": f"缺少订单列: {', '.join(missing)}"})
                continue
            order_frames.append(self._clean_orders(current))

        for idx, frame in enumerate(imported.refunds):
            current = normalize_columns(frame, REFUND_COLUMN_MAPPING)
            missing = find_missing_columns(current, REFUND_REQUIRED_COLUMNS)
            if missing:
                errors.append({"file": imported.refund_sources[idx], "reason": f"缺少退款列: {', '.join(missing)}"})
                continue
            refund_frames.append(self._clean_refunds(current))

        orders = pd.concat(order_frames, ignore_index=True) if order_frames else pd.DataFrame(columns=ORDER_REQUIRED_COLUMNS)
        refunds = pd.concat(refund_frames, ignore_index=True) if refund_frames else pd.DataFrame(columns=REFUND_REQUIRED_COLUMNS)
        if not orders.empty:
            orders = orders.drop_duplicates(subset=["order_id", "sku", "order_time", "paid_amount"])
        if not refunds.empty:
            refunds = refunds.drop_duplicates(subset=["order_id", "sku", "refund_time", "refund_amount"])
        return CleanedData(
            orders=orders,
            refunds=refunds,
            errors=pd.DataFrame(errors),
        )

    def _clean_orders(self, frame: pd.DataFrame) -> pd.DataFrame:
        current = frame.copy()
        current = current.dropna(how="all")
        for column in ["order_id", "shop_name", "product_name", "sku", "category", "province", "order_status"]:
            if column in current.columns:
                current[column] = normalize_string_column(current[column])
        if "sku" in current.columns:
            current["sku"] = current["sku"].str.upper()

        for column in ["quantity"]:
            if column in current.columns:
                current[column] = normalize_number_column(current[column]).fillna(0).astype(int)

        for column in ["origin_amount", "discount_amount", "paid_amount", "freight_amount"]:
            if column in current.columns:
                current[column] = normalize_number_column(current[column]).fillna(0.0)

        for column in ["order_time", "pay_time"]:
            if column in current.columns:
                current[column] = normalize_datetime_column(current[column])

        if "order_status" in current.columns:
            current["order_status"] = current["order_status"].replace(ORDER_STATUS_NORMALIZATION)

        current = current[current["order_id"] != ""]
        current = current[current["paid_amount"].notna()]
        current = current[current["paid_amount"] >= 0]
        return current

    def _clean_refunds(self, frame: pd.DataFrame) -> pd.DataFrame:
        current = frame.copy()
        current = current.dropna(how="all")
        for column in ["refund_id", "order_id", "shop_name", "product_name", "sku", "refund_reason", "after_sale_status"]:
            if column in current.columns:
                current[column] = normalize_string_column(current[column])
        if "sku" in current.columns:
            current["sku"] = current["sku"].str.upper()
        if "refund_amount" in current.columns:
            current["refund_amount"] = normalize_number_column(current["refund_amount"]).fillna(0.0)
        if "refund_time" in current.columns:
            current["refund_time"] = normalize_datetime_column(current["refund_time"])
        if "after_sale_status" in current.columns:
            current["after_sale_status"] = current["after_sale_status"].replace(AFTER_SALE_STATUS_NORMALIZATION)
        current = current[current["order_id"] != ""]
        current = current[current["refund_amount"].notna()]
        current = current[current["refund_amount"] >= 0]
        return current
