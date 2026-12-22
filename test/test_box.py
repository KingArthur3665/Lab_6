import unittest

from python.box import Box, first


class TestBox(unittest.TestCase):

    def test_get(self):
        box = Box("Артур")
        self.assertEqual(box.get(), "Артур")

    def test_unwrap(self):
        box = Box(21)
        self.assertEqual(box.unwrap(), 21)

    def test_map(self):
        box = Box(75000)
        result = box.map(lambda price: price * 2)
        self.assertEqual(result.get(), 150000)

    def test_filter_success(self):
        box = Box(21)
        result = box.filter(lambda age: age >= 18)
        self.assertIsNotNone(result)
        self.assertEqual(result.get(), 21)

    def test_filter_failure(self):
        box = Box(21)
        result = box.filter(lambda age: age >= 25)
        self.assertIsNone(result)

    def test_first(self):
        users = ["Артур", "Иван", "Пётр"]
        self.assertEqual(first(users), "Артур")

    def test_first_empty(self):
        self.assertIsNone(first([]))


if __name__ == "__main__":
    unittest.main()