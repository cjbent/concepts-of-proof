import sqlite3
from datetime import datetime

class Save:
    def __init__(self, method: str) -> None:
        self.method = method
        if method == 'database':
            self._setup_db()

    @staticmethod
    def _setup_db() -> None:
        """Sets up the database if it doesn't already exist."""
        try:
            with sqlite3.connect('database.db') as conn:
                cursor = conn.cursor()
                cursor.execute(
                    """CREATE TABLE IF NOT EXISTS discord_db(
                        id INTEGER PRIMARY KEY AUTOINCREMENT,
                        token TEXT,
                        username TEXT,
                        display_name TEXT,
                        email_address TEXT,
                        email_verified TEXT,
                        phone_number TEXT,
                        phone_verified TEXT,
                        nitro_subscription TEXT,
                        profile_picture_url TEXT,
                        date_saved TEXT
                    )"""
                )
        except sqlite3.Error as e:
            print(f"Database setup error: {e}")

    @staticmethod
    def _to_db(data: dict) -> dict:
        """Inserts user data into the database."""
        try:
            with sqlite3.connect('database.db') as conn:
                cursor = conn.cursor()
                cursor.execute(
                    """INSERT INTO discord_db(
                        token,
                        username,
                        display_name,
                        email_address,
                        email_verified,
                        phone_number,
                        phone_verified,
                        nitro_subscription,
                        profile_picture_url,
                        date_saved
                    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                    (
                        data.get('token'),
                        data.get('username'),
                        data.get('display_name'),
                        data.get('email'),
                        data.get('email_verified'),
                        data.get('phone_number'),
                        data.get('phone_verified'),
                        data.get('nitro_subscription'),
                        data.get('profile_picture_url'),
                        datetime.now().strftime('%Y-%m-%d %H:%M:%S')
                    )
                )
                conn.commit()
                return {'status': 'success'}
        except sqlite3.Error as e:
            return {'error': str(e)}

    @staticmethod
    def _to_txt(data: dict) -> dict:
        """Saves user data to a text file."""
        try:
            with open('discord_data.txt', 'a+') as f:
                f.write(
                    f"""Token: {data['token']}
Username: {data['username']}
Display Name: {data['display_name']}
Email Address: {data['email']}
Email Verified: {data['email_verified']}
Phone Number: {data['phone_number']}
Phone Verified: {data['phone_verified']}
Nitro Subscription: {data['nitro_subscription']}
Profile Picture URL: {data['profile_picture_url']}
Date Saved: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}
\n
"""
                )
                return {'status': 'success'}
        except Exception as e:
            return {'error': str(e)}
