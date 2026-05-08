from __future__ import annotations

import pandas as pd


def build_order_metrics(orders: pd.DataFrame) -> tuple[pd.DataFrame, dict]:
    if orders.empty:
        summary = pd.DataFrame(
            [{"总订单数": 0, "总销售额": 0.0, "总商品件数": 0, "客单价": 0.0, "店铺数": 0}]
        )
        return summary, {
            "orders_count": 0,
            "sales_amount": 0.0,
            "quantity": 0,
            "avg_order_amount": 0.0,
        }

    order_count = int(orders["order_id"].nunique())
    sales_amount = float(orders["paid_amount"].sum())
    quantity = int(orders["quantity"].sum())
    shop_count = int(orders["shop_name"].nunique())
    avg_order_amount = round(sales_amount / order_count, 2) if order_count else 0.0
    summary = pd.DataFrame(
        [
            {
                "总订单数": order_count,
                "总销售额": round(sales_amount, 2),
                "总商品件数": quantity,
                "客单价": avg_order_amount,
                "店铺数": shop_count,
            }
        ]
    )
    return summary, {
        "orders_count": order_count,
        "sales_amount": round(sales_amount, 2),
        "quantity": quantity,
        "avg_order_amount": avg_order_amount,
    }


def build_sales_by_day(orders: pd.DataFrame) -> pd.DataFrame:
    if orders.empty:
        return pd.DataFrame(columns=["日期", "订单数", "销售额", "商品件数", "客单价"])
    current = orders.copy()
    current["日期"] = current["order_time"].dt.strftime("%Y-%m-%d")
    grouped = (
        current.groupby("日期", dropna=False)
        .agg(
            订单数=("order_id", "nunique"),
            销售额=("paid_amount", "sum"),
            商品件数=("quantity", "sum"),
        )
        .reset_index()
        .sort_values("日期")
    )
    grouped["销售额"] = grouped["销售额"].round(2)
    grouped["客单价"] = (grouped["销售额"] / grouped["订单数"]).round(2)
    return grouped
