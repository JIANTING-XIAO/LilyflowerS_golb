from __future__ import annotations

import pandas as pd


def build_refund_metrics(refunds: pd.DataFrame, orders: pd.DataFrame, top_n: int) -> tuple[pd.DataFrame, dict]:
    if refunds.empty:
        summary = pd.DataFrame(columns=["SKU", "商品名称", "退款单数", "退款金额", "主要退款原因"])
        return summary, {
            "refund_count": 0,
            "refund_amount": 0.0,
            "refund_rate": 0.0,
        }

    reason_summary = (
        refunds.groupby(["sku", "product_name", "refund_reason"], dropna=False)
        .size()
        .reset_index(name="count")
        .sort_values(["sku", "count"], ascending=[True, False])
    )
    top_reasons = (
        reason_summary.drop_duplicates(subset=["sku", "product_name"])
        .rename(columns={"refund_reason": "主要退款原因"})
        [["sku", "product_name", "主要退款原因"]]
    )
    grouped = (
        refunds.groupby(["sku", "product_name"], dropna=False)
        .agg(
            退款单数=("order_id", "nunique"),
            退款金额=("refund_amount", "sum"),
        )
        .reset_index()
        .merge(top_reasons, on=["sku", "product_name"], how="left")
        .rename(columns={"sku": "SKU", "product_name": "商品名称"})
        .sort_values(["退款金额", "退款单数"], ascending=[False, False])
        .head(top_n)
    )
    grouped["退款金额"] = grouped["退款金额"].round(2)

    refund_count = int(refunds["order_id"].nunique())
    refund_amount = float(refunds["refund_amount"].sum())
    order_count = int(orders["order_id"].nunique()) if not orders.empty else 0
    refund_rate = round(refund_count / order_count * 100, 2) if order_count else 0.0

    return grouped, {
        "refund_count": refund_count,
        "refund_amount": round(refund_amount, 2),
        "refund_rate": refund_rate,
    }
