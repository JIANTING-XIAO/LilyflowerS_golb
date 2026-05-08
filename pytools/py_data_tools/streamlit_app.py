from __future__ import annotations

import io
import shutil
from datetime import datetime
from pathlib import Path

import streamlit as st

from app.logging_config import configure_logging, get_logger
from app.schemas.task import ProcessingTask
from app.settings import load_settings
from app.workflow import run_pipeline


def save_uploaded_files(uploaded_files: list, target_dir: Path) -> None:
    target_dir.mkdir(parents=True, exist_ok=True)
    for uploaded in uploaded_files:
        destination = target_dir / uploaded.name
        with destination.open("wb") as file:
            file.write(uploaded.getbuffer())


def clear_directory(path: Path) -> None:
    path.mkdir(parents=True, exist_ok=True)
    for child in path.iterdir():
        if child.is_file():
            child.unlink()
        elif child.is_dir():
            shutil.rmtree(child)


def render_generated_files(files: list[dict[str, str]]) -> None:
    st.subheader("导出结果")
    for file_info in files:
        file_path = Path(file_info["path"])
        if not file_path.exists():
            continue
        with file_path.open("rb") as file:
            st.download_button(
                label=f"下载 {file_info['name']}",
                data=file.read(),
                file_name=file_info["name"],
                mime="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
                use_container_width=True,
            )


def render_dataframes(result) -> None:
    analyzed = result.analyzed
    st.subheader("数据预览")
    tabs = st.tabs(
        [
            "销售汇总",
            "日报",
            "SKU 汇总",
            "退款汇总",
            "清洗后订单",
            "清洗后退款",
            "异常数据",
        ]
    )
    with tabs[0]:
        st.dataframe(analyzed.sales_summary, use_container_width=True)
    with tabs[1]:
        st.dataframe(analyzed.daily_report, use_container_width=True)
    with tabs[2]:
        st.dataframe(analyzed.sku_summary, use_container_width=True)
    with tabs[3]:
        st.dataframe(analyzed.refund_summary, use_container_width=True)
    with tabs[4]:
        st.dataframe(analyzed.clean_orders, use_container_width=True)
    with tabs[5]:
        st.dataframe(analyzed.clean_refunds, use_container_width=True)
    with tabs[6]:
        st.dataframe(analyzed.error_rows, use_container_width=True)


def main() -> None:
    configure_logging()
    logger = get_logger()
    settings = load_settings()

    st.set_page_config(
        page_title="电商 Excel 数据处理工具",
        page_icon="📊",
        layout="wide",
    )

    st.title("电商 Excel 数据处理工具")
    st.caption("站长自用的 Python 电商 Excel 批量导入、清洗、分析与导出页面。")

    with st.sidebar:
        st.header("处理配置")
        top_n = st.number_input("排行榜数量", min_value=1, max_value=100, value=settings.top_n)
        keep_files = st.checkbox("保留本次上传文件", value=False)
        st.markdown("支持上传订单和退款 Excel，工具会自动识别并生成汇总结果。")

    uploaded_files = st.file_uploader(
        "上传 Excel 文件",
        type=["xlsx", "xls"],
        accept_multiple_files=True,
    )

    if st.button("开始分析", type="primary", use_container_width=True):
        if not uploaded_files:
            st.warning("请先上传至少一个 Excel 文件。")
            return

        run_id = datetime.now().strftime("%Y%m%d_%H%M%S")
        input_dir = settings.temp_dir / f"streamlit_{run_id}" / "input"
        output_dir = settings.temp_dir / f"streamlit_{run_id}" / "output"
        clear_directory(input_dir)
        clear_directory(output_dir)
        save_uploaded_files(uploaded_files, input_dir)

        task = ProcessingTask(input_dir=input_dir, output_dir=output_dir, top_n=int(top_n))
        with st.spinner("正在处理 Excel 并生成报表，请稍候..."):
            result = run_pipeline(task, settings, logger)

        summary = result.summary
        metrics = summary["metrics"]

        col1, col2, col3, col4 = st.columns(4)
        col1.metric("订单数", summary["orders"])
        col2.metric("退款数", summary["refunds"])
        col3.metric("销售额", metrics.get("sales_amount", 0.0))
        col4.metric("退款率", f'{metrics.get("refund_rate", 0.0)}%')

        render_generated_files(summary["generated_files"])
        render_dataframes(result)

        if not keep_files:
            st.info("已生成可下载结果；页面刷新后临时文件不会自动复用。")


if __name__ == "__main__":
    main()
