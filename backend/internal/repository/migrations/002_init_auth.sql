CREATE TABLE IF NOT EXISTS user_accounts (
  id VARCHAR(64) PRIMARY KEY,
  username VARCHAR(128) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  password_updated_at DATETIME NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'active',
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS user_contact_bindings (
  account_id VARCHAR(64) NOT NULL,
  channel VARCHAR(16) NOT NULL,
  contact_value VARCHAR(190) NOT NULL,
  verified_at DATETIME NOT NULL,
  is_primary TINYINT(1) NOT NULL DEFAULT 0,
  PRIMARY KEY (channel, contact_value),
  KEY idx_user_contact_account (account_id),
  CONSTRAINT fk_user_contact_account FOREIGN KEY (account_id) REFERENCES user_accounts(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS auth_sessions (
  session_id VARCHAR(64) PRIMARY KEY,
  account_id VARCHAR(64) NOT NULL,
  token_value VARCHAR(128) NOT NULL UNIQUE,
  issued_at DATETIME NOT NULL,
  expires_at DATETIME NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'active',
  KEY idx_auth_session_account (account_id),
  CONSTRAINT fk_auth_session_account FOREIGN KEY (account_id) REFERENCES user_accounts(id) ON DELETE CASCADE
);

