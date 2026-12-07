CREATE TABLE IF NOT EXISTS files (
  hash CHAR(6),
  user VARCHAR(255),
  filename VARCHAR(255),
  ip VARCHAR(45)
);

CREATE TABLE IF NOT EXISTS users (
  hash VARCHAR(1000),
  salt CHAR(40),
  user VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS sessions (
  token CHAR(129),
  expiration VARCHAR(100),
  user VARCHAR(255)
);

CREATE TABLE IF NOT EXISTS shortlinks (
  origURL VARCHAR(2000),
  shortURL VARCHAR(50),
  username VARCHAR(100),
  ip VARCHAR(45)
);
