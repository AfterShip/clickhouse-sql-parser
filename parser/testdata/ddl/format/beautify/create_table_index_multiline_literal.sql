-- Origin SQL:
CREATE TABLE t (a String, INDEX i position(a, 'x
y') TYPE minmax GRANULARITY 1, INDEX j `multi
line` TYPE minmax GRANULARITY 1) ENGINE = MergeTree ORDER BY a;


-- Beautify SQL:
CREATE TABLE t
(
  a String,
  INDEX i position(a, 'x
y') TYPE minmax GRANULARITY 1,
  INDEX j `multi
line` TYPE minmax GRANULARITY 1
)
ENGINE = MergeTree
ORDER BY
  a;
