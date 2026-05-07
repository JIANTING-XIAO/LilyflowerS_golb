# py_data_tools

`py_data_tools` 是挂在 `Lily Blog` 仓库下的站长自用 Python 电商 Excel 数据处理与分析工具。

它的第一版目标是：

- 批量读取电商导出的 Excel
- 完成字段映射与数据清洗
- 输出订单、SKU、退款等基础分析结果
- 导出标准化 Excel 报表
- 提供一个可直接操作的 Streamlit 可视化界面

## 目录位置

```text
pytools/
  docs/
  py_data_tools/
```

其中：

- 需求文档：`pytools/docs/ecommerce_excel_tool_requirements.md`
- 当前工具目录：`pytools/py_data_tools/`

## 已实现能力

第一版目前已包含：

- 命令行入口
- Excel 批量导入
- 订单表与退款表识别
- 字段标准化与列名映射
- 基础清洗
- 销售汇总
- 日报汇总
- SKU 汇总
- 退款汇总
- 异常文件记录
- Excel 导出
- Streamlit 页面版入口

## 推荐目录结构

```text
py_data_tools/
  README.md
  requirements.txt
  .env.example
  main.py
  streamlit_app.py
  app/
  data/
  tests/
```

## 安装依赖

建议先在虚拟环境中安装依赖：

```powershell
cd D:\gostudy\lily_blog\pytools\py_data_tools
python -m venv .venv
.venv\Scripts\activate
pip install -r requirements.txt
```

## 准备输入文件

把待处理的 Excel 放到：

```text
pytools/py_data_tools/data/input/
```

支持第一版处理的文件类型：

- `.xlsx`
- `.xls`

## 运行方式

最简单的命令行运行方式：

```powershell
cd D:\gostudy\lily_blog\pytools\py_data_tools
python main.py --print-json
```

也可以手动指定输入输出目录：

```powershell
cd D:\gostudy\lily_blog\pytools\py_data_tools
python main.py --input-dir .\data\input --output-dir .\data\output --top-n 10 --print-json
```

## Streamlit 可视化界面

如果你想直接用页面上传 Excel、看结果、下载报表，可以运行：

```powershell
cd D:\gostudy\lily_blog\pytools\py_data_tools
streamlit run streamlit_app.py
```

打开浏览器后，你会得到一个可视化页面，可以：

- 批量上传订单/退款 Excel
- 调整排行榜数量
- 一键开始分析
- 预览销售汇总、日报、SKU 汇总、退款汇总
- 直接下载生成的 Excel 文件

## FastAPI 服务版

如果你想把这个工具接到现有 `React + Go` 系统里，更适合启动 FastAPI 服务：

```powershell
cd D:\gostudy\lily_blog\pytools\py_data_tools
uvicorn fastapi_app:app --host 0.0.0.0 --port 8010 --reload
```

启动后可用接口：

- `GET /health`
- `POST /api/analyze`
- `GET /api/tasks/{task_id}`
- `GET /api/tasks/{task_id}/files/{filename}`

### `POST /api/analyze`

请求方式：

- `multipart/form-data`
- 字段 `files`：上传一个或多个 Excel
- 字段 `top_n`：可选，控制榜单数量

返回内容：

- `task_id`
- `orders`
- `refunds`
- `errors`
- `metrics`
- `generated_files`

这样后续你可以让：

- React 负责上传页面和结果展示
- Go 负责权限、任务记录和中转
- Python FastAPI 负责真正的 Excel 清洗分析

## 输出结果

运行完成后，会在输出目录生成：

- `clean_orders.xlsx`
- `clean_refunds.xlsx`
- `sales_summary.xlsx`
- `sku_summary.xlsx`
- `refund_summary.xlsx`
- `daily_report.xlsx`
- `error_rows.xlsx`

## 当前字段映射说明

工具目前已经内置了一部分常见字段映射，例如：

- `订单编号` -> `order_id`
- `订单号` -> `order_id`
- `商品SKU` -> `sku`
- `实付金额(元)` -> `paid_amount`
- `退款金额(元)` -> `refund_amount`

详细字段设计请查看：

[`pytools/docs/ecommerce_excel_tool_requirements.md`](D:\gostudy\lily_blog\pytools\docs\ecommerce_excel_tool_requirements.md:1)

## 后续建议

你接下来可以继续扩展：

1. 增加更多平台字段映射
2. 增加店铺维度分析
3. 增加利润分析
4. 增加库存预警分析
5. 接入博客后台上传入口
