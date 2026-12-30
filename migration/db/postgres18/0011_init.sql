-- +goose Up
CREATE TABLE source_searches (
  user_id BYTEA NOT NULL,
  notebook_id UUID NOT NULL,
  source_type VARCHAR(16) NOT NULL DEFAULT '',
  kind VARCHAR(16) NOT NULL DEFAULT '',
  query VARCHAR(255) NOT NULL DEFAULT '',
  result BYTEA,
  status VARCHAR(16) NOT NULL,
  task_id VARCHAR(64) NOT NULL,
  created_at BIGINT NOT NULL DEFAULT 0,
  updated_at BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, notebook_id),
  CONSTRAINT chk_source_searches_user_id_len CHECK (octet_length(user_id) = 16)
);

COMMENT ON TABLE source_searches IS 'per-user notebook source search result';

COMMENT ON COLUMN source_searches.user_id IS 'the user who trigger this source search';

COMMENT ON COLUMN source_searches.notebook_id IS 'notebook id';

COMMENT ON COLUMN source_searches.source_type IS 'search source type';

COMMENT ON COLUMN source_searches.kind IS 'the kind of source search, typically fast or deep';

COMMENT ON COLUMN source_searches.query IS 'query text';

COMMENT ON COLUMN source_searches.result IS 'queried result, normally in json format';

COMMENT ON COLUMN source_searches.status IS 'query status';

COMMENT ON COLUMN source_searches.task_id IS 'worker task id';

COMMENT ON COLUMN source_searches.created_at IS 'create time (unix ms)';

COMMENT ON COLUMN source_searches.updated_at IS 'update time (unix ms)';

-- +goose Down
DROP TABLE IF EXISTS source_searches;