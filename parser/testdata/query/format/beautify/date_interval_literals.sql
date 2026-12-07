-- Origin SQL:
SELECT DATE '2020-01-01', TIMESTAMP '2020-01-01 00:00:00';
SELECT date '2020-01-01' + 1, toDate(date) FROM t WHERE date > DATE '2020-01-01';
SELECT date, timestamp FROM t;
SELECT INTERVAL '1 day', INTERVAL '1 day 2 hours', INTERVAL '-1 minute';
SELECT now() + INTERVAL '1 day';
SELECT INTERVAL '1' DAY, INTERVAL 2 + 1 HOUR, INTERVAL '1' + 2 DAY;


-- Beautify SQL:
SELECT
  DATE '2020-01-01',
  TIMESTAMP '2020-01-01 00:00:00';
SELECT
  DATE '2020-01-01' + 1,
  toDate(date)
FROM
  t
WHERE
  date > DATE '2020-01-01';
SELECT
  date,
  timestamp
FROM
  t;
SELECT
  INTERVAL '1 day',
  INTERVAL '1 day 2 hours',
  INTERVAL '-1 minute';
SELECT
  now() + INTERVAL '1 day';
SELECT
  INTERVAL '1' DAY,
  INTERVAL 2 + 1 HOUR,
  INTERVAL '1' + 2 DAY;
