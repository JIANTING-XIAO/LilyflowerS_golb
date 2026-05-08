from __future__ import annotations

import logging

LOGGER_NAME = "py_data_tools"


def configure_logging() -> None:
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s [%(levelname)s] %(name)s: %(message)s",
    )


def get_logger() -> logging.Logger:
    return logging.getLogger(LOGGER_NAME)
