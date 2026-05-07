# py_data_tools 结构设计

`py_data_tools` 是挂在 `Lily Blog` 仓库下的独立 Python 数据处理工具模块，主要用于站长自用的电商 Excel 批量导入、清洗、分析与导出。

它的设计目标是：

- 不污染现有 `Go + React` 主业务结构
- 可以先独立运行，后续再接入博客后台
- 适合逐步扩展为“上传 Excel -> 自动处理 -> 导出结果”的数据工具

## 推荐目录结构

```text
tools/
  py_data_tools/
    README.md
    requirements.txt
    .env.example
    main.py
    app/
      __init__.py
      cli.py
      settings.py
      constants.py
      logging_config.py
      schemas/
        __init__.py
        task.py
        result.py
      services/
        __init__.py
        import_service.py
        clean_service.py
        analyze_service.py
        export_service.py
      processors/
        __init__.py
        base_processor.py
        order_processor.py
        sku_processor.py
        refund_processor.py
      repositories/
        __init__.py
        file_repository.py
        report_repository.py
      utils/
        __init__.py
        excel_reader.py
        excel_writer.py
        dataframe_helper.py
        date_helper.py
        validator.py
    data/
      input/
      output/
      temp/
      templates/
    tests/
      __init__.py
      test_import_service.py
      test_clean_service.py
      test_analyze_service.py
      test_export_service.py
```

## 每个文件/目录的职责

### 根目录文件

- `README.md`
  说明模块用途、运行方式、目录结构和后续接入方案。

- `requirements.txt`
  管理 Python 依赖，建议第一版包含：
  - `pandas`
  - `openpyxl`
  - `numpy`
  - `pydantic`
  - `python-dotenv`

- `.env.example`
  放本地运行需要的环境变量示例，例如输入目录、输出目录、默认模板路径。

- `main.py`
  工具启动入口。第一版可以先做命令行入口，后续再扩展成给 Go 后端调用的执行入口。

## app 目录

### 基础入口层

- `cli.py`
  命令行参数入口，例如：
  - 指定输入 Excel 目录
  - 指定输出目录
  - 指定分析类型
  - 指定日期范围

- `settings.py`
  统一读取环境变量和本地配置，避免配置分散在各个文件里。

- `constants.py`
  存放固定字段名、默认文件名、状态值、报表类型名等常量。

- `logging_config.py`
  配置日志格式、日志级别和日志输出位置。

### schemas 目录

- `task.py`
  定义一次处理任务的输入参数结构，例如导入目录、店铺名、时间范围。

- `result.py`
  定义处理结果结构，例如成功数、失败数、输出文件路径、汇总指标。

### services 目录

这是业务编排层，职责类似你 Go 后端里的 `service`。

- `import_service.py`
  负责批量扫描 Excel 文件、读取工作表、统一转成 DataFrame。

- `clean_service.py`
  负责清洗脏数据，例如：
  - 列名标准化
  - 空值处理
  - 重复订单去重
  - 时间字段格式统一
  - 金额字段转数值

- `analyze_service.py`
  负责核心分析逻辑，例如：
  - 销售额统计
  - SKU 维度汇总
  - 店铺维度汇总
  - 退款分析
  - 日期趋势分析

- `export_service.py`
  负责导出结果，例如：
  - 明细清洗表
  - 汇总结果表
  - 异常数据表
  - 最终 Excel 报表

### processors 目录

这是更细粒度的数据处理单元，适合按业务类型拆。

- `base_processor.py`
  定义通用处理器接口，统一约束输入输出。

- `order_processor.py`
  处理订单维度数据。

- `sku_processor.py`
  处理商品/SKU 维度分析。

- `refund_processor.py`
  处理退款、售后、异常订单等数据。

### repositories 目录

这里不是数据库仓储，而是“文件与结果存储访问层”。

- `file_repository.py`
  封装输入文件扫描、模板定位、输出目录创建等文件操作。

- `report_repository.py`
  统一管理分析结果文件和导出结果文件的保存位置。

### utils 目录

放通用工具函数，不直接承担业务语义。

- `excel_reader.py`
  封装 Excel 读取逻辑。

- `excel_writer.py`
  封装 Excel 导出逻辑。

- `dataframe_helper.py`
  封装常用 DataFrame 操作。

- `date_helper.py`
  处理日期转换、区间切分等。

- `validator.py`
  校验文件格式、必填列、数据合法性。

## data 目录

- `input/`
  本地导入待处理的 Excel 文件。

- `output/`
  分析完成后的导出结果。

- `temp/`
  中间临时文件。

- `templates/`
  固定导出模板、列映射模板、标准字段模板。

## tests 目录

建议至少覆盖以下测试：

- 导入是否成功
- 列名映射是否正确
- 清洗逻辑是否稳定
- 汇总结果是否正确
- 导出文件是否生成

## 为什么这样设计

这个结构适合你当前仓库，原因是：

- 它和 `lily_back`、`lily_front` 平级，不会混入 Go 后端目录
- 它保留了“未来接入博客后台”的可能
- 它的 `service / processor / utils` 分层方式，和你现有 Go 项目理解成本接近
- 后续如果要做成独立脚本、桌面工具或微服务，都可以平滑扩展

## 后续接入博客系统的建议

第一阶段建议独立运行：

- 手动放入 Excel
- 本地执行 Python 工具
- 输出分析报表

第二阶段再接入后台：

- React 后台上传 Excel
- Go 后端创建任务
- Python 工具执行处理
- 处理结果回传给后台页面下载

这样可以确保项目结构清晰，不会一开始就把三种技术强耦合在一起。
