from __future__ import annotations

import argparse
import json
from pathlib import Path

from app.logging_config import configure_logging, get_logger
from app.schemas.task import ProcessingTask
from app.settings import Settings, load_settings
from app.workflow import run_pipeline


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="站长自用的 Python 电商 Excel 数据处理与分析工具",
    )
    parser.add_argument(
        "--input-dir",
        default=None,
        help="待处理 Excel 所在目录，默认读取配置中的 input 目录。",
    )
    parser.add_argument(
        "--output-dir",
        default=None,
        help="分析结果输出目录，默认读取配置中的 output 目录。",
    )
    parser.add_argument(
        "--top-n",
        type=int,
        default=None,
        help="热销商品和高退款商品榜单数量，默认读取配置。",
    )
    parser.add_argument(
        "--print-json",
        action="store_true",
        help="执行完成后打印 JSON 结果摘要。",
    )
    return parser


def run(task: ProcessingTask, settings: Settings) -> dict:
    logger = get_logger()
    return run_pipeline(task, settings, logger).summary


def main() -> int:
    parser = build_parser()
    args = parser.parse_args()
    settings = load_settings()
    configure_logging()

    input_dir = Path(args.input_dir) if args.input_dir else settings.input_dir
    output_dir = Path(args.output_dir) if args.output_dir else settings.output_dir
    top_n = args.top_n if args.top_n else settings.top_n

    task = ProcessingTask(
        input_dir=input_dir,
        output_dir=output_dir,
        top_n=top_n,
    )
    summary = run(task, settings)
    if args.print_json:
        print(json.dumps(summary, ensure_ascii=False, indent=2))
    return 0
