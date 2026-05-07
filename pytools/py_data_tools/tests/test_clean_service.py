from __future__ import annotations

import pandas as pd

from app.services.clean_service import CleanService
from app.services.import_service import ImportedData


def test_clean_service_normalizes_order_fields() -> None:
    service = CleanService()
    imported = ImportedData(
        orders=[
            pd.DataFrame(
                [
                    {
                        "订单编号": " A1001 ",
                        "店铺名称": "店铺A",
                        "下单时间": "2026/05/08 10:21",
                        "商品名称": "短袖T恤",
                        "商品SKU": "sku-001",
                        "数量": "2",
                        "实付金额(元)": "179元",
                        "订单状态": "已支付",
                    }
                ]
            )
        ],
        refunds=[],
        order_sources=["orders.xlsx"],
        refund_sources=[],
    )
    result = service.run(imported)
    assert result.orders.iloc[0]["order_id"] == "A1001"
    assert result.orders.iloc[0]["sku"] == "SKU-001"
    assert float(result.orders.iloc[0]["paid_amount"]) == 179.0
