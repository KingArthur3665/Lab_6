from typing import Callable, Generic, TypeVar

T = TypeVar("T")
U = TypeVar("U")


class Box(Generic[T]):
    """Обобщённый контейнер для хранения одного значения."""

    def __init__(self, value: T) -> None:
        self._value = value

    def get(self) -> T:
        """Возвращает хранящееся значение."""
        return self._value

    def map(self, func: Callable[[T], U]) -> "Box[U]":
        """Применяет функцию к значению и возвращает новый Box."""
        return Box(func(self._value))

    def filter(self, predicate: Callable[[T], bool]) -> "Box[T] | None":
        """Возвращает Box, если значение прошло проверку."""
        if predicate(self._value):
            return self
        return None

    def unwrap(self) -> T:
        """Извлекает хранящееся значение."""
        return self._value


def first(items: list[T]) -> T | None:
    """Возвращает первый элемент списка или None."""
    if not items:
        return None
    return items[0]