CREATE TABLE IF NOT EXISTS users (
				id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				user_id varchar(100) NOT NULL DEFAULT 0,
				mode VARCHAR(100) NOT NULL DEFAULT '',
				update_time INT(10) NOT NULL DEFAULT 0,
				token int(20) NOT NULL DEFAULT 0,
				avail_token int(20) NOT NULL DEFAULT 0,
			    create_time int(10) NOT NULL DEFAULT '0',
			    from_bot VARCHAR(255) NOT NULL DEFAULT ''
			);

CREATE TABLE IF NOT EXISTS records (
				id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				user_id varchar(100) NOT NULL DEFAULT 0,
				question MEDIUMTEXT NOT NULL,
				answer MEDIUMTEXT NOT NULL,
				content MEDIUMTEXT NOT NULL,
				create_time int(10) NOT NULL DEFAULT '0',
			    update_time int(10) NOT NULL DEFAULT '0',
				is_deleted int(10) NOT NULL DEFAULT '0',
				token int(10) NOT NULL DEFAULT 0,
			    mode VARCHAR(100) NOT NULL DEFAULT '',
			    record_type tinyint(1) NOT NULL DEFAULT 0 COMMENT '0:text, 1:image 2:video 3: web',
			    from_bot VARCHAR(255) NOT NULL DEFAULT ''
			);

CREATE TABLE IF NOT EXISTS rag_files (
				id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
				file_name VARCHAR(255) NOT NULL DEFAULT '',
				file_md5 VARCHAR(255) NOT NULL DEFAULT '',
    			vector_id TEXT NOT NULL,
				create_time int(10) NOT NULL DEFAULT '0',
				update_time int(10) NOT NULL DEFAULT '0',
				is_deleted int(10) NOT NULL DEFAULT '0',
    			from_bot VARCHAR(255) NOT NULL DEFAULT ''
			);

CREATE INDEX idx_users_user_id ON users(user_id);

CREATE INDEX idx_records_user_id ON records(user_id);

CREATE INDEX idx_records_create_time ON records(create_time);
