ORDER_REQUIRED_COLUMNS = [
    "order_id",
    "shop_name",
    "order_time",
    "product_name",
    "sku",
    "quantity",
    "paid_amount",
    "order_status",
]

REFUND_REQUIRED_COLUMNS = [
    "order_id",
    "shop_name",
    "product_name",
    "sku",
    "refund_time",
    "refund_amount",
]

ORDER_COLUMN_MAPPING = {
    "订单编号": "order_id",
    "订单号": "order_id",
    "订单id": "order_id",
    "店铺": "shop_name",
    "店铺名称": "shop_name",
    "下单时间": "order_time",
    "支付时间": "pay_time",
    "商品名称": "product_name",
    "商品": "product_name",
    "商品编码": "sku",
    "商品sku": "sku",
    "sku编码": "sku",
    "类目": "category",
    "商品分类": "category",
    "数量": "quantity",
    "购买数量": "quantity",
    "件数": "quantity",
    "原价金额": "origin_amount",
    "原价": "origin_amount",
    "优惠金额": "discount_amount",
    "实付金额": "paid_amount",
    "实付金额(元)": "paid_amount",
    "买家实付": "paid_amount",
    "运费": "freight_amount",
    "省份": "province",
    "收货省份": "province",
    "订单状态": "order_status",
}

REFUND_COLUMN_MAPPING = {
    "退款单号": "refund_id",
    "售后单号": "refund_id",
    "订单编号": "order_id",
    "订单号": "order_id",
    "店铺": "shop_name",
    "店铺名称": "shop_name",
    "商品名称": "product_name",
    "商品": "product_name",
    "商品编码": "sku",
    "商品sku": "sku",
    "退款时间": "refund_time",
    "售后时间": "refund_time",
    "退款金额": "refund_amount",
    "退款金额(元)": "refund_amount",
    "退款原因": "refund_reason",
    "原因": "refund_reason",
    "售后状态": "after_sale_status",
}

ORDER_STATUS_NORMALIZATION = {
    "已支付": "已支付",
    "待发货": "待发货",
    "已发货": "已发货",
    "已完成": "已完成",
    "交易成功": "已完成",
    "退款成功": "退款成功",
    "已退款": "退款成功",
}

AFTER_SALE_STATUS_NORMALIZATION = {
    "退款成功": "退款成功",
    "已退款": "退款成功",
    "退款中": "退款中",
    "售后完成": "退款成功",
    "已关闭": "已关闭",
}
