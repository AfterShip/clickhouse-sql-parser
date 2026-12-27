-- Origin SQL:
SELECT * FROM t1 NATURAL JOIN t2;
SELECT * FROM t1 AS a NATURAL LEFT OUTER JOIN t2 AS b;
SELECT * FROM t1 a JOIN t2 b ON a.id = b.id NATURAL FULL JOIN t3;
SELECT * FROM t1 GLOBAL NATURAL INNER JOIN t2;
SELECT * FROM t1 PASTE JOIN t2;
SELECT * FROM (SELECT number AS a FROM numbers(10)) t1 PASTE JOIN (SELECT number AS a FROM numbers(10) ORDER BY a DESC) t2 SETTINGS max_threads = 1;
SELECT natural, paste(1) FROM t AS natural;


-- Beautify SQL:
SELECT
  *
FROM
  t1
  NATURAL JOIN
    t2;
SELECT
  *
FROM
  t1 AS a
  NATURAL LEFT OUTER JOIN
    t2 AS b;
SELECT
  *
FROM
  t1 AS a
  JOIN
    t2 AS b ON a.id = b.id
  NATURAL FULL JOIN
    t3;
SELECT
  *
FROM
  t1
  GLOBAL NATURAL INNER JOIN
    t2;
SELECT
  *
FROM
  t1
  PASTE JOIN
    t2;
SELECT
  *
FROM
  (SELECT
    number AS a
  FROM
    numbers(10)) AS t1
  PASTE JOIN
    (SELECT
      number AS a
    FROM
      numbers(10)
    ORDER BY
      a DESC) AS t2
SETTINGS
  max_threads=1;
SELECT
  natural,
  paste(1)
FROM
  t AS natural;
