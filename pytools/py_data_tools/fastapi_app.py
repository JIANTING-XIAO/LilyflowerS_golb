from __future__ import annotations

from fastapi import FastAPI, File, Form, HTTPException, Request, UploadFile
from fastapi.responses import FileResponse

from app.api_service import ApiService
from app.logging_config import configure_logging, get_logger
from app.schemas.api import AnalyzeResponse, HealthResponse
from app.settings import load_settings

configure_logging()
logger = get_logger()
settings = load_settings()
service = ApiService(settings, logger)

app = FastAPI(
    title="py_data_tools API",
    description="站长自用的电商 Excel 数据处理与分析 FastAPI 服务",
    version="1.0.0",
)


def base_url_from_request(request: Request) -> str:
    return str(request.base_url).rstrip("/") + "/api"


@app.get("/health", response_model=HealthResponse)
def health() -> HealthResponse:
    return HealthResponse(status="ok", service="py_data_tools")


@app.post("/api/analyze", response_model=AnalyzeResponse)
async def analyze(
    request: Request,
    files: list[UploadFile] = File(..., description="待分析的 Excel 文件"),
    top_n: int = Form(default=settings.top_n),
) -> AnalyzeResponse:
    valid_files = [file for file in files if file.filename]
    if not valid_files:
        raise HTTPException(status_code=400, detail="请至少上传一个 Excel 文件。")
    try:
        return await service.analyze_uploads(valid_files, top_n=top_n, base_url=base_url_from_request(request))
    except FileNotFoundError as exc:
        raise HTTPException(status_code=400, detail=str(exc)) from exc
    except Exception as exc:  # pragma: no cover
        logger.exception("分析任务失败")
        raise HTTPException(status_code=500, detail=f"分析任务失败：{exc}") from exc


@app.get("/api/tasks/{task_id}", response_model=AnalyzeResponse)
def get_task(task_id: str, request: Request) -> AnalyzeResponse:
    try:
        return service.get_task_summary(task_id, base_url=base_url_from_request(request))
    except FileNotFoundError as exc:
        raise HTTPException(status_code=404, detail=f"任务不存在：{task_id}") from exc


@app.get("/api/tasks/{task_id}/files/{filename}")
def download_file(task_id: str, filename: str) -> FileResponse:
    try:
        file_path = service.resolve_generated_file(task_id, filename)
    except FileNotFoundError as exc:
        raise HTTPException(status_code=404, detail=f"文件不存在：{filename}") from exc
    return FileResponse(
        path=file_path,
        filename=file_path.name,
        media_type="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    )
