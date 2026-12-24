-- Origin SQL:
SELECT INTERVAL -1 DAY, INTERVAL +1 DAY, INTERVAL -(a + 1) HOUR AS x FROM t;
SELECT a FROM t WHERE ts > now() + INTERVAL -7 DAY;
SELECT a FROM t ORDER BY ts DESC WITH FILL STEP INTERVAL -1 DAY;
SELECT interval - 1, interval - 1 AS day, interval + a FROM t;
SELECT a FROM t WHERE interval - 1 > 2;


-- Beautify SQL:
SELECT
  INTERVAL -1 DAY,
  INTERVAL +1 DAY,
  INTERVAL -(a + 1) HOUR AS x
FROM
  t;
SELECT
  a
FROM
  t
WHERE
  ts > now() + INTERVAL -7 DAY;
SELECT
  a
FROM
  t
ORDER BY
  ts DESC WITH FILL STEP INTERVAL -1 DAY;
SELECT
  interval - 1,
  interval - 1 AS day,
  interval + a
FROM
  t;
SELECT
  a
FROM
  t
WHERE
  interval - 1 > 2;
