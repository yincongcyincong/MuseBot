CREATE TABLE admin_users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username VARCHAR(255) NOT NULL DEFAULT '',
				password VARCHAR(100) NOT NULL DEFAULT '',
				create_time int(10) NOT NULL DEFAULT '0',
				update_time int(10) NOT NULL DEFAULT '0'
			);

CREATE TABLE bot (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				address VARCHAR(255) NOT NULL DEFAULT '',
				name VARCHAR(255) NOT NULL DEFAULT '',
				key_file TEXT NOT NULL,
				crt_file TEXT NOT NULL,
				ca_file TEXT NOT NULL,
				command TEXT NOT NULL,
				create_time int(11) NOT NULL DEFAULT '0',
				update_time int(11) NOT NULL DEFAULT '0',
				is_deleted int(10) NOT NULL DEFAULT '0'
			);

insert into admin_users values(1, 'admin', '21232f297a57a5a743894a0e4a801fc3', strftime('%s','now'), strftime('%s','now'));
