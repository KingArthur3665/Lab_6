class AppError(Exception):
    """Базовое исключение приложения."""
    pass


class ValidationError(AppError):
    """Ошибка проверки входных данных."""
    pass


class NotFoundError(AppError):
    """Ошибка: объект не найден."""
    pass


class StorageError(AppError):
    """Ошибка работы с хранилищем данных."""
    pass