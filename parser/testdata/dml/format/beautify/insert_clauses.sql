-- Origin SQL:
INSERT INTO t SETTINGS async_insert = 1, wait_for_async_insert = 0 VALUES (1, 'a');
INSERT INTO t (a, b) SETTINGS async_insert = 1 FORMAT JSONEachRow;
INSERT INTO t SETTINGS max_threads = 1 SELECT 1, 'a';
INSERT INTO t WITH 1 AS x SELECT x, 'a';
INSERT INTO t (a, b) (SELECT 1, 'a') UNION ALL SELECT 2, 'b';
INSERT INTO t ((SELECT 1, 'a'));
INSERT INTO FUNCTION file('x_{_partition_id}.csv') PARTITION BY a SETTINGS engine_file_truncate_on_insert = 1 SELECT 1 AS a;
INSERT INTO FUNCTION file('x_{_partition_id}.csv') PARTITION BY a FORMAT CSV;


-- Beautify SQL:
INSERT INTO t
SETTINGS
  async_insert=1,
  wait_for_async_insert=0
VALUES
  (1, 'a');
INSERT INTO t
  (a, b)
SETTINGS
  async_insert=1
FORMAT JSONEachRow;
INSERT INTO t
SETTINGS
  max_threads=1
SELECT
  1,
  'a';
INSERT INTO t
WITH
  1 AS x
SELECT
  x,
  'a';
INSERT INTO t
  (a, b)
(SELECT
  1,
  'a')
UNION ALL
SELECT
  2,
  'b';
INSERT INTO t
((SELECT
  1,
  'a'));
INSERT INTO FUNCTION file('x_{_partition_id}.csv')
PARTITION BY a
SETTINGS
  engine_file_truncate_on_insert=1
SELECT
  1 AS a;
INSERT INTO FUNCTION file('x_{_partition_id}.csv')
PARTITION BY a
FORMAT CSV;
