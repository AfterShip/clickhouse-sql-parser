-- Origin SQL:
SELECT * FROM format(JSONEachRow, 'a UInt8, b String', '{"a": 1, "b": "x"}');
SELECT f.a FROM format('CSV', '1,2') AS f WHERE f.a > 0 FORMAT JSON;
SELECT * FROM t JOIN format(TSV, 'a UInt8', '1') AS f ON t.a = f.a;
SELECT * FROM t, format(TSV, '1') FORMAT Null;


-- Beautify SQL:
SELECT
  *
FROM
  format(JSONEachRow, 'a UInt8, b String', '{"a": 1, "b": "x"}');
SELECT
  f.a
FROM
  format('CSV', '1,2') AS f
WHERE
  f.a > 0
FORMAT JSON;
SELECT
  *
FROM
  t
  JOIN
    format(TSV, 'a UInt8', '1') AS f ON t.a = f.a;
SELECT
  *
FROM
  t,format(TSV, '1')
FORMAT Null;
