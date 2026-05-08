from __future__ import annotations

import json
from datetime import datetime
from pathlib import Path
from uuid import uuid4

from fastapi import UploadFile

from app.schemas.api import AnalyzeResponse, GeneratedFileInfo
from app.schemas.task import ProcessingTask
from app.settings import Settings
from app.workflow import run_pipeline


SUMMARY_FILE = "summary.json"


class ApiService:
    def __init__(self, settings: Settings, logger) -> None:
        self.settings = settings
        self.logger = logger

    async def analyze_uploads(self, files: list[UploadFile], top_n: int, base_url: str = "") -> AnalyzeResponse:
        task_id = self._new_task_id()
        task_dir = self.settings.api_tasks_dir / task_id
        input_dir = task_dir / "input"
        output_dir = task_dir / "output"
        input_dir.mkdir(parents=True, exist_ok=True)
        output_dir.mkdir(parents=True, exist_ok=True)

        for upload in files:
            if not upload.filename:
                continue
            target = input_dir / Path(upload.filename).name
            content = await upload.read()
            target.write_bytes(content)

        pipeline_result = run_pipeline(
            ProcessingTask(input_dir=input_dir, output_dir=output_dir, top_n=top_n),
            self.settings,
            self.logger,
        )
        response = self._build_response(task_id, pipeline_result.summary, base_url)
        self._write_summary(task_dir, response)
        return response

    def get_task_summary(self, task_id: str, base_url: str = "") -> AnalyzeResponse:
        task_dir = self.settings.api_tasks_dir / task_id
        summary_path = task_dir / SUMMARY_FILE
        if not summary_path.exists():
            raise FileNotFoundError(task_id)
        payload = json.loads(summary_path.read_text(encoding="utf-8"))
        response = AnalyzeResponse.model_validate(payload)
        if base_url:
            response.generated_files = [
                GeneratedFileInfo(
                    name=item.name,
                    path=item.path,
                    download_url=f"{base_url.rstrip('/')}/tasks/{task_id}/files/{item.name}",
                )
                for item in response.generated_files
            ]
        return response

    def resolve_generated_file(self, task_id: str, filename: str) -> Path:
        file_path = self.settings.api_tasks_dir / task_id / "output" / filename
        if not file_path.exists():
            raise FileNotFoundError(filename)
        return file_path

    def _new_task_id(self) -> str:
        return f"{datetime.now().strftime('%Y%m%d_%H%M%S')}_{uuid4().hex[:8]}"

    def _build_response(self, task_id: str, summary: dict, base_url: str) -> AnalyzeResponse:
        generated_files = [
            GeneratedFileInfo(
                name=item["name"],
                path=item["path"],
                download_url=f"{base_url.rstrip('/')}/tasks/{task_id}/files/{item['name']}" if base_url else "",
            )
            for item in summary["generated_files"]
        ]
        return AnalyzeResponse(
            task_id=task_id,
            orders=summary["orders"],
            refunds=summary["refunds"],
            errors=summary["errors"],
            top_n=summary["top_n"],
            metrics=summary.get("metrics", {}),
            generated_files=generated_files,
        )

    def _write_summary(self, task_dir: Path, response: AnalyzeResponse) -> None:
        summary_path = task_dir / SUMMARY_FILE
        summary_path.write_text(response.model_dump_json(indent=2), encoding="utf-8")
