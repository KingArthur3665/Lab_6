import os
import sqlite3
import unittest

from python.database import db_transaction


DB_PATH = "test_artur.db"


class TestDatabaseTransaction(unittest.TestCase):

    def setUp(self):
        if os.path.exists(DB_PATH):
            os.remove(DB_PATH)

        with db_transaction(DB_PATH) as db:
            db.execute("""
                CREATE TABLE users (
                    name TEXT,
                    age INTEGER,
                    city TEXT,
                    street TEXT,
                    house TEXT
                )
            """)

    def tearDown(self):
        if os.path.exists(DB_PATH):
            os.remove(DB_PATH)

    def test_commit(self):
        with db_transaction(DB_PATH) as db:
            db.execute(
                "INSERT INTO users VALUES (?, ?, ?, ?, ?)",
                ("Артур", 21, "Ставрополь", "Кулакова", "2")
            )

        connection = sqlite3.connect(DB_PATH)
        try:
            user = connection.execute(
                "SELECT * FROM users"
            ).fetchone()
        finally:
            connection.close()

        self.assertEqual(
            user,
            ("Артур", 21, "Ставрополь", "Кулакова", "2")
        )

    def test_rollback(self):
        with self.assertRaises(ValueError):
            with db_transaction(DB_PATH) as db:
                db.execute(
                    "INSERT INTO users VALUES (?, ?, ?, ?, ?)",
                    ("Артур", 21, "Ставрополь", "Кулакова", "2")
                )
                raise ValueError("Тестовая ошибка")

        connection = sqlite3.connect(DB_PATH)
        try:
            count = connection.execute(
                "SELECT COUNT(*) FROM users"
            ).fetchone()[0]
        finally:
            connection.close()

        self.assertEqual(count, 0)


if __name__ == "__main__":
    unittest.main()