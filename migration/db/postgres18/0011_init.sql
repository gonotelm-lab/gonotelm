-- +goose Up
CREATE TABLE websearch_results (
  user_id     BYTEA NOT NULL,
  notebook_id UUID NOT NULL,
  kind        VARCHAR(16) NOT NULL,
  query       VARCHAR(255) NOT NULL DEFAULT '',
  result      BYTEA,
  created_at  BIGINT NOT NULL DEFAULT 0,
  updated_at  BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, notebook_id),
  CONSTRAINT chk_websearch_results_user_id_len CHECK (octet_length(user_id) = 16)
);

COMMENT ON TABLE websearch_results IS 'per-user notebook websearch result';
COMMENT ON COLUMN websearch_results.user_id IS 'the user who trigger this websearch';
COMMENT ON COLUMN websearch_results.notebook_id IS 'notebook id';
COMMENT ON COLUMN websearch_results.kind IS 'the kind of websearch, typically fast or deep';
COMMENT ON COLUMN websearch_results.query IS 'query text';
COMMENT ON COLUMN websearch_results.result IS 'queried result, normally in json format';
COMMENT ON COLUMN websearch_results.created_at IS 'create time (unix ms)';
COMMENT ON COLUMN websearch_results.updated_at IS 'update time (unix ms)';

-- +goose Down
DROP TABLE IF EXISTS websearch_results;
