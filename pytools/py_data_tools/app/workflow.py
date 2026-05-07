from __future__ import annotations

from dataclasses import dataclass

from app.schemas.task import ProcessingTask
from app.services.analyze_service import AnalyzeService, AnalyzedData
from app.services.clean_service import CleanService
from app.services.export_service import ExportService
from app.services.import_service import ImportService
from app.settings import Settings


@dataclass
class PipelineResult:
    analyzed: AnalyzedData
    summary: dict


def run_pipeline(task: ProcessingTask, settings: Settings, logger) -> PipelineResult:
    importer = ImportService()
    cleaner = CleanService()
    analyzer = AnalyzeService(top_n=task.top_n)
    exporter = ExportService()

    logger.info("开始导入 Excel 文件：%s", task.input_dir)
    imported = importer.run(task.input_dir)
    logger.info(
        "导入完成，订单文件 %s 个，退款文件 %s 个，异常文件 %s 个",
        len(imported.order_sources),
        len(imported.refund_sources),
        len(imported.errors),
    )

    cleaned = cleaner.run(imported)
    logger.info(
        "清洗完成，订单数据 %s 行，退款数据 %s 行，异常数据 %s 行",
        len(cleaned.orders),
        len(cleaned.refunds),
        len(cleaned.errors),
    )

    analyzed = analyzer.run(cleaned)
    logger.info("分析完成，开始导出结果到：%s", task.output_dir)
    export_summary = exporter.run(analyzed, task.output_dir)
    logger.info("导出完成。")

    summary = {
        "input_dir": str(task.input_dir),
        "output_dir": str(task.output_dir),
        "orders": int(len(cleaned.orders)),
        "refunds": int(len(cleaned.refunds)),
        "errors": int(len(cleaned.errors)),
        "generated_files": export_summary,
        "top_n": task.top_n,
        "templates_dir": str(settings.templates_dir),
        "metrics": analyzed.metrics,
    }
    return PipelineResult(analyzed=analyzed, summary=summary)
