import sqlite3
from contextlib import contextmanager
from collections.abc import Iterator


@contextmanager
def db_transaction(db_path: str) -> Iterator[sqlite3.Connection]:
    """
    Контекстный менеджер для работы с транзакциями SQLite.

    При успешном выполнении выполняет commit.
    При исключении выполняет rollback.
    В любом случае закрывает соединение.
    """
    connection = None

    try:
        connection = sqlite3.connect(db_path)

        # Передаём соединение в блок with.
        yield connection

        # Если ошибок не было — сохраняем изменения.
        connection.commit()

    except Exception:
        # При ошибке отменяем изменения.
        if connection is not None:
            connection.rollback()
        raise

    finally:
        # Всегда закрываем соединение.
        if connection is not None:
            connection.close()