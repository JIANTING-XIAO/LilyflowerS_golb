from __future__ import annotations

import pandas as pd


def build_sku_summary(orders: pd.DataFrame, top_n: int) -> pd.DataFrame:
    if orders.empty:
        return pd.DataFrame(columns=["SKU", "商品名称", "销量", "销售额", "订单数"])
    grouped = (
        orders.groupby(["sku", "product_name"], dropna=False)
        .agg(
            销量=("quantity", "sum"),
            销售额=("paid_amount", "sum"),
            订单数=("order_id", "nunique"),
        )
        .reset_index()
        .rename(columns={"sku": "SKU", "product_name": "商品名称"})
        .sort_values(["销量", "销售额"], ascending=[False, False])
        .head(top_n)
    )
    grouped["销售额"] = grouped["销售额"].round(2)
    return grouped
