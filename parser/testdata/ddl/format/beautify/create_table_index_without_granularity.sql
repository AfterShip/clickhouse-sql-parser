-- Origin SQL:
CREATE TABLE t (
  a UInt64,
  s String,
  INDEX a_idx a TYPE minmax,
  INDEX s_idx lower(s) TYPE tokenbf_v1(256, 2, 0),
  INDEX a_set a TYPE set(100) GRANULARITY 4
) ENGINE = MergeTree ORDER BY a;
ALTER TABLE t ADD INDEX b_idx a TYPE minmax;
ALTER TABLE t ADD INDEX IF NOT EXISTS c_idx a TYPE bloom_filter(0.01) AFTER a_idx SETTINGS mutations_sync = 1;


-- Beautify SQL:
CREATE TABLE t
(
  a UInt64,
  s String,
  INDEX a_idx a TYPE minmax,
  INDEX s_idx lower(s) TYPE tokenbf_v1(256, 2, 0),
  INDEX a_set a TYPE set(100) GRANULARITY 4
)
ENGINE = MergeTree
ORDER BY
  a;
ALTER TABLE t
ADD INDEX b_idx a TYPE minmax;
ALTER TABLE t
ADD INDEX IF NOT EXISTS c_idx a TYPE bloom_filter(0.01) AFTER a_idx
SETTINGS
  mutations_sync=1;
