CREATE TABLE users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id int(11) NOT NULL DEFAULT '0',
				mode VARCHAR(30) NOT NULL DEFAULT '',
				updatetime int(10) NOT NULL DEFAULT '0'
			);

CREATE TABLE records (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id int(11) NOT NULL DEFAULT '0',
				question TEXT NOT NULL,
				answer TEXT NOT NULL
			);

CREATE INDEX idx_records_user_id ON users(user_id);
