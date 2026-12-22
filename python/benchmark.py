import timeit
from box import Box

box = Box(75000)

results = timeit.repeat(
    "box.get()",
    globals=globals(),
    number=1_000_000,
    repeat=5,
)

best = min(results)
print(f"Лучшее время: {best:.6f} секунд")
print(f"Время на операцию: {best / 1_000_000 * 1_000_000_000:.2f} нс")