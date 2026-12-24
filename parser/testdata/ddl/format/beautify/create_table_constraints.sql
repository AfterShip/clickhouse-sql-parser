-- Origin SQL:
CREATE TABLE t (a UInt8, CONSTRAINT positive CHECK a > 0) ENGINE = MergeTree ORDER BY a;
CREATE TABLE t (a UInt8, b UInt8, CONSTRAINT ordered ASSUME a < b, CONSTRAINT small CHECK a < 100 AND b < 100) ENGINE = MergeTree ORDER BY a;


-- Beautify SQL:
CREATE TABLE t
(
  a UInt8,
  CONSTRAINT positive CHECK a > 0
)
ENGINE = MergeTree
ORDER BY
  a;
CREATE TABLE t
(
  a UInt8,
  b UInt8,
  CONSTRAINT ordered ASSUME a < b,
  CONSTRAINT small CHECK a < 100
  AND
    b < 100
)
ENGINE = MergeTree
ORDER BY
  a;
